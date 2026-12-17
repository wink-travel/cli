package ci

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stub is a wink that answers like staging, and fails any command whose words contain $BREAK. It logs
// every call to $CALLS.
const stub = `#!/usr/bin/env bash
echo "[$WINK_ACCOUNT] $*" >> "$CALLS"
if [ -n "${BREAK:-}" ] && [[ "$*" == *"$BREAK"* ]]; then echo "boom: 400 Bad Request" >&2; exit 4; fi
if [ -n "${FLAKY:-}" ] && [ "$*" = "auth status" ] && [ ! -e "$CALLS.flaky" ]; then touch "$CALLS.flaky"; echo "no response within 30s" >&2; exit 4; fi
case "$*" in
  "account get"*) echo '"Staging Hotel"' ;;
  "webhooks create"*) cat > /dev/null; echo '"wh-1"' ;;
  *) echo '{}' ;;
esac
`

type smoke struct {
	out, report, calls string
	err                error
}

func runSmoke(t *testing.T, env ...string) smoke {
	t.Helper()
	dir := t.TempDir()
	bin, report, calls := filepath.Join(dir, "wink"), filepath.Join(dir, "report.txt"), filepath.Join(dir, "calls.txt")
	if err := os.WriteFile(bin, []byte(stub), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	env = append(env, "WINK_BIN="+bin, "WINK_E2E_REPORT="+report, "CALLS="+calls,
		"WINK_E2E_RETRY_WAIT=0", "WINK_CLIENT_ID=staging-client", "WINK_CLIENT_SECRET=staging-secret-value")
	out, err := command(repoPath(t), env, "bash", repoPath(t, "scripts", "e2e-smoke.sh"))
	written, _ := os.ReadFile(report) //nolint:gosec // a temp file
	made, _ := os.ReadFile(calls)     //nolint:gosec // a temp file
	return smoke{out, string(written), string(made), err}
}

func TestE2ESmokePassesWhenStagingAnswers(t *testing.T) {
	s := runSmoke(t)
	if s.err != nil {
		t.Fatalf("%v\n%s", s.err, s.out)
	}
	for _, step := range []string{"auth status", "account list", "api passthrough", "webhooks create", "webhooks delete", "all steps passed"} {
		if !strings.Contains(s.report, step) {
			t.Errorf("the report lacks %q:\n%s", step, s.report)
		}
	}
	if strings.Contains(s.out+s.report, "staging-secret-value") {
		t.Error("the secret was printed")
	}
}

// A request that is broken, even a read among many, fails the night and is named.
func TestE2ESmokeFailsOnABrokenRequest(t *testing.T) {
	s := runSmoke(t, "BREAK=payment ledger")
	if s.err == nil {
		t.Fatalf("a broken request passed:\n%s", s.out)
	}
	if !strings.Contains(s.report, "FAIL  payment ledger list-available-balances") || !strings.Contains(s.report, "1 step(s) failed") {
		t.Errorf("the report does not name the broken request:\n%s", s.report)
	}
	if !strings.Contains(s.report, "ok    webhooks list") {
		t.Errorf("the steps after the failure did not run:\n%s", s.report)
	}
}

// The write undoes itself even when the step in between fails.
func TestE2ESmokeDeletesTheWebhookWhenALaterStepFails(t *testing.T) {
	s := runSmoke(t, "BREAK=webhooks show wh-1")
	if s.err == nil {
		t.Fatal("a broken step passed")
	}
	if !strings.Contains(s.calls, "webhooks delete wh-1") {
		t.Errorf("the webhook was left behind:\n%s", s.calls)
	}
}

func TestE2ESmokeNeedsTheClientFromTheEnvironment(t *testing.T) {
	out, err := command(repoPath(t), []string{"WINK_CLIENT_ID=", "WINK_CLIENT_SECRET="}, "bash", repoPath(t, "scripts", "e2e-smoke.sh"))
	if err == nil || !strings.Contains(out, "WINK_CLIENT_ID is not set") {
		t.Errorf("ran without a client: %v\n%s", err, out)
	}
}

func TestE2EIssueReportIsADryRunOnRequest(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(report, []byte("FAIL  webhooks list\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := command(repoPath(t), []string{"E2E_ISSUE_DRY_RUN=1"}, "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), report, "https://bamboo.invalid/build/1")
	if err != nil || !strings.Contains(out, "FAIL  webhooks list") || !strings.Contains(out, "https://bamboo.invalid/build/1") {
		t.Errorf("%v\n%s", err, out)
	}
}

// The nightly list of reads is the list of fixtures, so that a renamed command is caught by both.
func TestE2ESmokeReadsAreTheFixtures(t *testing.T) {
	script, err := os.ReadFile(repoPath(t, "scripts", "e2e-smoke.sh"))
	if err != nil {
		t.Fatal(err)
	}
	block := strings.SplitN(strings.SplitN(string(script), "<< 'GETS'\n", 2)[1], "\nGETS", 2)[0]
	paths, _ := filepath.Glob(repoPath(t, "internal", "cmd", "testdata", "fixtures", "*.json"))
	var fromFixtures []string
	for _, path := range paths {
		content, _ := os.ReadFile(path) //nolint:gosec // a fixed glob
		var f struct{ Command []string }
		if err := json.Unmarshal(content, &f); err != nil {
			t.Fatal(err)
		}
		fromFixtures = append(fromFixtures, strings.Join(f.Command, " "))
	}
	fromScript := strings.Split(block, "\n")
	slices.Sort(fromFixtures)
	slices.Sort(fromScript)
	if !slices.Equal(fromFixtures, fromScript) {
		t.Errorf("the reads of e2e-smoke.sh differ from the fixtures:\nscript:   %v\nfixtures: %v", fromScript, fromFixtures)
	}
}

// The issue is public: it names the failed steps and never what staging answered.
func TestE2EIssueNamesStepsOnly(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.txt")
	content := "ok    auth status\nFAIL  webhooks list\n        boom: account Secret Hotel 123 not found\n\n1 step(s) failed: webhooks list\n"
	if err := os.WriteFile(report, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := command(repoPath(t), []string{"E2E_ISSUE_DRY_RUN=1"}, "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), report, "https://bamboo.invalid/b/1")
	if err != nil || !strings.Contains(out, "FAIL  webhooks list") || strings.Contains(out, "Secret Hotel") {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestE2EIssueWithoutAReportSaysTheRunNeverStarted(t *testing.T) {
	out, err := command(repoPath(t), []string{"E2E_ISSUE_DRY_RUN=1"}, "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), filepath.Join(t.TempDir(), "none.txt"), "https://bamboo.invalid/b/1")
	if err != nil || !strings.Contains(out, "stopped before the suite started") {
		t.Errorf("%v\n%s", err, out)
	}
}

// The suite acts on the web e2e suite's "B TEST" property unless told otherwise, never on the first
// account the client sees.
func TestE2ESmokeActsOnTheE2EProperty(t *testing.T) {
	s := runSmoke(t)
	if !strings.Contains(s.calls, "[019f690e-b268-75e9-8a3c-f6bc37ccbb41] webhooks create") {
		t.Errorf("the write did not go to B TEST:\n%s", s.calls)
	}
	s = runSmoke(t, "WINK_E2E_ACCOUNT=aaaaaaaa-0000-4000-8000-000000000001")
	if !strings.Contains(s.calls, "[aaaaaaaa-0000-4000-8000-000000000001] webhooks create") {
		t.Errorf("WINK_E2E_ACCOUNT was ignored:\n%s", s.calls)
	}
}

// The channel-manager endpoints only take a rate provider (channel-manager, PMS or CRS account), so the
// suite asks them with its own account and leaves the property for everything else.
func TestE2ESmokePingsWithTheRateProvider(t *testing.T) {
	s := runSmoke(t)
	if !strings.Contains(s.calls, "channel-manager ping --account 01a282e3-f7b2-746e-8f63-36af6512e44b") {
		t.Errorf("the ping did not go to the rate provider:\n%s", s.calls)
	}
	if s.err != nil || !strings.Contains(s.report, "ok    channel-manager ping") {
		t.Errorf("the ping step did not pass:\n%s", s.report)
	}
	for _, call := range strings.Split(s.calls, "\n") {
		if strings.Contains(call, "--account") && !strings.Contains(call, "] channel-manager ") {
			t.Errorf("the rate provider leaked to another step: %s", call)
		}
	}
	s = runSmoke(t, "WINK_E2E_RATE_PROVIDER=bbbbbbbb-0000-4000-8000-000000000002")
	if !strings.Contains(s.calls, "channel-manager ping --account bbbbbbbb-0000-4000-8000-000000000002") {
		t.Errorf("WINK_E2E_RATE_PROVIDER was ignored:\n%s", s.calls)
	}
}

// The first token request can time out on a cold sign-in server: that night is not a failed one.
func TestE2ESmokeSurvivesAColdSignInServer(t *testing.T) {
	s := runSmoke(t, "FLAKY=1")
	if s.err != nil {
		t.Fatalf("%v\n%s", s.err, s.out)
	}
	if strings.Count(s.calls, "auth status") < 2 {
		t.Errorf("the warm-up did not ask again:\n%s", s.calls)
	}
}
