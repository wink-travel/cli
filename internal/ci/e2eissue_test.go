package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ghStub is a gh that logs every call. $BY_LABEL and $BY_TITLE are the numbers its two searches find.
const ghStub = `#!/usr/bin/env bash
echo "$*" >> "$CALLS"
case "$*" in
  "issue list"*"--label"*) echo "${BY_LABEL:-}" ;;
  "issue list"*"--author @me"*) echo "${BY_TITLE:-}" ;;
  "issue create"*) echo "https://github.com/wink-travel/cli/issues/7" ;;
  "issue edit"*) [ -z "${NO_EDIT:-}" ] || exit 1 ;;
esac
`

func reportIssue(t *testing.T, env ...string) (out, calls string, err error) {
	t.Helper()
	dir := t.TempDir()
	log, report := filepath.Join(dir, "calls.txt"), filepath.Join(dir, "report.txt")
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(ghStub), 0o700); err != nil { //nolint:gosec // a script to run
		t.Fatal(err)
	}
	if err := os.WriteFile(report, []byte("FAIL  webhooks list\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env = append(env, "CALLS="+log, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "E2E_ISSUE_DRY_RUN=")
	out, err = command(repoPath(t), env, "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), report, "https://bamboo.invalid/b/1")
	made, _ := os.ReadFile(log) //nolint:gosec // a temp file
	return out, string(made), err
}

func TestE2EIssueIsCreatedAndThenLabelled(t *testing.T) {
	out, calls, err := reportIssue(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(calls, "issue create") || !strings.Contains(calls, "issue edit https://github.com/wink-travel/cli/issues/7") {
		t.Errorf("not created and labelled:\n%s", calls)
	}
}

// A run of bad nights is one issue, also when the label did not stick to it.
func TestE2EIssueIsFoundByTitleWhenItHasNoLabel(t *testing.T) {
	out, calls, err := reportIssue(t, "BY_TITLE=66")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(calls, "issue comment 66") || strings.Contains(calls, "issue create") {
		t.Errorf("a second issue was opened:\n%s", calls)
	}
}

func TestE2EIssueIsFoundByLabel(t *testing.T) {
	_, calls, err := reportIssue(t, "BY_LABEL=12")
	if err != nil || !strings.Contains(calls, "issue comment 12") {
		t.Errorf("%v\n%s", err, calls)
	}
}

func TestE2EIssueSaysSoWhenItCannotBeLabelled(t *testing.T) {
	out, _, err := reportIssue(t, "NO_EDIT=1")
	if err != nil || !strings.Contains(out, "WARN") {
		t.Errorf("%v\n%s", err, out)
	}
}

// The label is created with a description that fits the suite, not always the smoke suite's.
func TestE2EIssueLabelDescriptionCanBeOverridden(t *testing.T) {
	_, calls, err := reportIssue(t, "E2E_ISSUE_LABEL=agent-e2e-failure", "E2E_ISSUE_LABEL_DESCRIPTION=The nightly agent e2e failed")
	if err != nil || !strings.Contains(calls, "label create agent-e2e-failure") || !strings.Contains(calls, "--description The nightly agent e2e failed") {
		t.Errorf("%v\n%s", err, calls)
	}
	_, calls, err = reportIssue(t)
	if err != nil || !strings.Contains(calls, "--description The nightly staging e2e failed") {
		t.Errorf("the default description changed: %v\n%s", err, calls)
	}
}

// The agent e2e reports through the same script, under its own title and label.
func TestE2EIssueTitleAndLabelCanBeOverridden(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(report, []byte("FAIL  webhooks list\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dry := func(env ...string) string {
		t.Helper()
		out, err := command(repoPath(t), append([]string{"E2E_ISSUE_DRY_RUN=1"}, env...), "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), report, "https://bamboo.invalid/b/1")
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	out := dry("E2E_ISSUE_TITLE=Nightly agent e2e is failing", "E2E_ISSUE_LABEL=agent-e2e-failure", "E2E_ISSUE_INTRO=The nightly agent e2e failed.")
	for _, want := range []string{"Nightly agent e2e is failing", "agent-e2e-failure", "The nightly agent e2e failed."} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	out = dry()
	for _, want := range []string{"Nightly staging e2e is failing", "e2e-failure", "The nightly smoke suite against staging failed."} {
		if !strings.Contains(out, want) {
			t.Errorf("the default output lacks %q:\n%s", want, out)
		}
	}
}

// The agent script ends with "N task(s) failed": the issue shows that line, as it shows the smoke suite's.
func TestE2EIssueShowsTheAgentSummaryLine(t *testing.T) {
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(report, []byte("ok    discover-read\nFAIL  write-send\n\n1 task(s) failed: write-send\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := command(repoPath(t), []string{"E2E_ISSUE_DRY_RUN=1"}, "bash", repoPath(t, "scripts", "e2e-report-issue.sh"), report, "https://bamboo.invalid/b/1")
	if err != nil || !strings.Contains(out, "1 task(s) failed: write-send") || strings.Contains(out, "ok    discover-read") {
		t.Errorf("%v\n%s", err, out)
	}
}
