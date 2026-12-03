#!/usr/bin/env bash
# Fails when the total coverage of a Go cover profile is below a minimum, leaving out generated code.
# Usage: scripts/coverage-gate.sh <profile> [minimum percent, default 80]
set -euo pipefail

profile=${1:?usage: coverage-gate.sh <profile> [minimum percent]}
minimum=${2:-80}
# Code that "make generate" writes is tested by comparing it with the specs, not statement by statement.
excluded='/internal/cmd/generated/'

# A profile line is "file:from,to statements count". Total = covered statements / all statements,
# the same figure "go tool cover -func" prints, but without needing the sources.
total=$(grep -v -F "$excluded" "$profile" | awk '
  /^mode:/ { next }
  { all += $(NF - 1); if ($NF > 0) covered += $(NF - 1) }
  END { if (all > 0) printf "%.1f", 100 * covered / all }')
if [ -z "$total" ]; then
  echo "coverage gate: no statements found in $profile" >&2
  exit 1
fi

echo "Total coverage (generated code excluded): ${total}%, minimum ${minimum}%"
if ! awk -v t="$total" -v m="$minimum" 'BEGIN { exit !(t + 0 >= m + 0) }'; then
  echo "coverage gate FAILED: ${total}% is below ${minimum}%" >&2
  exit 1
fi
