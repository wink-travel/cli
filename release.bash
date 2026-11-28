#!/bin/bash

#
# Copyright (c) wink.travel 2026
#
# Trunk-based release. `master` is the only long-lived branch; a release is a tag on it.
#
#   ./release.bash             # interactive: shows the next version, asks, then releases
#   ./release.bash --dry-run   # compute and print everything, change nothing
#   ./release.bash --yes       # no confirmation prompt
#
# `master` is protected by an organization ruleset with NO bypass actors: no direct pushes, every change
# arrives by a squash-merged pull request. A release therefore goes through a PR too. In order, it: checks
# the working tree and that local master equals origin/master, checks you may create release tags, works
# out the next version from the conventional commits since the latest tag, then on a `release/<version>`
# branch writes the CHANGELOG.md entry (commit message ends in "[no ci]"), pushes the branch, opens a PR
# and squash-merges it. It then tags the squash-merge commit (not whatever master has become) vX.Y.Z (Go
# modules need the "v") and pushes ONLY the tag. Pushing the tag is what makes Bamboo build the release.
# Creating a release tag needs the organization-admin bypass of the "Protect release tags" ruleset, so the
# script refuses to start unless you are an organization owner. Last it creates the GitHub release, which
# the Bamboo "CLI" deployment is waiting for to attach the archives.
#
# There is no merge back. Unlike a single atomic push, this can stop between the merge and the tag.
# Re-running the script then finds the merged release PR and carries on from the tag.
#
# Needs: git, gh (logged in), git-cliff.
#
# RELEASE_BRANCH overrides the branch it releases from (default: master), so the script can be
# dry-run from another branch.

set -euo pipefail

RELEASE_BRANCH="${RELEASE_BRANCH:-master}"
DRY_RUN=false
ASSUME_YES=false

for arg in "$@"; do
  case "$arg" in
    --dry-run) DRY_RUN=true ;;
    --yes | -y) ASSUME_YES=true ;;
    -h | --help)
      sed -n '4,/^$/{/^$/!p;}' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "ERROR: unknown argument '$arg' (try --help)." >&2
      exit 2
      ;;
  esac
done

die() {
  echo "ERROR: $*" >&2
  exit 1
}

# --- Guards ---

[[ "$DRY_RUN" == true || "$RELEASE_BRANCH" == master ]] ||
  die "RELEASE_BRANCH is only for --dry-run. Releases are made from master."

command -v gh > /dev/null || die "the GitHub CLI (gh) is required to open the release PR and create the release."
command -v git-cliff > /dev/null || die "git-cliff is required (brew install git-cliff)."

me=$(gh api user --jq .login 2> /dev/null) || die "gh is not logged in. Run 'gh auth login' first."

current_branch=$(git rev-parse --abbrev-ref HEAD)
[[ "$current_branch" == "$RELEASE_BRANCH" ]] ||
  die "you must be on '$RELEASE_BRANCH' to release. Currently on '$current_branch'."

[[ -z "$(git status --porcelain)" ]] ||
  die "working tree is dirty. Commit or stash your changes before releasing."

echo "==> Checking '$RELEASE_BRANCH' matches origin/$RELEASE_BRANCH..."
git fetch --quiet --tags origin
local_sha=$(git rev-parse HEAD)
remote_sha=$(git rev-parse "origin/$RELEASE_BRANCH")
if [[ "$local_sha" != "$remote_sha" ]]; then
  ahead=$(git rev-list --count "origin/$RELEASE_BRANCH..HEAD")
  behind=$(git rev-list --count "HEAD..origin/$RELEASE_BRANCH")
  die "local '$RELEASE_BRANCH' is $ahead commit(s) ahead and $behind behind origin. Releasing a commit that is not on origin would tag something nobody else has. Pull or push first."
fi

