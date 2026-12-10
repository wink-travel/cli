package ci

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func specs(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(repoPath(t, "bamboo-specs", "bamboo.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// This repository is public and Bamboo prints inline-substituted variables in build logs.
func TestSpecsNeverInlineSecrets(t *testing.T) {
	inline := regexp.MustCompile(`(?i)\$\{bamboo\.[^}]*(secret|token|password|key)[^}]*\}`)
	if found := inline.FindAllString(specs(t), -1); found != nil {
		t.Errorf("read secrets from the environment ($bamboo_NAME), not inline: %v", found)
	}
}

func TestSpecsGrantNothingToAnonymousUsers(t *testing.T) {
	if strings.Contains(specs(t), "anonymous") {
		t.Error("the anonymous role must not appear in the specs")
	}
}

// Branch builds run on a shared agent, so nothing may start them automatically.
func TestSpecsCreateBranchPlansOnlyByHand(t *testing.T) {
	content := specs(t)
	if got := strings.Count(content, "create: manually"); got != 4 {
		t.Errorf("every build plan needs \"create: manually\", found %d", got)
	}
	if strings.Contains(content, "for-pull-request") || strings.Contains(content, "for-new-branch") {
		t.Error("automatic branch plans are not allowed")
	}
}

// The nightly run holds a staging client and an issue token. They come from plan variables set in the
// UI, are read from the environment, and the plan has a cron trigger only.
func TestNightlyE2EPlanReadsItsSecretsFromTheEnvironment(t *testing.T) {
	content := specs(t)
	for _, name := range []string{"bamboo_E2E_STAGING_CLIENT_ID", "bamboo_E2E_STAGING_CLIENT_SECRET", "bamboo_GITHUB_PRIVATE_ACCESS_KEY"} {
		if !strings.Contains(content, "${"+name+":?") {
			t.Errorf("%s must be read from the environment and required", name)
		}
	}
	if !strings.Contains(content, "key: CLIE\n") || !strings.Contains(content, "cron:") {
		t.Error("the nightly plan needs a cron trigger")
	}
}

// planSection is the document of one plan, from its definition to the next plan's.
func planSection(t *testing.T, key string) string {
	t.Helper()
	content := specs(t)
	start := strings.Index(content, "\n  key: "+key+"\n")
	if start < 0 {
		t.Fatalf("no plan %s in the specs", key)
	}
	rest := content[start+1:]
	if end := strings.Index(rest, "\n# ========"); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// The agent e2e holds the same staging client and issue token, and drives claude on the agent's own
// subscription login: it must never be given an API key.
func TestNightlyAgentPlanReadsItsSecretsFromTheEnvironment(t *testing.T) {
	plan := planSection(t, "CLIA")
	for _, name := range []string{"bamboo_E2E_STAGING_CLIENT_ID", "bamboo_E2E_STAGING_CLIENT_SECRET", "bamboo_GITHUB_PRIVATE_ACCESS_KEY"} {
		if !strings.Contains(plan, "${"+name+":?") {
			t.Errorf("%s must be read from the environment and required by WS-CLIA", name)
		}
	}
	if !strings.Contains(plan, "expression: 0 0 3 ? * *") {
		t.Error("WS-CLIA runs at 03:00, after the smoke suite")
	}
	if !strings.Contains(plan, "make e2e-agent") {
		t.Error("WS-CLIA must run make e2e-agent")
	}
	if strings.Contains(plan, "ANTHROPIC") || strings.Contains(plan, "API_KEY") {
		t.Error("WS-CLIA runs on a subscription login: no API variable")
	}
	if !strings.Contains(plan, "key: WS-CLIA\n") {
		t.Error("WS-CLIA needs its permissions block")
	}
}

// Exit 2 is "could not run" (no login, staging down), which fails the build and its notification, but is
// not a regression of the skills: only exit 1 opens the issue.
func TestNightlyAgentPlanOpensItsOwnIssue(t *testing.T) {
	plan := planSection(t, "CLIA")
	_, afterFinal, _ := strings.Cut(plan, "final-tasks:")
	final, _, _ := strings.Cut(afterFinal, "artifacts:")
	for _, want := range []string{
		"E2E_ISSUE_TITLE='Nightly agent e2e is failing'",
		"E2E_ISSUE_LABEL='agent-e2e-failure'",
		"E2E_ISSUE_LABEL_DESCRIPTION=",
		"E2E_ISSUE_INTRO='The nightly agent e2e against staging failed.'",
		"scripts/e2e-report-issue.sh e2e-agent-report.txt",
	} {
		if !strings.Contains(final, want) {
			t.Errorf("the final task lacks %q", want)
		}
	}
	if !strings.Contains(final, `= "1" ]`) || !strings.Contains(final, "e2e-agent-exit.txt") {
		t.Error("the issue must be opened only when the exit file says 1")
	}
	if strings.Contains(final, "bamboo_buildFailed") {
		t.Error("buildFailed cannot tell a failed task (1) from a run that could not happen (2)")
	}
	if !strings.Contains(plan, "pattern: e2e-agent-transcripts/*") || !strings.Contains(plan, "pattern: e2e-agent-report.txt") {
		t.Error("the report and the transcripts must be artifacts")
	}
	if strings.Contains(plan, "shared: true") {
		t.Error("the agent artifacts may hold what staging answered: not shared")
	}
}

// Plan keys are shared by every repository on the server, and a scan takes over a plan of the same key.
// WS-E2E is the web e2e plan of monorepo-typescript: this repository declares CLI plans only.
func TestSpecsDeclareOnlyPlansOfTheCLI(t *testing.T) {
	for _, match := range regexp.MustCompile(`(?m)^  (?:source-plan|key): (\S+)$`).FindAllStringSubmatch(specs(t), -1) {
		key := strings.TrimPrefix(strings.TrimPrefix(match[1], "WS-"), "WP-")
		if !strings.HasPrefix(key, "CLI") && key != "JOB1" {
			t.Errorf("plan key %q does not belong to the CLI", match[1])
		}
	}
}

// The release signs with a key and pushes an image: both secrets come from the environment of the plan and
// of the deployment, and are required there.
func TestReleaseSecretsComeFromTheEnvironment(t *testing.T) {
	content := specs(t)
	for name, wantAtLeast := range map[string]int{"bamboo_COSIGN_PRIVATE_SECRET": 2, "bamboo_COSIGN_PASSWORD": 2, "bamboo_GHCR_SECRET": 1} {
		if got := strings.Count(content, "${"+name+":?"); got < wantAtLeast {
			t.Errorf("%s must be required from the environment in %d places, found %d", name, wantAtLeast, got)
		}
	}
	if !strings.Contains(content, "cosign verify-blob --key cosign.pub") {
		t.Error("the production build must verify the signature before anything is published")
	}
}

// goreleaser reads the origin remote even when it publishes nothing.
func TestProductionBuildSetsTheOriginRemote(t *testing.T) {
	if !strings.Contains(specs(t), `git remote set-url origin "$url"`) {
		t.Error("the production build must point origin at the repository before goreleaser runs")
	}
}

func TestProductionTagFilterMatchesReleaseTagsOnly(t *testing.T) {
	match := regexp.MustCompile(`filter: '([^']+)'`).FindStringSubmatch(specs(t))
	if match == nil {
		t.Fatal("no tag filter found")
	}
	filter := regexp.MustCompile(match[1])
	if !filter.MatchString("v1.2.3") {
		t.Errorf("%s must match v1.2.3", match[1])
	}
	for _, tag := range []string{"1.2.3", "v1.2.3-rc.1", "v1.2", "xv1.2.3"} {
		if filter.MatchString(tag) {
			t.Errorf("%s must not match %s", match[1], tag)
		}
	}
}

// The formula is made before anything is published, and reaches the tap only after the release has its files.
func TestReleasePublishesTheFormula(t *testing.T) {
	_, production, found := strings.Cut(specs(t), "project-key: WP")
	if !found {
		t.Fatal("no production plan")
	}
	order := []string{
		`echo "$tag" > out/TAG`,
		"scripts/render-formula.sh out > out/wink-cli.rb",
		"ruby -c out/wink-cli.rb",
		"bash ./upload-release.sh .",
		"bash ./push-image.sh .",
		`GH_TOKEN="${bamboo_HOMEBREW_TAP_SECRET:?`,
		"bash ./publish-formula.sh .",
		// Unsetting a variable does not hide it from "ps": the script starts with an empty environment.
		`exec env -i HOME="$HOME" USER="${USER:-}" PATH="$PATH" /bin/bash ./check-formula.sh .`,
	}
	rest := production
	for _, step := range order {
		var ok bool
		if _, rest, ok = strings.Cut(rest, step); !ok {
			t.Fatalf("the production specs lack %q, or have it out of order", step)
		}
	}
	for _, script := range []string{"scripts/publish-formula.sh", "scripts/check-formula.sh"} {
		if !regexp.MustCompile(`(?m)^ *cp .*` + regexp.QuoteMeta(script) + `.* out/$`).MatchString(production) {
			t.Errorf("%s must be copied to out/: the deployment has no checkout", script)
		}
	}
}

// Nothing is handed to the deployment before the built binary has answered staging.
func TestProductionBuildSmokeTestsTheReleaseBinary(t *testing.T) {
	_, production, found := strings.Cut(specs(t), "project-key: WP")
	if !found {
		t.Fatal("no production plan")
	}
	order := []string{
		"goreleaser release --clean",
		`WINK_CLIENT_ID="${bamboo_E2E_STAGING_CLIENT_ID:?`,
		`WINK_CLIENT_SECRET="${bamboo_E2E_STAGING_CLIENT_SECRET:?`,
		"scripts/smoke-release.sh dist",
		"mkdir -p out",
	}
	rest := production
	for _, step := range order {
		var ok bool
		if _, rest, ok = strings.Cut(rest, step); !ok {
			t.Fatalf("the production build lacks %q, or has it out of order", step)
		}
	}
}

// Bamboo hides a variable only when its name says it is a secret. Any other variable is shown in plain text
// with the build results, so a secret must never be read under such a name.
func TestSpecsReadSecretsUnderNamesBambooHides(t *testing.T) {
	notSecret := map[string]bool{
		"E2E_STAGING_CLIENT_ID": true,
		// Shared with the other repositories on the server, so not this repository's to rename.
		"GITHUB_PRIVATE_ACCESS_KEY": true,
		"NAME":                      true, // the placeholder in a comment
		"buildFailed":               true, "buildNumber": true, "resultsUrl": true,
	}
	for _, match := range regexp.MustCompile(`\$\{?bamboo[_.]([A-Za-z0-9_]+)`).FindAllStringSubmatch(specs(t), -1) {
		name := match[1]
		lower := strings.ToLower(name)
		if !notSecret[name] && !strings.Contains(lower, "secret") && !strings.Contains(lower, "password") {
			t.Errorf("%s is read from Bamboo, which would show it in plain text", name)
		}
	}
}
