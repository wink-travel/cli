#!/usr/bin/env bash
# Opens an issue for a failed nightly e2e run, or adds a comment to the one that is already open, so a
# run of bad nights is one issue. Needs gh and GH_TOKEN (issues: write on the repository only).
# Usage: scripts/e2e-report-issue.sh <report file> <build url>
# E2E_ISSUE_DRY_RUN=1 prints what it would do and touches nothing.
# E2E_ISSUE_TITLE, E2E_ISSUE_LABEL, E2E_ISSUE_LABEL_DESCRIPTION and E2E_ISSUE_INTRO (the first line of
# the body) let another nightly suite report under its own issue.
set -euo pipefail

report=${1:?usage: e2e-report-issue.sh <report file> <build url>}
url=${2:?usage: e2e-report-issue.sh <report file> <build url>}
repo=wink-travel/cli
label=${E2E_ISSUE_LABEL:-e2e-failure}
title=${E2E_ISSUE_TITLE:-Nightly staging e2e is failing}
label_description=${E2E_ISSUE_LABEL_DESCRIPTION:-The nightly staging e2e failed}
intro=${E2E_ISSUE_INTRO:-The nightly smoke suite against staging failed.}

# The repository is public: the issue names the failed steps only. What staging answered stays in the
# build's report artifact, since it may hold account names or ids.
if [ -s "$report" ]; then
  steps=$(grep -E '^(FAIL|WARN) |(step|task)\(s\) failed' "$report" | head -c 2000 || true)
else
  steps="The run stopped before the suite started (a missing variable or a failed build)."
fi
body=$(printf '%s\n\nBuild: %s\n\n```\n%s\n```\n' "$intro" "$url" "$steps")

if [ "${E2E_ISSUE_DRY_RUN:-}" = "1" ]; then
  echo "would open or update the issue '$title' (label '$label') on $repo:"
  echo "$body"
  exit 0
fi

gh label create "$label" --repo "$repo" --color d93f0b --description "$label_description" 2> /dev/null || true
existing=$(gh issue list --repo "$repo" --label "$label" --state open --json number --jq '.[0].number // empty')
if [ -z "$existing" ]; then
  # An issue can be left without its label. Find one of ours by its title too; only ours, as anyone can
  # open an issue with this title on a public repository.
  existing=$(gh issue list --repo "$repo" --author @me --state open --json number,title --jq "map(select(.title == \"$title\"))[0].number // empty")
fi
if [ -n "$existing" ]; then
  gh issue comment "$existing" --repo "$repo" --body "$body"
else
  # Labelled in a second step, so that a label that is refused is reported and the issue still exists.
  created=$(gh issue create --repo "$repo" --title "$title" --body "$body")
  echo "$created"
  gh issue edit "$created" --repo "$repo" --add-label "$label" > /dev/null || echo "WARN  could not label $created with $label" >&2
fi