# Creating a release tag needs the organization-admin bypass of the "Protect release tags" ruleset. Find
# that out now: discovering it after the release PR merged would leave master with a release commit and
# no tag. If the membership cannot be read (token without read:org), warn and let the tag push decide.
org=$(gh repo view --json owner --jq .owner.login)
org_role=$(gh api "orgs/${org}/memberships/${me}" --jq .role 2> /dev/null || echo "")
if [[ -z "$org_role" ]]; then
  echo "WARN: could not read your role in '${org}' (token without read:org?). Not checked that you may create release tags."
elif [[ "$org_role" != "admin" ]]; then
  die "'${me}' is a '${org_role}' of '${org}', not an organization owner. Only owners may create release tags (the 'Protect release tags' ruleset), so the release would merge and then fail to tag. Ask an owner to run ./release.bash."
fi

# --- Version calculation ---

PREV_TAG=$(git tag --merged HEAD --list 'v*' --sort=-v:refname | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ && !n++')

# A changelog entry without its tag is a release an earlier run merged but did not finish. It is
# completed first: working out a new version would skip it and list its commits twice.
pending=""
if [[ -f CHANGELOG.md ]]; then
  pending=$(awk -F '[][]' '/^## \[[0-9]+\.[0-9]+\.[0-9]+\]/ && !n++ { print $2 }' CHANGELOG.md)
  if [[ -n "$pending" ]] && git rev-parse --verify --quiet "refs/tags/v$pending" > /dev/null; then
    pending=""
  fi
fi

if [[ -n "$pending" ]]; then
  NEXT_VERSION=$pending
  NEXT_TAG="v$pending"
else
  NEXT_TAG=$(git-cliff --config cliff.toml --bumped-version) || die "could not determine the next version."
  NEXT_VERSION=${NEXT_TAG#v}

  # "[no ci]" marks release bookkeeping, which never counts towards a release.
  releasable=$(git log ${PREV_TAG:+"$PREV_TAG..HEAD"} --format=%s | awk '!index($0, "[no ci]")')
  if [[ -z "$releasable" || "$NEXT_TAG" == "$PREV_TAG" ]]; then
    die "nothing to release since '${PREV_TAG:-the start}'."
  fi
  if git rev-parse --verify --quiet "refs/tags/$NEXT_TAG" > /dev/null; then
    die "tag '$NEXT_TAG' already exists."
  fi
fi

echo ""
echo "Previous release: ${PREV_TAG:-none}"
echo "Next release:     ${NEXT_TAG}"
echo "Commits since the previous version:"
git --no-pager log --oneline ${PREV_TAG:+"$PREV_TAG..HEAD"} | sed 's/^/  /'
echo ""

PR_BRANCH="release/${NEXT_VERSION}"
# "[no ci]" must stay in the squash subject: it keeps the merge from starting a staging build, and
# the version
# calculation ignores commits that contain it, so a release never counts its own bookkeeping.
PR_TITLE="build: :bookmark: release version ${NEXT_VERSION} [no ci]"

# A release PR for this version that already merged means an earlier run stopped before the tag.
# Only a PR from this repository and opened by the person running the script counts. A fork PR, or someone else's,
# that happens to use the branch name is never accepted as "our" release.
find_pr() { # <state>
  gh pr list --head "$PR_BRANCH" --base "$RELEASE_BRANCH" --state "$1" --json number,author,isCrossRepository \
    --jq "[.[] | select(.isCrossRepository == false and .author.login == \"${me}\")][0].number // empty"
}
merged_pr=""
if [[ -n "$pending" ]]; then
  merged_pr=$(find_pr merged)
  [[ -n "$merged_pr" ]] ||
    die "CHANGELOG.md has an entry for ${pending} with no tag, and you have no merged '${PR_BRANCH}' PR. Run this as whoever started that release, or remove the entry through a PR."
fi
open_pr=$(find_pr open)
if [[ -n "$open_pr" ]]; then
  die "release PR #${open_pr} for ${NEXT_VERSION} is still open. Merge or close it (and delete '${PR_BRANCH}'), then run again."
fi
if [[ -z "$merged_pr" ]] && git ls-remote --exit-code --heads origin "$PR_BRANCH" > /dev/null 2>&1; then
  die "branch '${PR_BRANCH}' already exists on origin without a merged PR (an earlier run failed). Delete it (git push origin --delete ${PR_BRANCH}), then run again."
fi

if [[ "$DRY_RUN" == true ]]; then
  echo "==> Dry run: nothing was changed."
  if [[ -n "$merged_pr" ]]; then
    echo "    Release PR #${merged_pr} for ${NEXT_VERSION} is already merged. A real run would only:"
  else
    echo "    A real run would now:"
    echo "      branch '${PR_BRANCH}' from '${RELEASE_BRANCH}',"
    echo "      write the CHANGELOG.md entry, commit,"
    echo "      push '${PR_BRANCH}', open a PR into '${RELEASE_BRANCH}' titled '${PR_TITLE}', squash-merge it,"
    echo "      then:"
  fi
  echo "      tag the squash-merge commit ${NEXT_TAG} and push ONLY that tag (this publishes the release),"
  echo "      create the GitHub release."
  exit 0
fi

if [[ "$ASSUME_YES" != true ]]; then
  resume_note=""
  [[ -z "$merged_pr" ]] || resume_note=" (tagging the already merged PR #${merged_pr})"
  read -rp "Release ${NEXT_VERSION} from '${RELEASE_BRANCH}'${resume_note}? Pushing the tag publishes the release. [y/N] " confirm
  [[ "$confirm" == "y" || "$confirm" == "Y" ]] || {
    echo "Release aborted."
    exit 0
  }
fi

# --- Recovery message if anything fails ---

stage=local # local -> pr (branch pushed) -> merged -> tagged (tag pushed)
on_failure() {
  local code=$?
  echo "" >&2
  case "$stage" in
    local)
      echo "RELEASE FAILED before anything was pushed. Nothing left your machine." >&2
      echo "Undo the local changes with:" >&2
      echo "  git switch ${RELEASE_BRANCH}; git branch -D ${PR_BRANCH}; git reset --hard origin/${RELEASE_BRANCH}" >&2
      ;;
    pr)
      echo "RELEASE FAILED after '${PR_BRANCH}' was pushed but before it merged. Nothing is tagged." >&2
      echo "Merge or close the release PR for ${NEXT_VERSION} (and delete '${PR_BRANCH}'), then run ./release.bash again." >&2
      ;;
    merged)
      echo "RELEASE FAILED after the release PR merged and before the tag was pushed." >&2
      echo "master has the release commit but nothing is released. Run git pull --ff-only, then ./release.bash again: it finds the merged PR and only tags." >&2
      echo "Run it as the same GitHub user (${me}), who must be an organization owner: the 'Protect release tags' ruleset only lets owners create the tag." >&2
      ;;
    tagged)
      echo "RELEASE FAILED after the tag was pushed. Bamboo is building it and waits for the GitHub release." >&2
      echo "Create the GitHub release by hand: gh release create ${NEXT_TAG} --verify-tag --latest" >&2
      ;;
  esac
  exit "$code"
}
trap on_failure ERR

