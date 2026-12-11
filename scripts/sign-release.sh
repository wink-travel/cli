#!/usr/bin/env bash
# Signs checksums.txt of the release being promoted, so that only released files ever carry a signature. Run
# by the Bamboo "CLI" deployment with GH_TOKEN, COSIGN_PRIVATE_KEY and COSIGN_PASSWORD set. A second signature
# would differ from the first, so when the release already has one, that one is downloaded instead.
#
#   sign-release.sh <directory holding TAG, checksums.txt and cosign.pub>
set -euo pipefail

repo=wink-travel/cli
dir=${1:?usage: sign-release.sh <directory>}

: "${GH_TOKEN:?GH_TOKEN is not set}"
: "${COSIGN_PRIVATE_KEY:?COSIGN_PRIVATE_KEY is not set}"
tag=$(<"$dir/TAG")
bundle="$dir/checksums.txt.bundle"

assets=$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[] | "\(.name) \(.state)"')
if grep -qx "checksums.txt.bundle uploaded" <<< "$assets"; then
  echo "$tag is already signed."
  gh release download "$tag" --repo "$repo" -p checksums.txt.bundle -D "$dir" --clobber
else
  cosign sign-blob --key=env://COSIGN_PRIVATE_KEY --bundle="$bundle" \
    --use-signing-config=false --tlog-upload=false --yes "$dir/checksums.txt"
fi

# The signature must verify against the public key of the repository before anything is published.
cosign verify-blob --key "$dir/cosign.pub" --bundle "$bundle" --insecure-ignore-tlog "$dir/checksums.txt"
