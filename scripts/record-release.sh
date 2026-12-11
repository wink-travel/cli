#!/usr/bin/env bash
# Records the release that is being promoted: the tag on the commit that was built, and its GitHub release,
# as a draft until upload-release.sh has attached the files. Run first by the Bamboo "CLI" deployment with
# GH_TOKEN set to a token of an organization owner (only owners may create release tags). Running it again
# is safe: it creates only what is missing, and it refuses before writing anything.
#
#   record-release.sh <directory holding TAG, COMMIT, PREVIOUS and NOTES.md>
set -euo pipefail

repo=wink-travel/cli
dir=${1:?usage: record-release.sh <directory>}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

[[ -n "${GH_TOKEN:-}" ]] || die "GH_TOKEN is not set"
tag=$(<"$dir/TAG")
commit=$(<"$dir/COMMIT")
previous=$(<"$dir/PREVIOUS")
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "'$tag' is not a release tag"
[[ "$commit" =~ ^[0-9a-f]{40}$ ]] || die "'$commit' is not a commit"
[[ -s "$dir/NOTES.md" ]] || die "$tag has nothing to release: there is no change to list since $previous."

refs=$(gh api --paginate "repos/$repo/git/matching-refs/tags/v" --jq '.[].ref')
releases=$(sed -n 's#^refs/tags/\(v[0-9]*\.[0-9]*\.[0-9]*\)$#\1#p' <<< "$refs" | sort -V)
latest=$(tail -n 1 <<< "$releases")
newest=$(printf '%s\n%s\n' "$latest" "$tag" | sort -V | tail -n 1)
[[ "$newest" == "$tag" ]] || die "release $latest is newer than $tag. Deploy a newer build."

# Polling builds a commit once, so one built before the last promotion is only made again by hand.
rebuild="Deploy a newer build; if there is none, run CLI-CLI by hand to build master again."

tagged=false
if grep -qxF "$tag" <<< "$releases"; then
  # commits/<tag> follows an annotated tag to its commit.
  at=$(gh api "repos/$repo/commits/$tag" --jq .sha)
  [[ "$at" == "$commit" ]] || die "tag $tag is already on $at, not on $commit. $rebuild"
  tagged=true
else
  [[ "$latest" == "$previous" ]] ||
    die "${latest:-no release} was released since this build was made after ${previous:-no release}. $rebuild"
fi

# Looked up before anything is written. Only "not found" means there is no release.
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
released=true
if ! gh release view "$tag" --repo "$repo" > /dev/null 2> "$scratch/error"; then
  grep -q "release not found" "$scratch/error" || {
    cat "$scratch/error" >&2
    die "cannot tell whether release $tag exists"
  }
  released=false
fi

if [[ "$tagged" == false ]]; then
  gh api -X POST "repos/$repo/git/refs" -f "ref=refs/tags/$tag" -f "sha=$commit" > /dev/null
  echo "Tagged $commit as $tag."
fi
if [[ "$released" == false ]]; then
  # The notes without their changelog heading.
  tail -n +2 "$dir/NOTES.md" > "$scratch/notes"
  gh release create "$tag" --repo "$repo" --draft --verify-tag --title "$tag" -F "$scratch/notes" > /dev/null
  echo "Created the draft release $tag."
fi
