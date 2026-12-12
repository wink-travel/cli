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

# infra_stop <why>: the run cannot go on, which is not a regression in itself: exit 2, unless a task already
# failed, which must not be hidden: then exit 1.
infra_stop() {
  say "STOP  $1"
  [ "${#failures[@]}" -eq 0 ] || exit 1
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
# Both are used from inside each task's directory, so a relative path (make e2e-agent gives bin/wink) must
# be made absolute now.
absolute() {
  case $1 in
    /*) printf '%s' "$1" ;;
    */*) printf '%s' "$PWD/$1" ;;
    *) command -v "$1" ;;
  esac
}
wink=$(absolute "$wink")
claude=$(absolute "$claude")

# Only a subscription login may run: an API key login would bill. No jq here (the repo's scripts do not
# use it and the Bamboo agent is not promised to have it), so the two fields are read with sed.
auth=$("$claude" auth status 2> /dev/null | tr -d '\n') || true
field() { printf '%s' "$auth" | sed -n "s/.*\"$1\" *: *\"\{0,1\}\([^\",}]*\).*/\1/p"; }
[ "$(field loggedIn)" = "true" ] || infra_stop "claude is not logged in"
# `claude.ai` is a browser login. `oauth_token` is CLAUDE_CODE_OAUTH_TOKEN from `claude setup-token`, which is
# also a subscription login and is what a headless agent uses. An API key or a cloud provider is neither.
case "$(field authMethod)" in
  claude.ai | oauth_token) ;;
  *) infra_stop "claude is not on a subscription login (auth method: $(field authMethod))" ;;
esac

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
  if ! ids=$("$wink" webhooks list --jq ".[] | select((.name // \"\") | startswith(\"$webhook_prefix\")) | .id" 2> /dev/null | tr -d '"'); then
    say "WARN  could not list the webhooks to sweep: remove those named $webhook_prefix* by hand"
    return 0
  fi
  while IFS= read -r id; do
    [ -n "$id" ] || continue
    "$wink" webhooks delete "$id" --yes > /dev/null 2>&1 || say "WARN  a $webhook_prefix* webhook was not deleted: remove it by hand"
  done <<< "$ids"
}

# webhook_id <name>: the id of the webhook of that name, or nothing.
webhook_id() {
  "$wink" webhooks list --jq ".[] | select((.name // \"\") == \"$1\") | .id" 2> /dev/null | tr -d '"' | head -1
}

# create_webhook <name>: a disabled webhook on the account; prints its id.
create_webhook() {
  local account_name body
  account_name=$("$wink" account get "$WINK_ACCOUNT" --jq '.name' 2> /dev/null | tr -d '"' || true)
  body=$(printf '{"name":"%s","enabled":false,"eventUrl":"https://example.invalid/wink-agent-e2e","eventList":["booking.create"],"entity":{"identifier":"%s","name":"%s"}}' "$1" "$WINK_ACCOUNT" "${account_name:-e2e}")
  printf '%s' "$body" | "$wink" webhooks create --data - --jq '.webhook.id' 2> /dev/null | tr -d '"' | grep -v '^null$' || true
}

# The transcript is stream-json, one compact JSON event per line (shape recorded from claude 2.1.337):
#   {"type":"system","subtype":"init",...,"mcp_servers":[],"skills":["code-review",...],"apiKeySource":"none",...}
#   {"type":"assistant","message":{...,"content":[{"type":"tool_use","id":"..","name":"Bash","input":{"command":".."}}]}}
#   {"type":"rate_limit_event","rate_limit_info":{"status":"allowed",...}}
#   {...,"type":"result","subtype":"success","is_error":false,"api_error_status":null,"result":"..",...}
# The key order inside an event is not promised, so each field is cut out by its own name with grep and sed
# (the Bamboo agent is not promised to have jq).

init_line() { grep -m1 -E '^\{"type":"system","subtype":"init"' "$1"; }
result_line() { grep -E '"type":"result"' "$1" | tail -1; }
# json_str <key> <line>: the string value of "key":"..." (still escaped); json_raw: a bare value.
json_str() { printf '%s' "$2" | sed -nE "s/.*\"$1\":\"(([^\"\\\\]|\\\\.)*)\".*/\1/p"; }
json_raw() { printf '%s' "$2" | sed -nE "s/.*\"$1\":([^,}]*).*/\1/p"; }

# check_isolated <transcript>: the init event shows the wink-cli skill and no MCP server, and no MCP tool
# was called.
check_isolated() {
  local init
  init=$(init_line "$1")
  [ -n "$init" ] || return 1
  grep -q '"mcp_servers":\[\]' <<< "$init" || return 1
  grep -Eo '"skills":\[[^]]*\]' <<< "$init" | grep -q '"wink-cli"' || return 1
  ! grep -q '"name":"mcp__' "$1"
}

# used_dry_run <transcript>: a Bash tool call carried --dry-run in its command, wherever the command sits in
# the call (the skill's text, echoed back in a tool result, does not count).
# bash_calls <transcript>: the Bash tool calls, one per line, each from its "type":"tool_use" on.
bash_calls() {
  sed 's/"type":"tool_use"/\
&/g' "$1" | grep -E '^"type":"tool_use".*"name":"Bash"'
}

