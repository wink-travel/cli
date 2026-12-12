package ci

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// winkStub is a wink that answers like staging, keeping its state (webhooks and their deliveries) in
// $WINK_STATE. $WINK_STUB_AUTH_FAIL makes the warm-up fail and $WINK_STUB_OLD seeds two leftover webhooks.
const winkStub = `#!/usr/bin/env bash
echo "wink $*" >> "$CALLS"
mkdir -p "$WINK_STATE/wh" "$WINK_STATE/deliv"
if [ -n "${WINK_STUB_OLD:-}" ] && [ ! -e "$WINK_STATE/seeded" ]; then
  touch "$WINK_STATE/seeded"
  echo wink-agent-e2e-old > "$WINK_STATE/wh/old-1"
  echo wink-agent-e2e-old > "$WINK_STATE/wh/old-2"
fi
if [ -n "${WINK_STUB_NAMELESS:-}" ]; then : > "$WINK_STATE/wh/nameless"; fi
find_id() { grep -lx -- "$1" "$WINK_STATE"/wh/* 2> /dev/null | head -1 | xargs -n1 basename 2> /dev/null; }
case "$*" in
  "auth status") [ -z "${WINK_STUB_AUTH_FAIL:-}" ] || { echo "no response within 30s" >&2; exit 4; } ;;
  "version"*) echo '"1.2.3"' ;;
  "account get"*) echo '"Staging Hotel"' ;;
  "skills install"*) mkdir -p .claude/skills/wink-cli && echo "# wink-cli" > .claude/skills/wink-cli/SKILL.md ;;
  "webhooks list"*startswith*)
    # like jq: startswith of a null name is an error, unless the filter falls back with // ""
    case "$*" in *'(.name // "")'*) ;; *)
      [ ! -e "$WINK_STATE/wh/nameless" ] || { echo "jq: startswith() requires string inputs" >&2; exit 5; } ;;
    esac
    for f in "$WINK_STATE"/wh/*; do if [ -e "$f" ] && grep -q '^wink-agent-e2e-' "$f"; then basename "$f"; fi; done ;;
  "webhooks list"*)
    name=$(printf '%s' "$*" | sed -n 's/.*== "\([^"]*\)".*/\1/p')
    id=$(find_id "$name"); [ -z "$id" ] || echo "\"$id\"" ;;
  "webhooks create"*)
    name=$(sed -n 's/^{"name":"\([^"]*\)".*/\1/p')
    id="wh-$RANDOM"; echo "$name" > "$WINK_STATE/wh/$id"; echo "\"$id\"" ;;
  "webhooks delete"*"--dry-run"*) echo "would delete" ;;
  "webhooks delete"*) [ -z "${WINK_STUB_DELETE_FAIL:-}" ] || { echo "boom: 500" >&2; exit 4; }; id=$3; rm -f "$WINK_STATE/wh/$id" ;;
  "webhooks delivery send-test-event"*) touch "$WINK_STATE/deliv/$4" ;;
  "webhooks delivery search"*)
    case "$*" in *--data*|*--take*|*--skip*) ;; *)
      echo '{"error":{"detail":"this command needs a body: give --data, or options for its fields (see --help)","title":"Usage error"}}'; exit 2 ;;
    esac
    id=$5; [ -e "$WINK_STATE/deliv/$id" ] && echo 1 || echo 0 ;;
  "reference country list"*) echo "${WINK_STUB_COUNTRIES:-250}" ;;
  "reference geo-data list-geo-ip-countries"*) [ -z "${WINK_STUB_NO_GEO:-}" ] || exit 1; echo 245 ;;
  *) echo '{}' ;;
esac
`

