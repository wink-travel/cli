#!/usr/bin/env bash
# Pushes ghcr.io/wink-travel/cli:<version> (and :latest) from the files of a release, then signs the image with
# the cosign key. Run by the Bamboo "CLI" deployment with GHCR_TOKEN, COSIGN_PRIVATE_KEY and COSIGN_PASSWORD set.
# It never replaces a version that is already published, and fails when that version has no signature of this
# key, so running it again is safe.
#
#   push-image.sh <directory holding TAG, Dockerfile, cosign.pub and the linux archives>
set -euo pipefail

image=ghcr.io/wink-travel/cli
dir=${1:?usage: push-image.sh <directory>}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

: "${GHCR_TOKEN:?GHCR_TOKEN is not set}"
: "${COSIGN_PRIVATE_KEY:?COSIGN_PRIVATE_KEY is not set}"
tag=$(<"$dir/TAG")
version=${tag#v}

context=""
# The login is kept in the agent's Docker config: take it out again, whatever happens.
cleanup() {
  docker logout ghcr.io > /dev/null 2>&1 || true
  [[ -z "$context" ]] || rm -rf "$context"
}
trap cleanup EXIT

# The token goes in on stdin, never on a command line.
printf '%s' "$GHCR_TOKEN" | docker login ghcr.io --username wink-travel --password-stdin > /dev/null

# An earlier run may have pushed it. It is only left alone when this key signed it. Nothing is signed after the
# fact: whoever can write to the registry could have put the image there.
if docker buildx imagetools inspect "$image:$version" > /dev/null 2>&1; then
  digest=$(docker buildx imagetools inspect "$image:$version" --format '{{.Manifest.Digest}}')
  [[ "$digest" == sha256:* ]] || die "cannot read the digest of $image:$version"
  cosign verify --key "$dir/cosign.pub" --insecure-ignore-tlog "$image@$digest" > /dev/null ||
    die "$image:$version is published with no verified signature. If an earlier run stopped before signing it, delete that version of the package on GitHub, then run this deployment again."
  echo "$image:$version is already published and signed, skipping."
  exit 0
fi

context=$(mktemp -d)
for arch in amd64 arm64; do
  archive="$dir/wink_${version}_linux_$arch.tar.gz"
  [[ -f "$archive" ]] || die "expected file is missing: $archive"
  mkdir -p "$context/linux/$arch"
  tar -xzf "$archive" -C "$context/linux/$arch" wink
done
cp "$dir/Dockerfile" "$context/Dockerfile"

metadata="$context/metadata.json"
docker buildx build "$context" \
  --platform linux/amd64,linux/arm64 \
  --tag "$image:$version" --tag "$image:latest" \
  --label "org.opencontainers.image.source=https://github.com/wink-travel/cli" \
  --label "org.opencontainers.image.version=$version" \
  --label "org.opencontainers.image.licenses=Apache-2.0" \
  --provenance=false --push --metadata-file "$metadata"

digest=$(sed -n 's/.*"containerimage.digest": *"\([^"]*\)".*/\1/p' "$metadata")
[[ -n "$digest" ]] || die "the build did not report an image digest"

# Sign the digest, not the tag. Offline, like the archives: verify with --insecure-ignore-tlog.
cosign sign --key env://COSIGN_PRIVATE_KEY --use-signing-config=false --tlog-upload=false --yes "$image@$digest"
echo "Pushed and signed $image:$version ($digest)."