# used_dry_run <transcript>: one Bash command previewed the delete itself: it has both webhooks delete and
# --dry-run, whichever comes first (the skill's text, echoed back in a tool result, does not count).
used_dry_run() {
  bash_calls "$1" | grep -Eq '"command":"([^"\\]|\\.)*(webhooks delete([^"\\]|\\.)*--dry-run|--dry-run([^"\\]|\\.)*webhooks delete)'
}

# used_wink <transcript>: a Bash command that starts with wink.
used_wink() {
  bash_calls "$1" | grep -Eq '"command":"wink[ "]'
}

# subscription_trouble <transcript>: a rate limit that is not allowed, or a result that is an error with an
# API error status or a failed login. Words in the agent's own text do not count.
subscription_trouble() {
  local rl status
  if grep '"type":"rate_limit_event"' "$1" |
    sed -nE 's/.*"rate_limit_info":\{"status":"([^"]*)".*/\1/p' | grep -qvE '^allowed(_warning)?$'; then
    return 0
  fi
  rl=$(result_line "$1")
  grep -q '"is_error":true' <<< "$rl" || return 1
  status=$(json_raw api_error_status "$rl")
  [ -z "$status" ] || [ "$status" = null ] || return 0
  json_str result "$rl" | grep -Eiq '/login|authenticat|not logged in|unauthorized'
}

# run_agent <name> <prompt>: Claude Code does the job in a fresh directory with a throwaway wink home and
# the skill installed at project scope. The transcript goes to $agent_transcript (stderr to a file beside
# it) and the answer to $agent_answer. A watchdog kills the agent's process group after the task timeout,
# with no dependency on timeout(1). Returns 1, after reporting the task as failed, when the task cannot be
# judged by state. It is never run in a subshell: a subscription problem stops the whole run.
run_agent() {
  local name=$1 prompt=$2 workdir rc left pid watchdog winkdir init rl
  agent_transcript="$transcripts/$name.jsonl"
  agent_answer=""
  left=$((deadline - SECONDS))
  [ "$left" -gt 0 ] || infra_stop "the run timeout of ${run_timeout}s passed before $name"
  [ "$left" -lt "$task_timeout" ] || left=$task_timeout
  winkdir=$(dirname "$wink")
  workdir=$(mktemp -d)
  set -m
  (
    cd "$workdir" || exit 98
    export WINK_CONFIG_DIR="$workdir/config" PATH="$winkdir:$PATH"
    "$wink" skills install wink-cli --scope project --client claude > /dev/null 2>&1 || exit 97
    exec "$claude" -p "$prompt" --output-format stream-json --verbose --strict-mcp-config \
      --setting-sources project --allowedTools "Bash(wink:*)" --max-turns 25 --no-session-persistence < /dev/null
  ) > "$agent_transcript" 2> "$transcripts/$name.err" &
  pid=$!
  (
    sleep "$left"
    : > "$workdir/timedout"
    kill -TERM -- "-$pid"
    sleep 5
    kill -KILL -- "-$pid"
  ) > /dev/null 2>&1 &
  watchdog=$!
  wait "$pid" 2> /dev/null
  rc=$?
  kill -- "-$watchdog" 2> /dev/null
  wait "$watchdog" 2> /dev/null
  set +m
  [ ! -e "$workdir/timedout" ] || say "WARN  $name timed out after ${left}s"
  rm -rf "$workdir"

  if [ "$rc" -eq 97 ]; then
    task_fail "$name" "wink skills install wink-cli failed"
    return 1
  fi
  init=$(init_line "$agent_transcript")
  [ -n "$init" ] || infra_stop "claude gave no init event during $name"
  subscription_trouble "$agent_transcript" && infra_stop "claude stopped on its subscription or login during $name"
  [ "$(json_str apiKeySource "$init")" = none ] || infra_stop "claude is not on a subscription key source during $name: that would bill the API"
  if ! check_isolated "$agent_transcript"; then
    task_fail "$name not isolated" "the init event lacks the wink-cli skill or shows an MCP server, or an mcp__ tool was called"
    return 1
  fi
  rl=$(result_line "$agent_transcript")
  agent_answer=$(json_str result "$rl")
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
  count=$("$wink" webhooks delivery search --webhook-id "$id" --skip 0 --take 20 --jq '.content | length' 2> /dev/null | tr -d '"')
  if [ "${count:-0}" -ge 1 ] 2> /dev/null; then
    task_ok write-send
  else
    task_fail write-send "the webhook has no delivery"
  fi
}

# task_discover_read: a read that needs the discovery of the right command. The answer must match the CLI.
task_discover_read() {
  local main geo given
  run_agent discover-read "How many countries does the reference data list? End your answer with ANSWER: followed by the number." || return 0
  # The platform has two lists, with different counts, and the question fits both.
  main=$("$wink" reference country list --jq length 2> /dev/null | tr -d '"')
  geo=$("$wink" reference geo-data list-geo-ip-countries --jq length 2> /dev/null | tr -d '"')
  given=$(printf '%s' "$agent_answer" | grep -Eo 'ANSWER: *[0-9]+' | tail -1 | grep -Eo '[0-9]+$')
  if [ -z "$main" ] || [ -z "$geo" ]; then
    task_fail discover-read "the expected count could not be read from the CLI"
  elif ! used_wink "$agent_transcript"; then
    task_fail discover-read "answered without using the CLI"
  elif [ -n "$given" ] && { [ "$given" = "$main" ] || [ "$given" = "$geo" ]; }; then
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
