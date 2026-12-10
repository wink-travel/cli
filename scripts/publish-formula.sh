#!/usr/bin/env bash
# Puts the release's formula in the Homebrew tap. Run by the Bamboo "CLI" deployment with GH_TOKEN
# set to a token for the tap. The tap's default branch only takes signed commits through a squash-merged
# pull request, so this commits to a branch (GitHub signs that commit), opens one and merges it.
# Running it again is safe, and it never replaces a newer formula with an older one.
#
#   publish-formula.sh <directory holding TAG and wink-cli.rb>
set -euo pipefail

repo=wink-travel/homebrew-tap
base=master
path=Formula/wink-cli.rb
dir=${1:?usage: publish-formula.sh <directory>}
attempts=${MERGE_ATTEMPTS:-12}
pause=${MERGE_SECONDS:-5}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

[[ -n "${GH_TOKEN:-}" ]] || die "GH_TOKEN is not set"
tag=$(<"$dir/TAG")
version=${tag#v}
formula="$dir/wink-cli.rb"
[[ -s "$formula" ]] || die "no formula at $formula"

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

# What the tap holds now. Only "not found" means there is no formula yet.
if gh api -H "Accept: application/vnd.github.raw+json" "repos/$repo/contents/$path?ref=$base" \
  > "$scratch/current.rb" 2> "$scratch/error"; then
  if cmp -s "$formula" "$scratch/current.rb"; then
    echo "The tap already has this formula."
    exit 0
  fi
  current=$(sed -n 's#.*/releases/download/v\([0-9]*\.[0-9]*\.[0-9]*\)/.*#\1#p' "$scratch/current.rb" | sort -u -V | tail -n 1)
  [[ -n "$current" ]] || die "cannot tell the version of $path in $repo. Look before replacing it."
  newest=$(printf '%s\n%s\n' "$current" "$version" | sort -V | tail -n 1)
  if [[ "$newest" != "$version" ]]; then
    echo "The tap has $current, newer than $version. Leaving it."
    exit 0
  fi
elif ! grep -q "HTTP 404" "$scratch/error"; then
  cat "$scratch/error" >&2
  die "cannot read $path in $repo"
fi

branch="wink-cli-$version"
title="wink-cli $version"

# A branch left by a run that stopped halfway is made again; deleting it closes its pull request.
if gh api "repos/$repo/git/ref/heads/$branch" > /dev/null 2>&1; then
  gh api -X DELETE "repos/$repo/git/refs/heads/$branch" > /dev/null
fi
head=$(gh api "repos/$repo/git/ref/heads/$base" --jq .object.sha)
gh api -X POST "repos/$repo/git/refs" -f "ref=refs/heads/$branch" -f "sha=$head" > /dev/null

# createCommitOnBranch, not git push or the contents API: GitHub signs what it creates here.
# shellcheck disable=SC2016 # the $names belong to GraphQL
query='mutation($repo: String!, $branch: String!, $head: GitObjectID!, $title: String!, $content: Base64String!) {
  createCommitOnBranch(input: {
    branch: {repositoryNameWithOwner: $repo, branchName: $branch},
    expectedHeadOid: $head,
    message: {headline: $title},
    fileChanges: {additions: [{path: "Formula/wink-cli.rb", contents: $content}]}
  }) { commit { oid } }
}'
content=$(base64 < "$formula" | tr -d '\n')
commit=$(gh api graphql -f "query=$query" -f "repo=$repo" -f "branch=$branch" -f "head=$head" \
  -f "title=$title" -f "content=$content" --jq .data.createCommitOnBranch.commit.oid)

url=$(gh pr create --repo "$repo" --base "$base" --head "$branch" --title "$title" \
  --body "The formula of wink-cli $version, made by the release of wink-travel/cli.")

# GitHub needs a moment to decide that a new pull request can be merged.
for ((i = 1; i <= attempts; i++)); do
  if gh pr merge "$url" --repo "$repo" --squash --delete-branch --match-head-commit "$commit"; then
    echo "Published wink-cli $version to $repo."
    exit 0
  fi
  sleep "$pause"
done
die "could not merge $url. Look at it, then run this deployment again."
