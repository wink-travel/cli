#!/usr/bin/env bash
# Opens the pull request that mirrors the CLI agent skills of a stable release into wink-travel/wink-skills. Run
# last by the Bamboo "CLI" deployment with GH_TOKEN set to a token limited to wink-skills; merging it is left to
# that repository's maintainers. The default branch of wink-skills only takes signed commits, so the files go
# in through the API (GitHub signs that commit). Running it again is safe: a release that has a pull request,
# or that is already mirrored, is left as it is.
#
#   mirror-skills-pr.sh <directory holding TAG>
#
# The deployment has no checkout. The release tag is cloned from its fixed address and scripts/mirror-skills.sh
# of that tag does the work in a clone of wink-skills, without the token. Hand edits in wink-skills are left as
# they are; the pull request is still opened and its description reports them.
set -euo pipefail

repo=wink-travel/wink-skills
base=master
source_url=https://github.com/wink-travel/cli.git
target_url=https://github.com/wink-travel/wink-skills.git
dir=${1:?usage: mirror-skills-pr.sh <directory>}
# The only paths the mirror writes. Anything else changing is not ours to send.
allowed='^(skills/wink-cli(-[a-z0-9-]+)?/|\.mirror/|README\.md$|\.prettierignore$)'
# What can be sent without escaping, and what a pull request description may hold (65536).
safe='^[A-Za-z0-9._/-]+$'
limit=60000

die() {
  echo "ERROR: $*" >&2
  exit 1
}

