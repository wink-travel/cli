#!/usr/bin/env bash
# Mirrors the CLI agent skills (skills/wink-cli*) into a checkout of wink-travel/wink-skills, so that people who
# look for Wink skills there find them. Run from the root of this repository; it only changes the files of the
# checkout it is given. It never commits, pushes or opens a pull request: that is the job of the release step.
#
#   mirror-skills.sh <checkout of wink-skills> [release label]
#
# What it does in the checkout:
#   - writes skills/wink-cli*/ with a header in every Markdown file naming it as generated, with the source
#     repository and commit (in SKILL.md the header follows the frontmatter, which has to stay first);
#   - records the hash of every file it wrote in .mirror/wink-cli.sha256;
#   - keeps a block in README.md that lists the skills and points to "wink skills install", and a block in
#     .prettierignore for the mirrored paths (the files are generated, not formatted there);
#   - never overwrites a file that no longer matches the recorded hash, nor one it did not write: it reports
#     it ("hand edit:" / "unmanaged:") and leaves it. Exit status 3 means something was reported.
# The metadata.version of each skill is the one of this repository: wink-skills tags do not rename it.
set -euo pipefail

source_repo=wink-travel/cli
manifest=.mirror/wink-cli.sha256
readme_start='<!-- wink-cli-skills:start -->'
readme_end='<!-- wink-cli-skills:end -->'
ignore_start='# wink-cli-mirror:start'
ignore_end='# wink-cli-mirror:end'

die() {
  echo "ERROR: $*" >&2
  exit 1
}

target=${1:?usage: mirror-skills.sh <checkout of wink-skills> [release label]}
[[ -d skills/wink-cli && -f skills/wink-cli/SKILL.md ]] || die "run this from the root of the cli repository"
[[ -d "$target/skills" && -f "$target/package.json" && -f "$target/README.md" ]] || die "$target is not a checkout of wink-skills"
target=$(cd "$target" && pwd)

commit=$(git rev-parse HEAD)
label=${2:-$(git describe --tags --exact-match 2> /dev/null || git rev-parse --short HEAD)}
[[ "$label" =~ ^[A-Za-z0-9._+-]+$ ]] || die "the release label may only hold letters, digits and . _ + -"

scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT

sha256() {
  if command -v sha256sum > /dev/null; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

header="<!-- GENERATED from $source_repo at $commit ($label). Do not edit here: change it in $source_repo. -->"

# The recorded hashes: "<hash>  <path>".
recorded() { # path -> hash, empty when unknown
  [[ -f "$target/$manifest" ]] || return 0
  awk -v p="$1" '{ h = $1; $1 = ""; sub(/^ +/, ""); if ($0 == p) print h }' "$target/$manifest"
}

reported=0
report() {
  echo "$1"
  reported=1
}

# Renders one source file with its header into $2.
render() {
  case "$1" in
    */SKILL.md)
      # The frontmatter has to stay the first thing in the file.
      awk -v header="$header" '
        NR == 1 && $0 != "---" { exit 1 }
        { print }
        NR > 1 && $0 == "---" && !done { print ""; print header; done = 1 }
      ' "$1" > "$2" || die "$1 has no frontmatter"
      ;;
    *.md) { echo "$header"; echo; cat "$1"; } > "$2" ;;
    *) cp "$1" "$2" ;;
  esac
}

# Replaces the block between two markers in a file, or adds it: before the first line equal to $4 when there is
# one, else at the end.
put_block() { # file start end before; the block (markers included) is on stdin
  local file=$1 start=$2 end=$3 before=${4:-}
  cat > "$scratch/block"
  awk -v start="$start" -v end="$end" -v before="$before" -v blockfile="$scratch/block" '
    function emit(   line) { while ((getline line < blockfile) > 0) print line; close(blockfile) }
    { lines[NR] = $0 }
    $0 == start && !has { has = 1; s = NR }
    has && $0 == end && !e { e = NR }
    before != "" && $0 == before && !b { b = NR }
    END {
      for (i = 1; i <= NR; i++) {
        if (has && i == s) { emit(); i = e; continue }
        if (!has && b && i == b) { emit(); print "" }
        print lines[i]
      }
      if (!has && !b) { if (NR > 0 && lines[NR] != "") print ""; emit() }
    }
  ' "$file" > "$scratch/edited"
  cp "$scratch/edited" "$file"
}

