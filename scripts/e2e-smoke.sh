#!/usr/bin/env bash
# The nightly smoke suite against staging: read-only calls, one per group, and one reversible write
# (a webhook is created, then deleted). Every step runs even when one fails; the exit code is 1 when any
# did, and the report names them.
#
# Needs WINK_CLIENT_ID and WINK_CLIENT_SECRET of a STAGING machine client. WINK_BIN is the wink to
# test (default: wink on PATH). WINK_E2E_ACCOUNT is the account to act on (default: "B TEST", the e2e
# property of the web e2e suite). WINK_E2E_REPORT is where the report goes (default: e2e-report.txt).
# WINK_E2E_RETRY_WAIT is the seconds to wait between warm-up attempts (default 15).
# The secret is read from the environment only and is never echoed.
set -uo pipefail

: "${WINK_CLIENT_ID:?WINK_CLIENT_ID is not set}"
: "${WINK_CLIENT_SECRET:?WINK_CLIENT_SECRET is not set}"
wink=${WINK_BIN:-wink}
report=${WINK_E2E_REPORT:-e2e-report.txt}
export WINK_ENV=staging
# A nightly run must never act on, or leave anything in, the home of whoever runs it.
WINK_CONFIG_DIR=$(mktemp -d)
export WINK_CONFIG_DIR

failures=()
webhook=""
: > "$report"

say() { echo "$*" | tee -a "$report"; }

# run <name> <command...>: a step passes when the command exits 0.
run() {
  local name=$1
  shift
  if out=$("$@" 2>&1); then
    say "ok    $name"
  else
    say "FAIL  $name"
    printf '%s\n' "$out" | head -20 | sed 's/^/        /' | tee -a "$report"
    failures+=("$name")
  fi
}

cleanup() {
  if [ -n "$webhook" ]; then
    "$wink" webhooks delete "$webhook" --yes > /dev/null 2>&1 || say "WARN  webhook $webhook was not deleted: remove it by hand"
  fi
  rm -rf "$WINK_CONFIG_DIR"
}
trap cleanup EXIT

say "wink e2e against staging, version $("$wink" version --jq .version 2> /dev/null | tr -d '"')"

# The first token request after a quiet night can time out while staging's sign-in server wakes up. Ask
# for one until it answers, so that a cold start is not a failed night; the steps below still check it.
for attempt in 1 2 3; do
  "$wink" auth status > /dev/null 2>&1 && break
  [ "$attempt" -lt 3 ] && sleep "${WINK_E2E_RETRY_WAIT:-15}"
done

run "auth status" "$wink" auth status
run "account list" "$wink" account list

# The e2e property of the web suite (monorepo-typescript, docs/e2e-staging-ci.md): staging's "B TEST".
# Never point this at a real property: the write below creates a webhook on it.
export WINK_ACCOUNT=${WINK_E2E_ACCOUNT:-019f690e-b268-75e9-8a3c-f6bc37ccbb41}

# One get per group. Keep this list the same as internal/cmd/testdata/fixtures.
while IFS= read -r line; do
  # shellcheck disable=SC2086 # the words of one command
  run "$line" "$wink" $line -o json
done << 'GETS'
booking-engine lookup show-searchable-cities
channel-manager ping
extranet activity list
link-manager shortened-url show-list
payment ledger get-available-balance
reference country list
settings customization show-primary-application-configuration
social settings show-managed-social-settings
studio analytics show-booking-overview
user analytics show-chart-requests
webhooks list
GETS

run "api passthrough" "$wink" api /reference-data/country/list

# The one write, which undoes itself.
if [ -n "${WINK_ACCOUNT:-}" ]; then
  name=$("$wink" account get "$WINK_ACCOUNT" --jq '.name' 2> /dev/null | tr -d '"' || true)
  body=$(printf '{"name":"wink-cli-e2e","enabled":false,"eventUrl":"https://example.invalid/wink-cli-e2e","eventList":["booking.create"],"entity":{"identifier":"%s","name":"%s"}}' "$WINK_ACCOUNT" "${name:-e2e}")
  webhook=$(printf '%s' "$body" | "$wink" webhooks create --data - --jq '.webhook.id' 2> /dev/null | tr -d '"' || true)
  [ "$webhook" = "null" ] && webhook=""
  if [ -n "$webhook" ]; then
    say "ok    webhooks create"
    run "webhooks show" "$wink" webhooks show "$webhook"
    if "$wink" webhooks delete "$webhook" --yes > /dev/null 2>&1; then
      say "ok    webhooks delete"
      webhook=""
    else
      say "FAIL  webhooks delete"
      failures+=("webhooks delete")
    fi
  else
    say "FAIL  webhooks create"
    failures+=("webhooks create")
  fi
fi

if [ "${#failures[@]}" -gt 0 ]; then
  say ""
  say "${#failures[@]} step(s) failed: ${failures[*]}"
  exit 1
fi
say ""
say "all steps passed"