[[ -n "${GH_TOKEN:-}" ]] || die "GH_TOKEN is not set"
tag=$(<"$dir/TAG")
# Stable releases only: a release candidate must not reach the other repository.
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "'$tag' is not a stable release tag"
version=${tag#v}
branch="mirror/$version"
title="chore: mirror the wink CLI skills of $tag"

# Only a branch of this repository counts: anyone can open a pull request from a fork branch of the same name.
prs=$(gh pr list --repo "$repo" --head "$branch" --state all --limit 100 --json isCrossRepository \
  --jq '[.[] | select(.isCrossRepository == false)] | length')
if [[ "$prs" != 0 ]]; then
  echo "There is already a pull request from $branch."
  exit 0
fi

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

git -c advice.detachedHead=false clone --quiet --depth 1 --branch "$tag" "$source_url" "$scratch/cli"
git clone --quiet --depth 1 --branch "$base" "$target_url" "$scratch/wink-skills"

# Never mirror an older release over a newer one (a hotfix on an old line, a rerun of an old deployment). The
# release that wink-skills holds is named in the header of the mirrored skill.
held=$(sed -n 's/^<!-- GENERATED from [^ ]* at [0-9a-f]* (\(v[0-9][0-9.]*\)).*$/\1/p' \
  "$scratch/wink-skills/skills/wink-cli/SKILL.md" 2> /dev/null | head -n 1 || true)
if [[ "$held" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && "$held" != "$tag" ]] &&
  [[ "$(printf '%s\n%s\n' "$held" "$tag" | sort -V | tail -n 1)" == "$held" ]]; then
  echo "wink-skills holds $held, which is newer than $tag: nothing to mirror."
  exit 0
fi

# Code of the tag. It has no need of the token, nor of any other variable of the deployment (Bamboo hands every
# secret over as bamboo_NAME): it gets an empty environment. Exit 3 is "something was reported".
status=0
(cd "$scratch/cli" && env -i PATH="$PATH" HOME="${HOME:-/}" LC_ALL=C scripts/mirror-skills.sh "$scratch/wink-skills" "$tag") \
  > "$scratch/mirror.log" 2>&1 || status=$?
cat "$scratch/mirror.log"
[[ $status -eq 0 || $status -eq 3 ]] || die "scripts/mirror-skills.sh failed with status $status"

# The files that differ from wink-skills: "A path" (new or changed) or "D path". Read from a file, so that a
# failure of git is seen.
git -C "$scratch/wink-skills" status --porcelain=v1 -z --no-renames --untracked-files=all > "$scratch/status" ||
  die "git could not tell what the mirror changed"
changes="$scratch/changes"
while IFS= read -r -d '' entry; do
  code=${entry:0:2}
  path=${entry:3}
  [[ "$path" =~ $allowed ]] || die "$path changed, and it is not a mirrored skill file"
  [[ "$path" =~ $safe ]] || die "cannot send $path: its name has more than letters, digits and . _ / -"
  if [[ "$code" == *D* ]]; then echo "D $path"; else echo "A $path"; fi
done < "$scratch/status" > "$changes"

if [[ ! -s "$changes" ]]; then
  echo "wink-skills already holds the skills of $tag."
  exit 0
fi

body="$scratch/body.md"
{
  echo "The agent skills of the [wink CLI $tag](https://github.com/wink-travel/cli/releases/tag/$tag), mirrored by the release."
  echo
  echo "The files are generated: change them in [wink-travel/cli](https://github.com/wink-travel/cli), not here."
  echo "The skills keep their own \`metadata.version\`; this repository's tags do not rename it."
  if [[ $status -eq 3 ]]; then
    echo
    echo "The mirror found differences it left alone. Change these in wink-travel/cli, or remove the file here so that the next release writes it:"
    echo
    echo '```'
    grep -E '^(hand edit|unmanaged):' "$scratch/mirror.log" | head -c "$limit"
    echo '```'
  fi
} > "$body"

# The commit that was cloned: the changes were worked out against it, so the branch starts there.
head=$(git -C "$scratch/wink-skills" rev-parse HEAD)
[[ "$head" =~ ^[0-9a-f]{40}$ ]] || die "cannot tell which commit of $repo was cloned"
# A branch left by a run that stopped before the pull request is made again. Only "not found" means there is none.
if gh api "repos/$repo/git/ref/heads/$branch" > /dev/null 2> "$scratch/probe"; then
  gh api -X DELETE "repos/$repo/git/refs/heads/$branch" > /dev/null
elif ! grep -qi 'not found\|404' "$scratch/probe"; then
  die "cannot tell whether $branch exists: $(head -c 300 "$scratch/probe")"
fi
gh api -X POST "repos/$repo/git/refs" -f "ref=refs/heads/$branch" -f "sha=$head" > /dev/null

# One commit with every file. The request goes in a file, not on the command line.
additions="$scratch/additions.jsonl"
: > "$additions"
deletions="$scratch/deletions.jsonl"
: > "$deletions"
while read -r kind path; do
  if [[ "$kind" == D ]]; then
    jq -nc --arg path "$path" '{path: $path}' >> "$deletions"
  else
    base64 < "$scratch/wink-skills/$path" | tr -d '\n' > "$scratch/content"
    jq -nc --arg path "$path" --rawfile contents "$scratch/content" '{path: $path, contents: $contents}' >> "$additions"
  fi
done < "$changes"

# shellcheck disable=SC2016 # the $names belong to GraphQL
query='mutation($repo: String!, $branch: String!, $head: GitObjectID!, $headline: String!, $fileChanges: FileChanges!) { createCommitOnBranch(input: {branch: {repositoryNameWithOwner: $repo, branchName: $branch}, expectedHeadOid: $head, message: {headline: $headline}, fileChanges: $fileChanges}) { commit { oid } } }'
request="$scratch/request.json"
jq -n --arg query "$query" --arg repo "$repo" --arg branch "$branch" --arg head "$head" --arg headline "$title" \
  --slurpfile additions "$additions" --slurpfile deletions "$deletions" \
  '{query: $query, variables: {repo: $repo, branch: $branch, head: $head, headline: $headline,
    fileChanges: {additions: $additions, deletions: $deletions}}}' > "$request"
tip=$(gh api graphql --input "$request" --jq .data.createCommitOnBranch.commit.oid)
[[ -n "$tip" && "$tip" != null ]] || die "GitHub did not commit the skills"

gh pr create --repo "$repo" --base "$base" --head "$branch" --title "$title" --body-file "$body"
