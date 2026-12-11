#!/usr/bin/env bash
# Opens the pull request that adds the promoted release to CHANGELOG.md. Run last by the Bamboo "CLI"
# deployment with GH_TOKEN set; merging it is left to the owner. master only takes signed commits through a
# pull request, so this commits to a branch through the API (GitHub signs that commit). Running it again is
# safe: an entry or a pull request that exists is left as it is.
#
#   changelog-pr.sh <directory holding TAG and NOTES.md>
set -euo pipefail

repo=wink-travel/cli
base=master
dir=${1:?usage: changelog-pr.sh <directory>}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

[[ -n "${GH_TOKEN:-}" ]] || die "GH_TOKEN is not set"
tag=$(<"$dir/TAG")
version=${tag#v}
[[ -s "$dir/NOTES.md" ]] || die "no release notes in $dir/NOTES.md"
branch="release/$version"
# "[no ci]" marks release bookkeeping, which cliff.toml leaves out of the next release.
title="build: :bookmark: release version $version [no ci]"

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

head=$(gh api "repos/$repo/git/ref/heads/$base" --jq .object.sha)
gh api -H "Accept: application/vnd.github.raw+json" "repos/$repo/contents/CHANGELOG.md?ref=$head" \
  > "$scratch/current.md"
if awk -v heading="## [$version]" 'index($0, heading) == 1 { found = 1 } END { exit !found }' "$scratch/current.md"; then
  echo "CHANGELOG.md already has $version."
  exit 0
fi
# Only a branch of this repository counts: anyone can open a pull request from a fork branch of the same name.
prs=$(gh pr list --repo "$repo" --head "$branch" --state all --limit 100 --json isCrossRepository \
  --jq '[.[] | select(.isCrossRepository == false)] | length')
if [[ "$prs" != 0 ]]; then
  echo "There is already a pull request from $branch."
  exit 0
fi

# The notes are dated when the build was made. The entry carries the day the release was published.
published=$(gh release view "$tag" --repo "$repo" --json publishedAt --jq .publishedAt)
date=${published%%T*}
[[ "$date" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || die "cannot tell when $tag was published"

# The new section goes above the newest one. The notes are read as they are, never as an awk string.
awk -v notes="$dir/NOTES.md" -v date="$date" '
  function add() {
    while ((getline line < notes) > 0) {
      if (!lines++ && line ~ /^## \[/) sub(/ - [0-9-]+$/, " - " date, line)
      print line
    }
    added = 1
  }
  !added && /^## \[/ { add(); print "" }
  { print }
  END { if (!added) { print ""; add() } }
' "$scratch/current.md" > "$scratch/CHANGELOG.md"

# A branch left by a run that stopped before the pull request is made again.
if gh api "repos/$repo/git/ref/heads/$branch" > /dev/null 2>&1; then
  gh api -X DELETE "repos/$repo/git/refs/heads/$branch" > /dev/null
fi
gh api -X POST "repos/$repo/git/refs" -f "ref=refs/heads/$branch" -f "sha=$head" > /dev/null

# shellcheck disable=SC2016 # the $names belong to GraphQL
query='mutation($repo: String!, $branch: String!, $head: GitObjectID!, $title: String!, $content: Base64String!) {
  createCommitOnBranch(input: {
    branch: {repositoryNameWithOwner: $repo, branchName: $branch},
    expectedHeadOid: $head,
    message: {headline: $title},
    fileChanges: {additions: [{path: "CHANGELOG.md", contents: $content}]}
  }) { commit { oid } }
}'
content=$(base64 < "$scratch/CHANGELOG.md" | tr -d '\n')
gh api graphql -f "query=$query" -f "repo=$repo" -f "branch=$branch" -f "head=$head" \
  -f "title=$title" -f "content=$content" > /dev/null

gh pr create --repo "$repo" --base "$base" --head "$branch" --title "$title" \
  --body "The changelog entry of $tag, which is released. Keep [no ci] in the squash commit title."
