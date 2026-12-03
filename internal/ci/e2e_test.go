package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stub is a wink that answers like staging, and fails any command whose words contain $BREAK. It logs
// every call to $CALLS.
const stub = `#!/usr/bin/env bash
echo "$*" >> "$CALLS"
if [ -n "${BREAK:-}" ] && [[ "$*" == *"$BREAK"* ]]; then echo "boom: 400 Bad Request"; exit 4; fi
case "$*" in
  "account list --jq"*) echo '"11111111-1111-4111-8111-111111111111"' ;;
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
		"WINK_CLIENT_ID=staging-client", "WINK_CLIENT_SECRET=staging-secret-value")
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
	if !strings.Contains(s.report, "FAIL  payment ledger get-available-balance") || !strings.Contains(s.report, "1 step(s) failed") {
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
