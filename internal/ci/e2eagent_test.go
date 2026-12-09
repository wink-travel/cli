package ci

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// winkStub is a wink that answers like staging.
const winkStub = `#!/usr/bin/env bash
echo '{}'
`

// claudeStub logs every call with the API key it saw, and answers \`auth status\` with $CLAUDE_STUB_AUTH.
const claudeStub = `#!/usr/bin/env bash
echo "claude $* [ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY:-}]" >> "$CLAUDE_CALLS"
if [ "$1 $2" = "auth status" ]; then echo "$CLAUDE_STUB_AUTH"; exit 0; fi
exit 0
`

const subscriptionLogin = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}`

type agentRun struct {
	out, report, calls, exitFile string
	err                          error
	code                         int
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
	dir := t.TempDir()
	winkBin, claudeBin := filepath.Join(dir, "wink"), filepath.Join(dir, "claude")
	report, calls, exitFile := filepath.Join(dir, "report.txt"), filepath.Join(dir, "calls.txt"), filepath.Join(dir, "exit.txt")
	writeStub(t, winkBin, winkStub)
	writeStub(t, claudeBin, claudeStub)
	env := append([]string{
		"WINK_BIN=" + winkBin, "CLAUDE_BIN=" + claudeBin, "WINK_E2E_REPORT=" + report, "WINK_E2E_EXITFILE=" + exitFile,
		"WINK_E2E_TRANSCRIPTS=" + filepath.Join(dir, "transcripts"), "CLAUDE_CALLS=" + calls, "CLAUDE_STUB_AUTH=" + subscriptionLogin,
		"WINK_E2E_RETRY_WAIT=0", "WINK_CLIENT_ID=staging-client", "WINK_CLIENT_SECRET=staging-secret-value",
	}, extra...)
	out, err := command(repoPath(t), env, "bash", repoPath(t, "scripts", "e2e-agent.sh"))
	written, _ := os.ReadFile(report)  //nolint:gosec // a temp file
	made, _ := os.ReadFile(calls)      //nolint:gosec // a temp file
	exited, _ := os.ReadFile(exitFile) //nolint:gosec // a temp file
	run := agentRun{out: out, report: string(written), calls: string(made), exitFile: strings.TrimSpace(string(exited)), err: err}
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

func TestE2EAgentRefusesALoggedOutClaude(t *testing.T) {
	requireStopped(t, runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":false}`))
}

func TestE2EAgentUnsetsAPIKeyVariables(t *testing.T) {
	r := runAgent(t, "ANTHROPIC_API_KEY=sk-test", "ANTHROPIC_AUTH_TOKEN=tok-test")
	if r.err != nil {
		t.Fatalf("%v\n%s", r.err, r.out)
	}
	if !strings.Contains(r.calls, "[ANTHROPIC_API_KEY=]") || strings.Contains(r.calls, "sk-test") {
		t.Errorf("claude saw the API key:\n%s", r.calls)
	}
}

func TestE2EAgentNeverPrintsTheSecret(t *testing.T) {
	for _, r := range []agentRun{runAgent(t), runAgent(t, `CLAUDE_STUB_AUTH={"loggedIn":false}`)} {
		if strings.Contains(r.out+r.report, "staging-secret-value") {
			t.Errorf("the secret was printed:\n%s\n%s", r.out, r.report)
		}
	}
}

// With no task to fail the run passes, and the exit file tells the Bamboo final task which way it ended.
func TestE2EAgentWritesItsExitCode(t *testing.T) {
	if r := runAgent(t); r.err != nil || r.exitFile != "0" {
		t.Errorf("passing run: err %v, exit file %q\n%s", r.err, r.exitFile, r.out)
	}
	if r := runAgent(t, "WINK_CLIENT_ID="); r.code != 2 || r.exitFile != "2" {
		t.Errorf("stopped run: code %d, exit file %q\n%s", r.code, r.exitFile, r.out)
	}
}
