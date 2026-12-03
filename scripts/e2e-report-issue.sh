#!/usr/bin/env bash
# Opens an issue for a failed nightly e2e run, or adds a comment to the one that is already open, so a
# run of bad nights is one issue. Needs gh and GH_TOKEN (issues: write on the repository only).
# Usage: scripts/e2e-report-issue.sh <report file> <build url>
# E2E_ISSUE_DRY_RUN=1 prints what it would do and touches nothing.
set -euo pipefail

report=${1:?usage: e2e-report-issue.sh <report file> <build url>}
url=${2:?usage: e2e-report-issue.sh <report file> <build url>}
repo=wink-travel/cli
label=e2e-failure
title="Nightly staging e2e is failing"

body=$(printf 'The nightly smoke suite against staging failed.\n\nBuild: %s\n\n```\n%s\n```\n' "$url" "$(head -c 6000 "$report")")

if [ "${E2E_ISSUE_DRY_RUN:-}" = "1" ]; then
  echo "would open or update the issue '$title' on $repo:"
  echo "$body"
  exit 0
fi

gh label create "$label" --repo "$repo" --color d93f0b --description "The nightly staging e2e failed" 2> /dev/null || true
existing=$(gh issue list --repo "$repo" --label "$label" --state open --json number --jq '.[0].number // empty')
if [ -n "$existing" ]; then
  gh issue comment "$existing" --repo "$repo" --body "$body"
else
  gh issue create --repo "$repo" --label "$label" --title "$title" --body "$body"
fi