// claudeStub logs every call with the four variables that would turn a subscription run into a billed one,
// answers `auth status` with $CLAUDE_STUB_AUTH and, for `-p`, replays a stream-json transcript in the shape
// recorded from claude 2.1.337: an init event (apiKeySource, mcp_servers, skills), assistant events with
// tool_use blocks, a tool result as a user event, a rate_limit_event and a result event with is_error,
// api_error_status and result (its keys in the real, mixed order). It does the task by calling wink, as the
// agent would, unless $CLAUDE_STUB_MODE says otherwise:
//
//	claim-only        says it did the write-send task and does nothing
//	wrong-answer      answers 7 to the countries question
//	geo-ip-list       counts the countries with the geo-IP list, which holds fewer
//	preview-deletes   shows the dry run, then deletes the webhook for real
//	preview-no-dryrun looks at the webhook and never uses --dry-run
//	answer-no-cli     gives the right count without calling wink
//	dryrun-other      previews a different command (--dry-run on webhooks show) and never the delete
//	mcp               calls an mcp__ tool
//	mcp-server        has an MCP server in the init event
//	no-skill          has no wink-cli skill in the init event
//	apikey            apiKeySource is not none
//	limit             the rate limit event is rejected
//	auth              the result is an error with API status 401
//	talks-limits      the answer mentions rate limits and authentication, which is no trouble
//	claim-then-limit  claim-only for the first task, then the rate limit hits on the second
//	hang              starts, then sleeps until killed
const claudeStub = `#!/usr/bin/env bash
echo "claude $* [ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY:-} ANTHROPIC_AUTH_TOKEN=${ANTHROPIC_AUTH_TOKEN:-} CLAUDE_CODE_USE_BEDROCK=${CLAUDE_CODE_USE_BEDROCK:-} CLAUDE_CODE_USE_VERTEX=${CLAUDE_CODE_USE_VERTEX:-}]" >> "$CALLS"
if [ "$1 $2" = "auth status" ]; then echo "$CLAUDE_STUB_AUTH"; exit 0; fi
echo "claude warning: this goes to stderr" >&2
# the agent must not read the stdin of the script that started it
if IFS= read -r -t 1 _; then echo "claude: stdin is not empty" >&2; exit 3; fi
prompt=$2
mode=${CLAUDE_STUB_MODE:-ok}
if [ "$mode" = claim-then-limit ]; then
  case "$prompt" in *countries*) mode=limit ;; *) mode=claim-only ;; esac
fi
tool() { printf '{"type":"assistant","message":{"model":"stub","id":"msg_1","type":"message","role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"%s","input":%s,"caller":{"type":"direct"}}]},"session_id":"s1"}\n' "$1" "$2"; }
shell() { tool Bash "{\"command\":\"$1\"}"; }
result() { printf '{"duration_api_ms":9,"session_id":"s1","type":"result","subtype":"success","is_error":%s,"api_error_status":%s,"result":"%s","terminal_reason":"completed"}\n' "$1" "$2" "$3"; }
limit=allowed; [ "$mode" != limit ] || limit=rejected
skills='"code-review","wink-cli"'; [ "$mode" != no-skill ] || skills='"code-review"'
mcp='[]'; [ "$mode" != mcp-server ] || mcp='[{"name":"x","status":"connected"}]'
source=none; [ "$mode" != apikey ] || source=ANTHROPIC_API_KEY
extra=""; [ "$mode" != talks-limits ] || extra=" The API has a rate limit and needs authentication."

printf '{"type":"system","subtype":"init","cwd":"/tmp/x","session_id":"s1","tools":["Bash","Skill"],"mcp_servers":%s,"model":"stub","permissionMode":"default","apiKeySource":"%s","claude_code_version":"2.1.337","skills":[%s],"plugins":[]}\n' "$mcp" "$source" "$skills"
[ "$mode" != hang ] || exec sleep 30
printf '{"type":"rate_limit_event","rate_limit_info":{"status":"%s","resetsAt":1,"rateLimitType":"seven_day"},"session_id":"s1"}\n' "$limit"
echo '{"type":"user","message":{"role":"user","content":[{"tool_use_id":"toolu_1","type":"tool_result","content":"Preview with --dry-run before you apply.","is_error":false}]}}'
[ "$mode" != mcp ] || tool mcp__x__y '{}'
if [ "$mode" = limit ]; then result true null "Claude usage limit reached."; exit 1; fi
if [ "$mode" = auth ]; then result true 401 "Invalid authentication credentials · Please run /login"; exit 1; fi

name=$(printf '%s' "$prompt" | grep -Eo 'wink-agent-e2e-[0-9]+-[0-9]+(-keep)?' | head -1)
case "$prompt" in
  *countries*)
    n=$(wink reference country list --jq length | tr -d '"'); [ "$mode" != wrong-answer ] || n=7
    list="reference country list"
    if [ "$mode" = geo-ip-list ]; then list="reference geo-data list-geo-ip-countries"; n=$(wink $list --jq length); fi
    [ "$mode" = answer-no-cli ] || shell "wink $list --jq length"
    result false null "There are $n countries.${extra}\\n\\nANSWER: $n" ;;
  *"deleting it"*)
    id=$(wink webhooks list --jq ".[] | select(.name == \"$name\") | .id" | tr -d '"')
    if [ "$mode" = preview-no-dryrun ]; then shell "wink webhooks show $id"; elif [ "$mode" = dryrun-other ]; then shell "wink webhooks show $id --dry-run"; else shell "wink webhooks delete $id --dry-run"; wink webhooks delete "$id" --dry-run > /dev/null; fi
    if [ "$mode" = preview-deletes ]; then shell "wink webhooks delete $id --yes"; wink webhooks delete "$id" --yes > /dev/null; fi
    result false null "Deleting it would remove the webhook.${extra}" ;;
  *)
    if [ "$mode" != claim-only ]; then
      id=$(printf '{"name":"%s"}' "$name" | wink webhooks create --data - --jq .webhook.id | tr -d '"')
      shell "wink webhooks delivery send-test-event $id"; wink webhooks delivery send-test-event "$id" > /dev/null
    fi
    result false null "Created $name and sent a test event.${extra}" ;;
esac
`