# The files to mirror: every file of the wink-cli skills, and nothing else (not skills/evals, not embed.go).
sources="$scratch/sources"
find skills -type f \( -path 'skills/wink-cli/*' -o -path 'skills/wink-cli-*/*' \) | LC_ALL=C sort > "$sources"
[[ -s "$sources" ]] || die "found no skill files"

new_manifest="$scratch/manifest"
: > "$new_manifest"

while IFS= read -r path; do
  rendered="$scratch/rendered"
  render "$path" "$rendered"
  dest="$target/$path"
  hash=$(sha256 "$rendered")
  want=$(recorded "$path")
  if [[ -e "$dest" ]]; then
    if [[ -z "$want" ]]; then
      report "unmanaged: $path exists in wink-skills and was not written by the mirror; left as it is"
      continue
    elif [[ "$(sha256 "$dest")" != "$want" ]]; then
      report "hand edit: $path was changed in wink-skills; left as it is, change it in $source_repo"
      echo "$want  $path" >> "$new_manifest"
      continue
    fi
  fi
  mkdir -p "$(dirname "$dest")"
  cp "$rendered" "$dest"
  echo "$hash  $path" >> "$new_manifest"
done < "$sources"

# Files the mirror wrote before and the source no longer has: removed when untouched, reported when not.
if [[ -f "$target/$manifest" ]]; then
  while IFS= read -r line; do
    path=${line#*  }
    grep -qxF "$path" "$sources" && continue
    dest="$target/$path"
    [[ -e "$dest" ]] || continue
    if [[ "$(sha256 "$dest")" == "${line%%  *}" ]]; then
      rm -f "$dest"
      rmdir -p "$(dirname "$dest")" 2> /dev/null || true
    else
      report "hand edit: $path was removed from $source_repo but changed in wink-skills; left as it is"
      echo "$line" >> "$new_manifest"
    fi
  done < "$target/$manifest"
fi

# Anything else inside a mirrored skill folder was put there by hand.
while IFS= read -r found; do
  path=${found#"$target"/}
  grep -qF "  $path" "$new_manifest" || report "unmanaged: $path is in a mirrored skill folder and not in $source_repo; left as it is"
done < <(find "$target"/skills -type f \( -path "$target/skills/wink-cli/*" -o -path "$target/skills/wink-cli-*/*" \) | LC_ALL=C sort)

mkdir -p "$target/.mirror"
LC_ALL=C sort -k2 "$new_manifest" > "$target/$manifest"

{
  echo "$readme_start"
  echo
  echo "## CLI skills"
  echo
  echo "These skills teach an agent to work with the Wink Platform through the [\`wink\` CLI](https://github.com/$source_repo)."
  echo "They are mirrored from $source_repo on every release: do not edit them here."
  echo "Install the CLI, then run \`wink skills install\` to put them in your agent."
  echo
  find skills -mindepth 1 -maxdepth 1 -type d \( -name wink-cli -o -name 'wink-cli-*' \) | LC_ALL=C sort | while IFS= read -r dir; do
    echo "- [\`${dir#skills/}\`](skills/${dir#skills/}/)"
  done
  echo
  echo "$readme_end"
} | put_block "$target/README.md" "$readme_start" "$readme_end" "## Install"

touch "$target/.prettierignore"
printf '%s\n' "$ignore_start" 'skills/wink-cli/' 'skills/wink-cli-*/' "$ignore_end" \
  | put_block "$target/.prettierignore" "$ignore_start" "$ignore_end"

if [[ $reported -ne 0 ]]; then
  echo "Mirrored $(wc -l < "$sources" | tr -d ' ') files from $commit, with the differences above." >&2
  exit 3
fi
echo "Mirrored $(wc -l < "$sources" | tr -d ' ') files from $commit ($label)."
