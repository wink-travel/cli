#!/usr/bin/env bash
# Installs the published formula on this machine and checks it: the last step of the Bamboo "CLI"
# deployment. What it installs it removes again; a wink-cli that was already there is upgraded and kept.
#
#   check-formula.sh <directory holding TAG>
set -euo pipefail

tap=wink-travel/tap
name="$tap/wink-cli"
dir=${1:?usage: check-formula.sh <directory>}
tag=$(<"$dir/TAG")
version=${tag#v}

die() {
  echo "ERROR: $*" >&2
  exit 1
}

# The formula is code from the tap: it gets no secret. Bamboo puts every variable in the environment
# as bamboo_<NAME> as well, so those go too.
for variable in $(compgen -e); do
  case "$variable" in
    bamboo_* | *COSIGN* | *TOKEN* | *SECRET* | *PASSWORD* | *PRIVATE* | *KEY*) unset "$variable" ;;
  esac
done

# Left alone, Homebrew removes and cleans up other packages of the machine along the way.
export HOMEBREW_NO_AUTOREMOVE=1 HOMEBREW_NO_INSTALL_CLEANUP=1 HOMEBREW_NO_AUTO_UPDATE=1

installed_here=false
developer_commands_ran=false
# "brew test" and "brew audit" switch developer mode on, also with HOMEBREW_DEVELOPER set. Left on, "brew update"
# follows Homebrew's development branch on this machine.
developer_off() {
  [[ "$developer_commands_ran" == true ]] || return 0
  brew developer off || echo "WARN: developer mode was not switched off" >&2
}
remove_install() {
  [[ "$installed_here" == true ]] || return 0
  brew uninstall "$name" || echo "WARN: $name was not uninstalled" >&2
  brew untap "$tap" || echo "WARN: $tap was not untapped" >&2
}
cleanup() {
  remove_install
  developer_off
}
trap cleanup EXIT

if brew list --formula wink-cli > /dev/null 2>&1; then
  brew update
  brew upgrade "$name"
else
  # A fresh clone of the tap, so that what was just published is what gets installed.
  tapped=$(brew tap)
  if [[ $'\n'"$tapped"$'\n' == *$'\n'"$tap"$'\n'* ]]; then
    brew untap "$tap"
  fi
  brew tap "$tap"
  installed_here=true
  brew install "$name"
fi

# The installed binary, not whatever else is called wink on the PATH.
prefix=$(brew --prefix wink-cli)
reported=$("$prefix/bin/wink" --version)
got=$(awk '{ print $2 }' <<< "$reported")
# A newer one is right when an older release is deployed again: the tap never goes backwards.
[[ -n "$got" && "$(printf '%s\n%s\n' "$version" "$got" | sort -V | tail -n 1)" == "$got" ]] ||
  die "the installed wink says '$reported', not $version"

developer_commands_ran=true
HOMEBREW_DEVELOPER=1 brew test "$name"
HOMEBREW_DEVELOPER=1 brew audit --strict --online "$name"
echo "$name $got installs, passes its test and its audit."
