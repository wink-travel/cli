#!/usr/bin/env bash
# Runs the staging smoke suite on the binary that is about to be released: the one inside the archive
# goreleaser made for this machine, not a fresh build. The production plan runs it before it hands the
# files to the deployment, so a release that fails here publishes nothing.
#
#   smoke-release.sh <dist directory>
#
# Needs what e2e-smoke.sh needs: WINK_CLIENT_ID and WINK_CLIENT_SECRET of a STAGING machine client.
set -euo pipefail

dist=${1:?usage: smoke-release.sh <dist directory>}
target="$(go env GOOS)_$(go env GOARCH)"

shopt -s nullglob
archives=("$dist"/wink_*_"$target".tar.gz)
shopt -u nullglob
if [ "${#archives[@]}" -ne 1 ]; then
  echo "ERROR: no archive for $target in $dist (found ${#archives[@]})" >&2
  exit 1
fi

unpacked=$(mktemp -d)
trap 'rm -rf "$unpacked"' EXIT
tar -xzf "${archives[0]}" -C "$unpacked" wink

# The binary under test gets the staging client and nothing else that is secret. Bamboo puts every
# variable in the environment as bamboo_<NAME> as well, so those go too.
for name in $(compgen -e); do
  case "$name" in
    WINK_CLIENT_SECRET) ;;
    bamboo_* | *COSIGN* | *TOKEN* | *SECRET* | *PASSWORD* | *PRIVATE* | *KEY*) unset "$name" ;;
  esac
done

WINK_BIN="$unpacked/wink" "$(dirname "$0")/e2e-smoke.sh"