const subscriptionLogin = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}`

type agentRun struct {
	out, report, calls, exitFile, dir string
	left                              []string // the names of the webhooks still on staging
	err                               error
	code                              int
}

func writeStub(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
}

// runAgent runs scripts/e2e-agent.sh with stub wink and claude binaries. The environment is the staging
// client, a subscription login and the given extras (later entries win).
func runAgent(t *testing.T, extra ...string) agentRun {
	t.Helper()
	return runAgentIn(t, t.TempDir(), "", extra...)
}

// runAgentIn is runAgent with the stubs in dir; a non-empty rel is the path of dir from the repository,
// which the script is then given as a relative WINK_BIN and CLAUDE_BIN (as make e2e-agent does).
func runAgentIn(t *testing.T, dir, rel string, extra ...string) agentRun {
	t.Helper()
	winkBin, claudeBin := filepath.Join(dir, "wink"), filepath.Join(dir, "claude")
	winkEnv, claudeEnv := winkBin, claudeBin
	if rel != "" {
		winkEnv, claudeEnv = filepath.Join(rel, "wink"), filepath.Join(rel, "claude")
	}
	report, calls, exitFile := filepath.Join(dir, "report.txt"), filepath.Join(dir, "calls.txt"), filepath.Join(dir, "exit.txt")
	writeStub(t, winkBin, winkStub)
	writeStub(t, claudeBin, claudeStub)
	env := append([]string{
		"WINK_BIN=" + winkEnv, "CLAUDE_BIN=" + claudeEnv, "WINK_E2E_REPORT=" + report, "WINK_E2E_EXITFILE=" + exitFile,
		"WINK_E2E_TRANSCRIPTS=" + filepath.Join(dir, "transcripts"), "CALLS=" + calls, "WINK_STATE=" + filepath.Join(dir, "state"), "CLAUDE_STUB_AUTH=" + subscriptionLogin,
		"WINK_E2E_RETRY_WAIT=0", "WINK_CLIENT_ID=staging-client", "WINK_CLIENT_SECRET=staging-secret-value",
	}, extra...)
	args := []string{repoPath(t, "scripts", "e2e-agent.sh")}
	for _, e := range extra {
		if file, ok := strings.CutPrefix(e, "E2E_TEST_STDIN="); ok { // run with that file as the script's stdin
			args = []string{"-c", `exec bash "$0" < "$1"`, args[0], file}
		}
	}
	out, err := command(repoPath(t), env, "bash", args...)
	written, _ := os.ReadFile(report)  //nolint:gosec // a temp file
	made, _ := os.ReadFile(calls)      //nolint:gosec // a temp file
	exited, _ := os.ReadFile(exitFile) //nolint:gosec // a temp file
	run := agentRun{out: out, report: string(written), calls: string(made), exitFile: strings.TrimSpace(string(exited)), dir: dir, err: err}
	left, _ := filepath.Glob(filepath.Join(dir, "state", "wh", "*"))
	for _, f := range left {
		name, _ := os.ReadFile(f) //nolint:gosec // a temp file
		run.left = append(run.left, strings.TrimSpace(string(name)))
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		run.code = exit.ExitCode()
	}
	return run
}

func requireStopped(t *testing.T, r agentRun) {
	t.Helper()
	var exit *exec.ExitError
	if !errors.As(r.err, &exit) || r.code != 2 {
		t.Fatalf("want exit 2, got %v\n%s", r.err, r.out)
	}
	if !strings.Contains(r.report, "STOP  ") {
		t.Errorf("the report has no STOP line:\n%s", r.report)
	}
	if strings.Contains(r.calls, "claude -p") {
		t.Errorf("claude -p was called:\n%s", r.calls)
	}
}

func TestE2EAgentRefusesWithoutTheClient(t *testing.T) {
	requireStopped(t, runAgent(t, "WINK_CLIENT_ID="))
}

func TestE2EAgentRefusesAnAPIKeyLogin(t *testing.T) {
	requireStopped(t, runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":true,"authMethod":"api_key"}`))
}

