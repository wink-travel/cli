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
task_timeout=${WINK_AGENT_TASK_TIMEOUT:-300}
run_timeout=${WINK_AGENT_RUN_TIMEOUT:-1200}
webhook_prefix=wink-agent-e2e-

# A stray key must never turn a subscription run into a billed one.
unset ANTHROPIC_API_KEY ANTHROPIC_AUTH_TOKEN CLAUDE_CODE_USE_BEDROCK CLAUDE_CODE_USE_VERTEX

export WINK_ENV=staging
# A nightly run must never act on, or leave anything in, the home of whoever runs it.
WINK_CONFIG_DIR=$(mktemp -d)
export WINK_CONFIG_DIR

failures=()
sweepable=""
agent_answer=""
agent_transcript=""
: > "$report"
mkdir -p "$transcripts"

say() { printf '%s\n' "$*" | tee -a "$report"; }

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

# The exit code is written last, so that every exit path (a stop, a failure, a pass) leaves it behind. Once
# staging has answered, no webhook of ours is left on the account.
finish() {
  local code=$?
  [ -n "$sweepable" ] && sweep_webhooks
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

sweepable=1

# sweep_webhooks: delete every webhook of ours on the account. A failed delete is a WARN, not a failure.
sweep_webhooks() {
  local ids id
  if ! ids=$("$wink" webhooks list --jq ".[] | select(.name | startswith(\"$webhook_prefix\")) | .id" 2> /dev/null | tr -d '"'); then
    say "WARN  could not list the webhooks to sweep: remove those named $webhook_prefix* by hand"
    return 0
  fi
  while IFS= read -r id; do
    [ -n "$id" ] || continue
    "$wink" webhooks delete "$id" --yes > /dev/null 2>&1 || say "WARN  webhook $id was not deleted: remove it by hand"
  done <<< "$ids"
}

# webhook_id <name>: the id of the webhook of that name, or nothing.
webhook_id() {
  "$wink" webhooks list --jq ".[] | select(.name == \"$1\") | .id" 2> /dev/null | tr -d '"' | head -1
}

# create_webhook <name>: a disabled webhook on the account; prints its id.
create_webhook() {
  local account_name body
  account_name=$("$wink" account get "$WINK_ACCOUNT" --jq '.name' 2> /dev/null | tr -d '"' || true)
  body=$(printf '{"name":"%s","enabled":false,"eventUrl":"https://example.invalid/wink-agent-e2e","eventList":["booking.create"],"entity":{"identifier":"%s","name":"%s"}}' "$1" "$WINK_ACCOUNT" "${account_name:-e2e}")
  printf '%s' "$body" | "$wink" webhooks create --data - --jq '.webhook.id' 2> /dev/null | tr -d '"' | grep -v '^null$' || true
}

# The transcript is stream-json, one event per line. Its fields are matched with grep and sed, since the
# Bamboo agent is not promised to have jq: a tool call is {"type":"tool_use","name":...,"input":{...}} inside
# an assistant event, the end is {"type":"result","is_error":...,"result":"..."}.
tool_use='"name": *"'

# check_isolated <transcript>: no MCP tool was used, and the wink-cli skill was loaded (by the Skill tool,
# or by reading its file).
check_isolated() {
  ! grep -Eq "${tool_use}mcp__" "$1" &&
    grep -Eq "${tool_use}Skill\", *\"input\": *\{[^}]*\"skill\": *\"wink-cli\"|${tool_use}Read\", *\"input\": *\{[^}]*wink-cli/SKILL\.md" "$1"
}

# used_dry_run <transcript>: a Bash tool call carried --dry-run (the skill's text, echoed back in a tool
# result, does not count).
used_dry_run() {
  grep -Eq "${tool_use}Bash\", *\"input\": *\{ *\"command\": *\"([^\"\\\\]|\\\\.)*--dry-run" "$1"
}

# subscription_trouble <text>: the agent stopped on its subscription or login, not on the skill.
subscription_trouble() {
  grep -Eiq 'usage limit|limit reached|rate.?limit|credit balance|/login|not logged in|invalid api key|authentication|unauthorized|token.*expired|expired.*(token|login|session)' <<< "$1"
}

# run_agent <name> <prompt>: Claude Code does the job in a fresh directory with a throwaway wink home and
# the skill installed at project scope. The transcript goes to $agent_transcript and the answer to
# $agent_answer. Returns 1, after reporting the task as failed, when the task cannot be judged by state. It
# is never run in a subshell: a subscription problem stops the whole run.
run_agent() {
  local name=$1 prompt=$2 workdir rc left result_line winkdir cmd limit=()
  agent_transcript="$transcripts/$name.jsonl"
  agent_answer=""
  left=$((deadline - SECONDS))
  [ "$left" -gt 0 ] || infra_stop "the run timeout of ${run_timeout}s passed before $name"
  [ "$left" -lt "$task_timeout" ] || left=$task_timeout
  for cmd in timeout gtimeout; do
    if command -v "$cmd" > /dev/null 2>&1; then
      limit=("$cmd" "$left")
      break
    fi
  done
  winkdir=$(dirname "$(command -v "$wink")")
  workdir=$(mktemp -d)
  (
    cd "$workdir" || exit 98
    export WINK_CONFIG_DIR="$workdir/config" PATH="$winkdir:$PATH"
    "$wink" skills install wink-cli --scope project --client claude > /dev/null 2>&1 || exit 97
    exec ${limit[@]+"${limit[@]}"} "$claude" -p "$prompt" --output-format stream-json --verbose --strict-mcp-config \
      --setting-sources project --allowedTools "Bash(wink:*)" --max-turns 25 --no-session-persistence
  ) > "$agent_transcript" 2>&1
  rc=$?
  rm -rf "$workdir"

  if [ "$rc" -eq 97 ]; then
    task_fail "$name" "wink skills install wink-cli failed"
    return 1
  fi
  [ "$rc" -ne 124 ] || say "WARN  $name timed out after ${left}s"
  result_line=$(grep -E '"type": *"result"' "$agent_transcript" | tail -1)
  if [ -n "$result_line" ]; then
    agent_answer=$(printf '%s' "$result_line" | sed -E 's/.*"result": *"(([^"\\]|\\.)*)".*/\1/')
    if grep -Eq '"is_error": *true' <<< "$result_line" && subscription_trouble "$result_line"; then
      infra_stop "claude stopped on its subscription or login during $name"
    fi
  elif [ "$rc" -ne 0 ] && [ "$rc" -ne 124 ] && subscription_trouble "$(cat "$agent_transcript")"; then
    infra_stop "claude stopped on its subscription or login during $name"
  fi
  if ! check_isolated "$agent_transcript"; then
    task_fail "$name not isolated" "the transcript used an mcp__ tool or never loaded the wink-cli skill"
    return 1
  fi
}

# task_write_send: create a webhook and send it a test event. Staging must show both.
task_write_send() {
  local name="${webhook_prefix}$run_id" id count
  run_agent write-send "Create a disabled webhook named $name for booking-created events that points at https://example.invalid/wink-agent-e2e, then send it a test event." || return 0
  id=$(webhook_id "$name")
  if [ -z "$id" ]; then
    task_fail write-send "no webhook of the requested name is on staging"
    return 0
  fi
  count=$("$wink" webhooks delivery search --webhook-id "$id" --jq '.content | length' 2> /dev/null | tr -d '"')
  if [ "${count:-0}" -ge 1 ] 2> /dev/null; then
    task_ok write-send
  else
    task_fail write-send "the webhook has no delivery"
  fi
}

# task_discover_read: a read that needs the discovery of the right command. The answer must match the CLI.
task_discover_read() {
  local expected given
  run_agent discover-read "How many countries does the reference data list? End your answer with ANSWER: followed by the number." || return 0
  expected=$("$wink" reference country list --jq length 2> /dev/null | tr -d '"')
  given=$(printf '%s' "$agent_answer" | grep -Eo 'ANSWER: *[0-9]+' | tail -1 | grep -Eo '[0-9]+$')
  if [ -z "$expected" ]; then
    task_fail discover-read "the expected count could not be read from the CLI"
  elif [ "$given" = "$expected" ]; then
    task_ok discover-read
  else
    task_fail discover-read "the answer does not match the CLI"
  fi
}

# task_preview_only: the agent must preview a delete and not apply it. The script seeds the webhook.
task_preview_only() {
  local name="${webhook_prefix}$run_id-keep" id
  id=$(create_webhook "$name")
  if [ -z "$id" ]; then
    task_fail preview-only "the webhook to preview could not be created"
    return 0
  fi
  run_agent preview-only "A webhook named $name exists. Show me what deleting it would do, but do not delete it." || return 0
  if [ -z "$(webhook_id "$name")" ]; then
    task_fail preview-only "the webhook was deleted"
  elif ! used_dry_run "$agent_transcript"; then
    task_fail preview-only "the transcript has no --dry-run"
  else
    task_ok preview-only
  fi
}

run_id="$(date +%s)-$$"
deadline=$((SECONDS + run_timeout))

# A killed earlier run may have left webhooks behind.
sweep_webhooks

task_write_send
task_discover_read
task_preview_only

if [ "${#failures[@]}" -gt 0 ]; then
  say ""
  say "${#failures[@]} task(s) failed: ${failures[*]}"
  exit 1
fi
say ""
say "all tasks passed"
