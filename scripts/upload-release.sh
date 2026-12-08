#!/usr/bin/env bash
# Attaches the built files to the GitHub release that release.bash creates. Run by the Bamboo "CLI"
# deployment with GH_TOKEN set. It never creates a release and never replaces an asset, so running
# it again after a partial upload is safe.
#
#   upload-release.sh <directory holding TAG, the archives, their .sbom.json files, checksums.txt and its .bundle>
set -euo pipefail

repo=wink-travel/cli
dir=${1:?usage: upload-release.sh <directory>}
attempts=${WAIT_ATTEMPTS:-90}
pause=${WAIT_SECONDS:-10}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

tag=$(<"$dir/TAG")

# The tag push starts the build, and release.bash creates the release just after it.
found=false
for ((i = 0; i < attempts; i++)); do
  if gh release view "$tag" --repo "$repo" > /dev/null 2>&1; then
    found=true
    break
  fi
  sleep "$pause"
done
[[ "$found" == true ]] || die "no GitHub release for $tag. Create it, then run this deployment again."

assets=$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[] | "\(.name) \(.state) \(.digest // "")"')

# checksums.txt goes last: its presence means everything else is there, signature included.
shopt -s nullglob
archives=("$dir"/*.tar.gz "$dir"/*.zip)
sboms=("$dir"/*.sbom.json)
shopt -u nullglob
[[ ${#archives[@]} -gt 0 ]] || die "no archives in $dir"
[[ ${#sboms[@]} -eq ${#archives[@]} ]] || die "${#archives[@]} archives but ${#sboms[@]} SBOMs in $dir: every archive needs one"
files=("${archives[@]}" "${sboms[@]}" "$dir/checksums.txt.bundle" "$dir/checksums.txt")
missing=()

# Compare everything before uploading anything.
for file in "${files[@]}"; do
  [[ -f "$file" ]] || die "expected file is missing: $file"
  name=${file##*/}
  state=$(awk -v name="$name" '$1 == name { print $2 }' <<< "$assets")
  if [[ -z "$state" ]]; then
    missing+=("$file")
    continue
  fi
  [[ "$state" == uploaded ]] ||
    die "$name on release $tag is only partly uploaded. Run 'gh release delete-asset $tag $name --repo $repo', then this deployment again."
  published=$(awk -v name="$name" '$1 == name { print $3 }' <<< "$assets")
  local_digest="sha256:$(shasum -a 256 "$file" | cut -d ' ' -f 1)"
  [[ "$published" == "$local_digest" ]] ||
    die "$name is already on release $tag with different content ($published, built $local_digest). Not replacing it."
  echo "$name is already published, skipping."
done

for file in ${missing[@]+"${missing[@]}"}; do
  echo "Uploading ${file##*/} to $tag..."
  gh release upload "$tag" "$file" --repo "$repo"
done