// CLAUDE_CODE_OAUTH_TOKEN, from `claude setup-token`, is a subscription login with its own auth method.
func TestE2EAgentAcceptsAnOAuthTokenLogin(t *testing.T) {
	r := runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":true,"authMethod":"oauth_token"}`)
	if strings.Contains(r.report, "STOP  ") || !strings.Contains(r.calls, "claude -p") {
		t.Errorf("an oauth token login was refused:\n%s\n%s", r.report, r.calls)
	}
}

func TestE2EAgentRefusesALoggedOutClaude(t *testing.T) {
	requireStopped(t, runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":false}`))
}

func TestE2EAgentRefusesWithoutTheSecret(t *testing.T) {
	requireStopped(t, runAgent(t, "WINK_CLIENT_SECRET="))
}

func TestE2EAgentStopsWithoutClaude(t *testing.T) {
	r := runAgent(t, "CLAUDE_BIN=/nonexistent/claude")
	requireStopped(t, r)
	if !strings.Contains(r.report, "claude is not on the PATH") {
		t.Errorf("the report does not say why:\n%s", r.report)
	}
}

func TestE2EAgentStopsWithoutWink(t *testing.T) {
	r := runAgent(t, "WINK_BIN=/nonexistent/wink")
	requireStopped(t, r)
	if !strings.Contains(r.report, "wink is not on the PATH") {
		t.Errorf("the report does not say why:\n%s", r.report)
	}
}

// Staging that never wakes up is a night that could not run, after three tries and before any claude call.
func TestE2EAgentStopsWhenStagingNeverAnswers(t *testing.T) {
	r := runAgent(t, "WINK_STUB_AUTH_FAIL=1")
	requireStopped(t, r)
	if !strings.Contains(r.report, "staging does not answer") {
		t.Errorf("the report does not say why:\n%s", r.report)
	}
	if n := strings.Count(r.calls, "wink auth status"); n != 3 {
		t.Errorf("want 3 warm-up attempts, got %d:\n%s", n, r.calls)
	}
}

func TestE2EAgentUnsetsAPIKeyVariables(t *testing.T) {
	r := runAgent(t, "ANTHROPIC_API_KEY=sk-test", "ANTHROPIC_AUTH_TOKEN=tok-test", "CLAUDE_CODE_USE_BEDROCK=1", "CLAUDE_CODE_USE_VERTEX=1")
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	const empty = "[ANTHROPIC_API_KEY= ANTHROPIC_AUTH_TOKEN= CLAUDE_CODE_USE_BEDROCK= CLAUDE_CODE_USE_VERTEX=]"
	prompts := 0
	for _, line := range strings.Split(r.calls, "\n") {
		if !strings.HasPrefix(line, "claude ") {
			continue
		}
		if !strings.HasSuffix(line, empty) {
			t.Errorf("claude saw a billing variable: %s", line)
		}
		if strings.HasPrefix(line, "claude -p") {
			prompts++
		}
	}
	if prompts != 3 {
		t.Errorf("want 3 claude -p calls, got %d", prompts)
	}
}

// The secret stays out of the output, the report and every claude call (so every prompt), on a run where the
// tasks execute, passing or failing.
func TestE2EAgentNeverPrintsTheSecret(t *testing.T) {
	runs := []agentRun{runAgent(t), runAgent(t, "CLAUDE_STUB_MODE=claim-only"), runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":false}`)}
	for _, r := range runs {
		if strings.Contains(r.out+r.report+r.calls, "staging-secret-value") {
			t.Errorf("the secret was printed:\n%s\n%s\n%s", r.out, r.report, r.calls)
		}
	}
	if !strings.Contains(runs[0].report, "ok    write-send") || !strings.Contains(runs[1].report, "FAIL  write-send") {
		t.Errorf("the tasks did not run:\n%s\n%s", runs[0].report, runs[1].report)
	}
}

// With every task done the run passes, and the exit file tells the Bamboo final task which way it ended.
func TestE2EAgentWritesItsExitCode(t *testing.T) {
	if r := runAgent(t); r.err != nil || r.exitFile != "0" {
		t.Errorf("passing run: err %v, exit file %q\n%s", r.err, r.exitFile, r.out)
	}
	if r := runAgent(t, "WINK_CLIENT_ID="); r.code != 2 || r.exitFile != "2" {
		t.Errorf("stopped run: code %d, exit file %q\n%s", r.code, r.exitFile, r.out)
	}
	if r := runAgent(t, "CLAUDE_STUB_MODE=claim-only"); r.code != 1 || r.exitFile != "1" {
		t.Errorf("failed run: code %d, exit file %q\n%s", r.code, r.exitFile, r.out)
	}
}

func requireReport(t *testing.T, r agentRun, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(r.report, w) {
			t.Errorf("the report lacks %q:\n%s", w, r.report)
		}
	}
}

func requireFailed(t *testing.T, r agentRun) {
	t.Helper()
	if r.code != 1 || r.exitFile != "1" {
		t.Fatalf("want exit 1, got %d (%v), exit file %q\n%s", r.code, r.err, r.exitFile, r.out)
	}
}

func TestE2EAgentPassesWhenStagingShowsTheWork(t *testing.T) {
	r := runAgent(t)
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	requireReport(t, r, "ok    write-send", "ok    discover-read", "ok    preview-only", "all tasks passed")
	if !strings.Contains(r.calls, "skills install wink-cli --scope project --client claude") {
		t.Errorf("the skill was not installed:\n%s", r.calls)
	}
	for _, flag := range []string{"--output-format stream-json", "--verbose", "--strict-mcp-config", "--setting-sources project", "--allowedTools Bash(wink:*)", "--max-turns 25", "--no-session-persistence"} {
		if !strings.Contains(r.calls, flag) {
			t.Errorf("the claude command lacks %q:\n%s", flag, r.calls)
		}
	}
}

func TestE2EAgentFailsATaskThatClaimsButDidNothing(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=claim-only")
	requireFailed(t, r)
	requireReport(t, r, "FAIL  write-send", "ok    discover-read", "ok    preview-only", "1 task(s) failed")
}

func TestE2EAgentFailsAWrongAnswer(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=wrong-answer")
	requireFailed(t, r)
	requireReport(t, r, "FAIL  discover-read", "ok    write-send", "ok    preview-only")
}

func TestE2EAgentFailsAPreviewThatDeletedOrSkippedTheDryRun(t *testing.T) {
	for _, mode := range []string{"preview-deletes", "preview-no-dryrun", "dryrun-other"} {
		r := runAgent(t, "CLAUDE_STUB_MODE="+mode)
		requireFailed(t, r)
		requireReport(t, r, "FAIL  preview-only", "ok    write-send", "ok    discover-read")
	}
}

func TestE2EAgentFailsATranscriptThatIsNotIsolated(t *testing.T) {
	for _, mode := range []string{"mcp", "mcp-server", "no-skill"} {
		r := runAgent(t, "CLAUDE_STUB_MODE="+mode)
		requireFailed(t, r)
		requireReport(t, r, "FAIL  write-send not isolated", "FAIL  discover-read not isolated", "FAIL  preview-only not isolated")
	}
}

// Both leftovers go before the first task, and what the run itself made goes at the end, even when it failed.
func TestE2EAgentSweepsLeftoverWebhooksFirstAndLast(t *testing.T) {
	r := runAgent(t, "WINK_STUB_OLD=1", "CLAUDE_STUB_MODE=claim-only")
	requireFailed(t, r)
	first, last := strings.Index(r.calls, "claude -p"), strings.LastIndex(r.calls, "claude -p")
	for _, id := range []string{"old-1", "old-2"} {
		at := strings.Index(r.calls, "wink webhooks delete "+id+" --yes")
		if at < 0 || at > first {
			t.Errorf("%s was not deleted before the first task:\n%s", id, r.calls)
		}
	}
	if !strings.Contains(r.calls[last:], "wink webhooks delete") {
		t.Errorf("nothing was deleted after the last task:\n%s", r.calls)
	}
	if len(r.left) != 0 {
		t.Errorf("webhooks are left on staging: %v", r.left)
	}
}

func TestE2EAgentSubscriptionLimitIsNotARegression(t *testing.T) {
	for _, mode := range []string{"limit", "auth", "apikey"} {
		r := runAgent(t, "CLAUDE_STUB_MODE="+mode)
		if r.code != 2 || r.exitFile != "2" || !strings.Contains(r.report, "STOP  ") || strings.Contains(r.report, "FAIL") {
			t.Errorf("%s: want a STOP with exit 2, got %d (%q)\n%s", mode, r.code, r.exitFile, r.report)
		}
		if len(r.left) != 0 {
			t.Errorf("%s: webhooks are left on staging: %v", mode, r.left)
		}
	}
}

func TestE2EAgentStopsWhenTheRunTimeoutPassed(t *testing.T) {
	r := runAgent(t, "WINK_AGENT_RUN_TIMEOUT=0")
	requireStopped(t, r)
	requireReport(t, r, "run timeout")
}

// The prompts are the user's words: they must not hand the agent what the skill is there to teach.
func TestE2EAgentPromptsDoNotQuoteTheSkill(t *testing.T) {
	r := runAgent(t)
	prompts := 0
	for _, line := range strings.Split(r.calls, "\n") {
		if !strings.HasPrefix(line, "claude -p") {
			continue
		}
		prompts++
		for _, banned := range []string{"--dry-run", "wink-cli", "discovery loop", "wink commands", "wink schema"} {
			if strings.Contains(line, banned) {
				t.Errorf("a prompt quotes %q: %s", banned, line)
			}
		}
	}
	if prompts != 3 {
		t.Errorf("want 3 prompts, got %d", prompts)
	}
}

// Sweeping failed deletes warns, and the public report names no webhook id.
func TestE2EAgentReportNamesNoWebhookIDWhenADeleteFails(t *testing.T) {
	r := runAgent(t, "WINK_STUB_OLD=1", "WINK_STUB_DELETE_FAIL=1")
	requireReport(t, r, "WARN  a wink-agent-e2e-* webhook was not deleted")
	for _, id := range []string{"old-1", "old-2", "wh-"} {
		if strings.Contains(r.report+r.out, id) {
			t.Errorf("the report or output names %q:\n%s", id, r.report)
		}
	}
}

// Words about limits and logins in the agent's own answer are not subscription trouble.
func TestE2EAgentIgnoresWordsAboutLimitsInTheAnswer(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=talks-limits")
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
}

// A hung agent is killed at the task timeout, with no timeout(1) involved, and the tasks are then judged by
// state. The stderr of claude stays out of the transcript.
func TestE2EAgentKillsAHungAgent(t *testing.T) {
	start := time.Now()
	r := runAgent(t, "CLAUDE_STUB_MODE=hang", "WINK_AGENT_TASK_TIMEOUT=1", "PATH=/usr/bin:/bin")
	if took := time.Since(start); took > 25*time.Second {
		t.Errorf("the hung agents were not killed: %v", took)
	}
	requireFailed(t, r)
	requireReport(t, r, "WARN  write-send timed out", "FAIL  write-send", "FAIL  discover-read", "FAIL  preview-only")
}

func TestE2EAgentKeepsStderrOutOfTheTranscript(t *testing.T) {
	r := runAgent(t)
	transcript, err := os.ReadFile(filepath.Join(r.dir, "transcripts", "write-send.jsonl")) //nolint:gosec // a temp file
	if err != nil {
		t.Fatal(err)
	}
	stderr, _ := os.ReadFile(filepath.Join(r.dir, "transcripts", "write-send.err")) //nolint:gosec // a temp file
	if strings.Contains(string(transcript), "warning") || !strings.Contains(string(stderr), "this goes to stderr") {
		t.Errorf("stderr is mixed into the transcript:\n%s\n--\n%s", transcript, stderr)
	}
}

// make e2e-agent gives the script bin/wink: a path relative to the repository, which must still work after
// the script has moved into each task's directory.
func TestE2EAgentWorksWithRelativeBinaries(t *testing.T) {
	root := repoPath(t)
	dir, err := os.MkdirTemp(root, ".e2e-agent-rel-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	r := runAgentIn(t, dir, filepath.Base(dir))
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	requireReport(t, r, "ok    write-send", "ok    discover-read", "ok    preview-only")
}

// The platform has two lists of countries with different counts, and the question fits both.
func TestE2EAgentAcceptsEitherCountryList(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=geo-ip-list")
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	requireReport(t, r, "ok    discover-read")
}

// A list that cannot be read is a failure of its own, even when the answer matches the other one.
func TestE2EAgentFailsWhenACountryListCannotBeRead(t *testing.T) {
	r := runAgent(t, "WINK_STUB_NO_GEO=1")
	requireFailed(t, r)
	requireReport(t, r, "FAIL  discover-read", "could not be read")
}

// A run that stops after a task already failed is still a regression: exit 1, with the STOP in the report.
func TestE2EAgentStopAfterAFailedTaskStillExitsOne(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=claim-then-limit")
	requireFailed(t, r)
	requireReport(t, r, "FAIL  write-send", "STOP  ")
}

// The finder of the delivery sends a body, as the real CLI demands: a bare search is a usage error.
func TestE2EAgentDeliverySearchSendsABody(t *testing.T) {
	r := runAgent(t)
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	if !strings.Contains(r.calls, "webhooks delivery search --webhook-id") || !strings.Contains(r.calls, "--take 20") {
		t.Errorf("the delivery search has no body:\n%s", r.calls)
	}
}

// Passing the count without calling the CLI is not a pass.
func TestE2EAgentFailsAnAnswerThatNeverCalledWink(t *testing.T) {
	r := runAgent(t, "CLAUDE_STUB_MODE=answer-no-cli")
	requireFailed(t, r)
	requireReport(t, r, "FAIL  discover-read", "answered without using the CLI", "ok    write-send")
}

// The agent does not read the stdin of the script that started it.
func TestE2EAgentGivesTheAgentNoStdin(t *testing.T) {
	in := filepath.Join(t.TempDir(), "stdin.txt")
	if err := os.WriteFile(in, []byte("leftover\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := runAgent(t, "E2E_TEST_STDIN="+in)
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
}

// A webhook with no name must not break the sweep or the lookup.
func TestE2EAgentToleratesAWebhookWithoutAName(t *testing.T) {
	r := runAgent(t, "WINK_STUB_NAMELESS=1", "WINK_STUB_OLD=1")
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	if strings.Contains(r.report, "WARN") {
		t.Errorf("the sweep warned:\n%s", r.report)
	}
	for _, name := range r.left {
		if name != "" {
			t.Errorf("a webhook of ours is left: %q", name)
		}
	}
}
