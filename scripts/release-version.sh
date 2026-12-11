#!/usr/bin/env bash
# Works out the version and release notes of the commit being built, and writes them for the deployment.
# Run by the production build at the repository root, with full history and tags. It changes nothing.
#
#   release-version.sh <out directory>
#
# TAG (vX.Y.Z), COMMIT, PREVIOUS (the latest release below TAG), NOTES.md (empty when there is nothing
# to list) and version.properties.
set -euo pipefail

out=${1:?usage: release-version.sh <out directory>}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

# Release tags of the repository, newest first.
releases=$(git tag --list 'v*' --sort=-v:refname | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/')
latest=$(awk 'NR == 1' <<< "$releases")
tag=$(git tag --points-at HEAD --list 'v*' --sort=-v:refname | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ && !n++')

if [[ -n "$tag" ]]; then
  section=$(git-cliff --config cliff.toml --current --strip header)
else
  [[ -z "$latest" ]] || git merge-base --is-ancestor "$latest^{commit}" HEAD ||
    die "this commit does not contain release $latest. Build a newer commit."
  tag=$(git-cliff --config cliff.toml --bumped-version)
  # Commits that cliff.toml leaves out do not bump. The build still needs a version of its own.
  if [[ "$tag" == "$latest" ]]; then
    IFS=. read -r major minor patch <<< "${latest#v}"
    tag="v$major.$minor.$((patch + 1))"
  fi
  section=$(git-cliff --config cliff.toml --unreleased --tag "$tag" --strip header)
fi
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "git-cliff gave no version, but '$tag'"

previous=""
if [[ -n "$releases" ]]; then
  previous=$(printf '%s\n%s\n' "$releases" "$tag" | sort -u -V |
    awk -v tag="$tag" '$0 == tag { print last; exit } { last = $0 }')
fi

mkdir -p "$out"
echo "$tag" > "$out/TAG"
git rev-parse HEAD > "$out/COMMIT"
echo "$previous" > "$out/PREVIOUS"
echo "version=${tag#v}" > "$out/version.properties"
if grep -q '^- ' <<< "$section"; then
  printf '%s\n' "$section" > "$out/NOTES.md"
else
  : > "$out/NOTES.md"
fi
echo "This build is $tag, after ${previous:-no earlier release}."
