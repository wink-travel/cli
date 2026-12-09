#!/usr/bin/env bash
# The nightly agent e2e against staging: Claude Code, on a subscription login, is asked to do real jobs
# with the wink CLI and the wink-cli skill, and the staging state decides whether each job worked. Every
# task runs even when one fails.
#
# Exit codes: 0 all tasks passed; 1 a task failed (the skill or the CLI regressed); 2 the run could not
# happen (no client, no subscription login, staging not answering). The code is also written to
# WINK_E2E_EXITFILE (default e2e-agent-exit.txt), so that a later Bamboo task can tell 1 from 2.
#
# Needs WINK_CLIENT_ID and WINK_CLIENT_SECRET of a STAGING machine client, read from the environment only
# and never echoed. WINK_BIN is the wink to test (default: wink) and CLAUDE_BIN the claude to drive
# (default: claude). WINK_E2E_ACCOUNT is the account to act on (default: the "B TEST" e2e property).
# WINK_E2E_REPORT is where the report goes (default: e2e-agent-report.txt) and WINK_E2E_TRANSCRIPTS the
# directory of stream-json transcripts (default: e2e-agent-transcripts). WINK_E2E_RETRY_WAIT is the seconds
# between warm-up attempts (default 15). WINK_AGENT_TASK_TIMEOUT (default 300) and WINK_AGENT_RUN_TIMEOUT
# (default 1200) are the seconds one task and the whole run may take.
set -uo pipefail

wink=${WINK_BIN:-wink}
claude=${CLAUDE_BIN:-claude}
report=${WINK_E2E_REPORT:-e2e-agent-report.txt}
exitfile=${WINK_E2E_EXITFILE:-e2e-agent-exit.txt}
transcripts=${WINK_E2E_TRANSCRIPTS:-e2e-agent-transcripts}
# shellcheck disable=SC2034 # used by the tasks
task_timeout=${WINK_AGENT_TASK_TIMEOUT:-300}
# shellcheck disable=SC2034 # used by the tasks
run_timeout=${WINK_AGENT_RUN_TIMEOUT:-1200}

# A stray key must never turn a subscription run into a billed one.
unset ANTHROPIC_API_KEY ANTHROPIC_AUTH_TOKEN CLAUDE_CODE_USE_BEDROCK CLAUDE_CODE_USE_VERTEX

export WINK_ENV=staging
# A nightly run must never act on, or leave anything in, the home of whoever runs it.
WINK_CONFIG_DIR=$(mktemp -d)
export WINK_CONFIG_DIR

failures=()
: > "$report"
mkdir -p "$transcripts"

say() { echo "$*" | tee -a "$report"; }

task_ok() { say "ok    $1"; }

# task_fail <name> <why>: the task failed; the run goes on.
task_fail() {
  say "FAIL  $1"
  [ -n "${2:-}" ] && say "        $2"
  failures+=("$1")
}

# infra_stop <why>: the run cannot happen, which is not a regression.
infra_stop() {
  say "STOP  $1"
  exit 2
}

# The exit code is written last, so that every exit path (a stop, a failure, a pass) leaves it behind.
finish() {
  local code=$?
  rm -rf "$WINK_CONFIG_DIR"
  echo "$code" > "$exitfile"
}
trap finish EXIT

[ -n "${WINK_CLIENT_ID:-}" ] || infra_stop "WINK_CLIENT_ID is not set"
[ -n "${WINK_CLIENT_SECRET:-}" ] || infra_stop "WINK_CLIENT_SECRET is not set"
command -v "$wink" > /dev/null 2>&1 || infra_stop "wink is not on the PATH"
command -v "$claude" > /dev/null 2>&1 || infra_stop "claude is not on the PATH"

# Only a subscription login may run: an API key login would bill. No jq here (the repo's scripts do not
# use it and the Bamboo agent is not promised to have it), so the two fields are read with sed.
auth=$("$claude" auth status 2> /dev/null | tr -d '\n') || true
field() { printf '%s' "$auth" | sed -n "s/.*\"$1\" *: *\"\{0,1\}\([^\",}]*\).*/\1/p"; }
[ "$(field loggedIn)" = "true" ] || infra_stop "claude is not logged in"
[ "$(field authMethod)" = "claude.ai" ] || infra_stop "claude is not on a subscription login (auth method: $(field authMethod))"

say "wink agent e2e against staging, version $("$wink" version --jq .version 2> /dev/null | tr -d '"')"

# The first token request after a quiet night can time out while staging's sign-in server wakes up. Ask
# for one until it answers, so that a cold start is not a failed night.
ready=""
for attempt in 1 2 3; do
  if "$wink" auth status > /dev/null 2>&1; then
    ready=1
    break
  fi
  [ "$attempt" -lt 3 ] && sleep "${WINK_E2E_RETRY_WAIT:-15}"
done
[ -n "$ready" ] || infra_stop "staging does not answer to wink auth status"

# The e2e property of the web suite: staging's "B TEST". Never point this at a real property.
export WINK_ACCOUNT=${WINK_E2E_ACCOUNT:-019f690e-b268-75e9-8a3c-f6bc37ccbb41}

# The tasks go here.

if [ "${#failures[@]}" -gt 0 ]; then
  say ""
  say "${#failures[@]} task(s) failed: ${failures[*]}"
  exit 1
fi
say ""
say "all tasks passed"
