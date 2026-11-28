#!/usr/bin/env bash
# Prints the release-candidate version of the current commit: X.Y.Z-rc.<build number>, where X.Y.Z
# is the version release.bash would pick next. Needs the full history and the release tags.
set -euo pipefail

build=${1:?usage: rc-version.sh <build number>}
config=${CLIFF_CONFIG:-"$(cd "$(dirname "$0")/.." && pwd)/cliff.toml"}

latest=$(git tag --merged HEAD --list 'v*' --sort=-v:refname | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ && !n++')
next=$(git-cliff --config "$config" --bumped-version)

# With nothing releasable since the last release git-cliff returns that release again, and a
# candidate of an already released version would sort below it.
if [[ "$next" == "$latest" ]]; then
  next="${latest%.*}.$((${latest##*.} + 1))"
fi

echo "${next#v}-rc.${build}"