# --- Release PR (skipped when an earlier run already merged it) ---

if [[ -n "$merged_pr" ]]; then
  echo "==> Release PR #${merged_pr} is already merged; carrying on from the tag."
  pr_number=$merged_pr
  stage=merged
else
  echo "==> Creating branch ${PR_BRANCH}..."
  git switch -c "$PR_BRANCH"

  echo "==> Writing the changelog entry..."
  if [[ -f CHANGELOG.md ]]; then
    git-cliff --config cliff.toml --unreleased --tag "$NEXT_TAG" --prepend CHANGELOG.md
  else
    git-cliff --config cliff.toml --unreleased --tag "$NEXT_TAG" --output CHANGELOG.md
  fi

  echo "==> Committing the changelog..."
  git add CHANGELOG.md
  git commit -m "$PR_TITLE"

  head_sha=$(git rev-parse HEAD)
  echo "==> Pushing ${PR_BRANCH}..."
  git push --set-upstream origin "$PR_BRANCH"
  stage=pr

  echo "==> Opening the release PR..."
  pr_url=$(gh pr create --base "$RELEASE_BRANCH" --head "$PR_BRANCH" --title "$PR_TITLE" \
    --body "Release ${NEXT_VERSION}: changelog entry. Squash-merged by release.bash, which then tags the merge commit.")
  pr_number=${pr_url##*/}

  echo "==> Squash-merging PR #${pr_number}..."
  # --match-head-commit: merge only the commit just pushed, so a push to the branch in between is refused.
  gh pr merge "$pr_number" --squash --delete-branch --match-head-commit "$head_sha" --subject "$PR_TITLE" --body ""
  stage=merged
fi

# --- Tag the merge commit and push only the tag ---

merge_sha=$(gh pr view "$pr_number" --json mergeCommit --jq '.mergeCommit.oid // empty')
[[ -n "$merge_sha" ]] || die "could not read the merge commit of PR #${pr_number}."

git switch --quiet "$RELEASE_BRANCH"
git fetch --quiet origin "$RELEASE_BRANCH"
git merge --ff-only "origin/${RELEASE_BRANCH}" > /dev/null
git merge-base --is-ancestor "$merge_sha" HEAD ||
  die "merge commit ${merge_sha} is not on '${RELEASE_BRANCH}'. Look before tagging anything."
# What gets deployed is the tagged commit: check it carries this release, not a stale tree.
# Not `git show | grep -q`: grep exits at the first match, git takes SIGPIPE, and pipefail reads that as a failure.
release_changelog=$(git show "${merge_sha}:CHANGELOG.md")
[[ "$release_changelog" == *"## [${NEXT_VERSION}]"* ]] ||
  die "CHANGELOG.md at ${merge_sha} has no entry for ${NEXT_VERSION}. Not tagging."
# The merge must add nothing but the release commit. If anything else merged in between, it would
# ship without being in the changelog. This holds on a resumed run too: GitHub keeps the PR's head.
git fetch --quiet origin "refs/pull/${pr_number}/head"
[[ "$(git rev-parse "${merge_sha}^")" == "$(git rev-parse "FETCH_HEAD^")" &&
  "$(git rev-parse "${merge_sha}^{tree}")" == "$(git rev-parse "FETCH_HEAD^{tree}")" ]] ||
  die "Not tagging: PR #${pr_number} merged on top of commits its changelog does not cover. Running again will not help. Remove the ${NEXT_VERSION} entry from CHANGELOG.md through a PR with '[no ci]' in its title, then release again."
git branch -D "$PR_BRANCH" > /dev/null 2>&1 || true

echo "==> Tagging ${merge_sha} as ${NEXT_TAG}..."
git tag -a "$NEXT_TAG" -m "$NEXT_TAG" "$merge_sha"
echo "==> Pushing tag ${NEXT_TAG} to origin..."
# If origin refuses the tag, drop the local one: a leftover makes the next run treat it as released.
if ! git push origin "refs/tags/${NEXT_TAG}"; then
  git tag -d "$NEXT_TAG" > /dev/null
  false
fi
stage=tagged

# --- GitHub release ---

# The release notes are the changelog section for this version, up to the next "## ".
echo "==> Creating GitHub release..."
notes=$(mktemp)
# Read the file first: awk exits at the next heading, and `git show | awk` would take SIGPIPE under pipefail.
changelog=$(git show "${NEXT_TAG}:CHANGELOG.md")
awk -v heading="## [${NEXT_VERSION}]" \
  'index($0, heading) == 1 { on = 1; next } /^## / && on { exit } on' <<< "$changelog" > "$notes"
[[ -s "$notes" ]] || echo "See CHANGELOG.md for release notes" > "$notes"
gh release create "$NEXT_TAG" -F "$notes" --verify-tag --latest
rm -f "$notes"

echo "==> Release ${NEXT_VERSION} SUCCESSFUL"
