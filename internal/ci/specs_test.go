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
	if got := strings.Count(content, "create: manually"); got != 2 {
		t.Errorf("every build plan needs \"create: manually\", found %d", got)
	}
	if strings.Contains(content, "for-pull-request") || strings.Contains(content, "for-new-branch") {
		t.Error("automatic branch plans are not allowed")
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

// jobSection is one job of the nightly plan, from its top-level name to the next top-level line.
func jobSection(t *testing.T, name string) string {
	t.Helper()
	_, after, found := strings.Cut(planSection(t, "CLI"), "\n"+name+":\n")
	if !found {
		t.Fatalf("no job %s in the nightly plan", name)
	}
	if end := regexp.MustCompile(`(?m)^[^ \n]`).FindStringIndex(after); end != nil {
		after = after[:end[0]]
	}
	return after
}

func requireVariables(t *testing.T, job string, names ...string) {
	t.Helper()
	for _, name := range names {
		if !strings.Contains(job, "${"+name+":?") {
			t.Errorf("%s must be read from the environment and required", name)
		}
	}
}

var stagingVariables = []string{"bamboo_E2E_STAGING_CLIENT_ID", "bamboo_E2E_STAGING_CLIENT_SECRET", "bamboo_GITHUB_PRIVATE_ACCESS_KEY_SECRET"}

// One plan runs everything that is not a release, once a night: it holds a staging client, an issue token
// and the Claude subscription, so nothing else may start it, and it must never be given an API key.
func TestNightlyPlanRunsEverythingAt0200(t *testing.T) {
	plan := planSection(t, "CLI")
	for _, want := range []string{"name: CLI nightly", "expression: 0 0 2 ? * *", "- Checks\n", "- Smoke\n", "- Agent\n"} {
		if !strings.Contains(plan, want) {
			t.Errorf("the nightly plan lacks %q", want)
		}
	}
	for _, banned := range []string{"polling:", "shared: true", "ANTHROPIC", "API_KEY"} {
		if strings.Contains(plan, banned) {
			t.Errorf("the nightly plan must not contain %q", banned)
		}
	}
	for _, gone := range []string{"WS-CLIE", "WS-CLIA", "key: CLIE\n", "key: CLIA\n", "Staging CLI", "source-plan: WS-"} {
		if strings.Contains(specs(t), gone) {
			t.Errorf("the specs still mention %q", gone)
		}
	}
}

func TestNightlyChecksAlsoPackage(t *testing.T) {
	job := jobSection(t, "Checks")
	if _, after, found := strings.Cut(job, "make ci\n"); !found || !strings.Contains(after, "make snapshot\n") {
		t.Error("the checks job must run make ci, then make snapshot")
	}
	if strings.Contains(job, "bamboo_") {
		t.Error("the checks job needs no Bamboo variable")
	}
}

func TestNightlySmokeJob(t *testing.T) {
	job := jobSection(t, "Smoke")
	requireVariables(t, job, stagingVariables...)
	for _, want := range []string{"make e2e\n", "bamboo_buildFailed", "scripts/e2e-report-issue.sh e2e-report.txt", "pattern: e2e-report.txt"} {
		if !strings.Contains(job, want) {
			t.Errorf("the smoke job lacks %q", want)
		}
	}
}

// Exit 2 is "could not run" (no login, staging down), which fails the build and its notification, but is
// not a regression of the skills: only exit 1 opens the issue.
func TestNightlyAgentJob(t *testing.T) {
	job := jobSection(t, "Agent")
	requireVariables(t, job, stagingVariables...)
	if !strings.Contains(job, "make e2e-agent") {
		t.Error("the agent job must run make e2e-agent")
	}
	_, afterFinal, _ := strings.Cut(job, "final-tasks:")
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
	if !strings.Contains(job, "pattern: e2e-agent-transcripts/*") || !strings.Contains(job, "pattern: e2e-agent-report.txt") {
		t.Error("the report and the transcripts must be artifacts")
	}
}

// Plan keys are shared by every repository on the server, and a scan takes over a plan of the same key.
// WS-E2E is the web e2e plan of monorepo-typescript: this repository declares CLI plans only.
func TestSpecsDeclareOnlyPlansOfTheCLI(t *testing.T) {
	for _, key := range foreignPlanKeys(specs(t)) {
		t.Errorf("plan key %q does not belong to the CLI", key)
	}
}

// The job keys E2E and AGENT are inside the CLI's plan. The same words as a plan key are not.
func TestForeignPlanKeysAreRefused(t *testing.T) {
	jobs := "Smoke:\n  key: E2E\nAgent:\n  key: AGENT\n"
	if found := foreignPlanKeys(jobs); found != nil {
		t.Errorf("job keys are not plan keys: %v", found)
	}
	for _, spec := range []string{"  source-plan: WS-E2E\n", "plan:\n  key: WS-E2E\n", "  project-key: WS\n  key: E2E\n", "  key: AGENT\n"} {
		if foreignPlanKeys(jobs+spec) == nil {
			t.Errorf("%q must be refused", spec)
		}
	}
}

// foreignPlanKeys are the plan keys in the specs that are not the CLI's.
func foreignPlanKeys(content string) []string {
	// Only under the job's own name are these job keys.
	content = regexp.MustCompile(`(?m)^(?:Smoke:\n  key: E2E|Agent:\n  key: AGENT)$`).ReplaceAllString(content, "")
	var foreign []string
	for _, match := range regexp.MustCompile(`(?m)^  (?:source-plan|key): (\S+)$`).FindAllStringSubmatch(content, -1) {
		key := strings.TrimPrefix(strings.TrimPrefix(match[1], "WS-"), "WP-")
		if !strings.HasPrefix(key, "CLI") && key != "JOB1" {
			foreign = append(foreign, match[1])
		}
	}
	return foreign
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
		"NAME":                  true, // the placeholder in a comment
		"buildFailed":           true, "buildNumber": true, "resultsUrl": true,
	}
	for _, match := range regexp.MustCompile(`\$\{?bamboo[_.]([A-Za-z0-9_]+)`).FindAllStringSubmatch(specs(t), -1) {
		name := match[1]
		lower := strings.ToLower(name)
		if !notSecret[name] && !strings.Contains(lower, "secret") && !strings.Contains(lower, "password") {
			t.Errorf("%s is read from Bamboo, which would show it in plain text", name)
		}
	}
}
