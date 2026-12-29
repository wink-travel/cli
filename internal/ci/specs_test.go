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
	_, after, found := strings.Cut(planSection(t, "CLIE"), "\n"+name+":\n")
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
	plan := planSection(t, "CLIE")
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
	for _, gone := range []string{"WS-CLI", "WP-CLI", "CLI-CLIA", "key: CLIA\n", "Staging CLI", "source-plan: CLI-CLIE"} {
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

// A scan takes over a plan of the same key, so this repository declares only the plans of the CLI project:
// CLI-CLI, the release, CLI-CLIE, the nightly run, CLI-CLIS, the specs, and CLI-PR, the pull requests.
func TestSpecsDeclareOnlyPlansOfTheCLI(t *testing.T) {
	for _, key := range foreignPlanKeys(specs(t)) {
		t.Errorf("plan key %q does not belong to the CLI", key)
	}
}

// The job keys E2E and AGENT are inside the CLI's plan. The same words as a plan key are not.
func TestForeignPlanKeysAreRefused(t *testing.T) {
	jobs := "Checks:\n  key: CHECKS\nAgent:\n  key: AGENT\nTest:\n  key: TEST\n  project-key: CLI\n  key: PR\n"
	if found := foreignPlanKeys(jobs); found != nil {
		t.Errorf("job keys are not plan keys: %v", found)
	}
	for _, spec := range []string{"  source-plan: WS-E2E\n", "plan:\n  key: WS-E2E\n", "  project-key: WS\n", "  key: E2E\n", "  key: AGENT\n", "  project-key: AP\n  key: PR\n"} {
		if foreignPlanKeys(jobs+spec) == nil {
			t.Errorf("%q must be refused", spec)
		}
	}
}

// foreignPlanKeys are the plan keys in the specs that are not the CLI's.
func foreignPlanKeys(content string) []string {
	// Only under the job's own name are these job keys, and PR is a plan key of every project.
	content = regexp.MustCompile(`(?m)^(?:Checks:\n  key: CHECKS|Agent:\n  key: AGENT|Test:\n  key: TEST|  project-key: CLI\n  key: PR)$`).ReplaceAllString(content, "")
	var foreign []string
	for _, match := range regexp.MustCompile(`(?m)^  (?:project-key|source-plan|key): (\S+)$`).FindAllStringSubmatch(content, -1) {
		key := strings.TrimPrefix(match[1], "CLI-")
		if !strings.HasPrefix(key, "CLI") && key != "JOB1" && match[1] != "CLI-PR" {
			foreign = append(foreign, match[1])
		}
	}
	return foreign
}

// A pull request's code runs in a container that gets nothing of the agent: no folder, no variable.
func TestPullRequestPlanIsolatesTheBranch(t *testing.T) {
	plan := planSection(t, "PR")
	for _, want := range []string{"triggers: []\n", "--cap-drop ALL --security-opt no-new-privileges", `-v "$name-cache:/cache" "$name"`,
		// Building an image runs outside the container, so the branch does not supply the Dockerfile.
		`git archive "$master:ci/pull-request" | docker build`} {
		if !strings.Contains(plan, want) {
			t.Errorf("the pull request plan lacks %q", want)
		}
	}
	if strings.Count(plan, " -v ") != 1 {
		t.Error("the container may mount its download cache only")
	}
	for _, banned := range []string{"bamboo_", "--env", " -e ", "--volume", "--mount", "--privileged", "docker.sock", "artifacts:"} {
		if strings.Contains(plan, banned) {
			t.Errorf("the pull request plan must not contain %q", banned)
		}
	}
}

// The release signs its files and its image, and pushes it: the secrets come from the environment of the
// deployment and are required there.
func TestReleaseSecretsComeFromTheEnvironment(t *testing.T) {
	content := specs(t)
	for name, wantAtLeast := range map[string]int{"bamboo_COSIGN_PRIVATE_SECRET": 2, "bamboo_COSIGN_PASSWORD": 2, "bamboo_GHCR_SECRET": 1} {
		if got := strings.Count(content, "${"+name+":?"); got < wantAtLeast {
			t.Errorf("%s must be required from the environment in %d places, found %d", name, wantAtLeast, got)
		}
	}
}

// goreleaser reads the origin remote even when it publishes nothing.
func TestProductionBuildSetsTheOriginRemote(t *testing.T) {
	if !strings.Contains(specs(t), `git remote set-url origin "$url"`) {
		t.Error("the production build must point origin at the repository before goreleaser runs")
	}
}

// releaseParts are the production build and its deployment.
func releaseParts(t *testing.T) (build, deployment string) {
	t.Helper()
	build, deployment, found := strings.Cut(planSection(t, "CLI"), "\ndeployment:\n")
	if !found {
		t.Fatal("the release plan has no deployment")
	}
	return build, deployment
}

func requireOrder(t *testing.T, section string, steps ...string) {
	t.Helper()
	for _, step := range steps {
		var ok bool
		if _, section, ok = strings.Cut(section, step); !ok {
			t.Fatalf("the specs lack %q, or have it out of order", step)
		}
	}
}

// Every master commit is built and nothing is published until someone promotes a build.
func TestReleaseBuildsMasterAndWaitsForPromotion(t *testing.T) {
	build, deployment := releaseParts(t)
	if !strings.Contains(build, "- polling:\n      period: '180'") || strings.Contains(build, "- tag:") {
		t.Error("the production build must poll master, not wait for a tag")
	}
	if strings.Contains(build, "COSIGN") {
		t.Error("a build must not sign: only a promoted release carries a signature")
	}
	if strings.Contains(deployment, "build-success") {
		t.Error("nothing may be promoted by itself")
	}
	if strings.Contains(specs(t), "git push") {
		t.Error("the specs push nothing: the tag is made by the deployment")
	}
	if !strings.Contains(deployment, "next-version-name: ${bamboo.inject.version}-${bamboo.buildNumber}") {
		t.Error("a Bamboo release must be named after the version it would publish")
	}
}

func TestProductionBuildVetsTheCommitAndNamesTheVersion(t *testing.T) {
	build, _ := releaseParts(t)
	requireOrder(t, build,
		`git fetch --quiet --tags "$url" master`,
		"if ! git merge-base --is-ancestor HEAD FETCH_HEAD; then",
		"exit 1",
		"CI_CHANNEL=production . scripts/ci-env.sh",
		"make ci",
		"scripts/release-version.sh out",
		`git -c tag.gpgsign=false tag "$tag"`,
		"goreleaser release --clean --skip=publish,sign",
		"scripts/smoke-release.sh dist",
		"- inject-variables:",
		"file: out/version.properties",
		"scope: RESULT",
	)
	for _, name := range []string{
		"scripts/record-release.sh", "scripts/sign-release.sh", "scripts/upload-release.sh", "scripts/changelog-pr.sh",
		"scripts/mirror-skills-pr.sh", "scripts/push-image.sh", "scripts/publish-formula.sh", "scripts/check-formula.sh", "Dockerfile", "cosign.pub",
	} {
		if !regexp.MustCompile(`(?m)^ *cp (\S+ )*` + regexp.QuoteMeta(name) + ` (\S+ )*out/$`).MatchString(build) {
			t.Errorf("%s must be copied to out/: the deployment has no checkout", name)
		}
	}
}

func TestPromotionRecordsSignsPublishesAndThenWritesTheChangelog(t *testing.T) {
	_, deployment := releaseParts(t)
	requireOrder(t, deployment,
		"bash ./record-release.sh .", "bash ./sign-release.sh .", "bash ./upload-release.sh .", "bash ./push-image.sh .",
		"bash ./publish-formula.sh .", "/bin/bash ./check-formula.sh .", "bash ./changelog-pr.sh .",
	)
	if got := strings.Count(deployment, `GH_TOKEN="${bamboo_CLI_RELEASE_SECRET:?`); got != 4 {
		t.Errorf("record, sign, upload and changelog each require the release token, found %d", got)
	}
	if strings.Contains(deployment, "- checkout") || strings.Contains(deployment, "GITHUB_PRIVATE_ACCESS_KEY_SECRET") {
		t.Error("the deployment has no checkout and no issue token")
	}
}

// The skills are offered to wink-skills last: a release that is out is never held back by it, and the token
// limited to that repository reaches this one command only.
func TestPromotionMirrorsTheSkillsLastWithItsOwnToken(t *testing.T) {
	build, deployment := releaseParts(t)
	requireOrder(t, deployment,
		"bash ./changelog-pr.sh .",
		`GH_TOKEN="${bamboo_WINK_SKILLS_SECRET:?`,
		"bash ./mirror-skills-pr.sh .",
		"description: Open the pull request that mirrors the skills",
		"final-tasks: []",
	)
	whole := specs(t)
	if got := strings.Count(whole, "bamboo_WINK_SKILLS_SECRET"); got != 1 {
		t.Errorf("the wink-skills token must be read in one place, found %d", got)
	}
	if strings.Contains(whole, "export GH_TOKEN=\"${bamboo_WINK_SKILLS_SECRET") || strings.Contains(build, "WINK_SKILLS") {
		t.Error("the wink-skills token is for the deployment's last command only, and is not exported")
	}
	if strings.Contains(strings.SplitN(deployment, "mirror-skills-pr.sh", 2)[1], "bash ./") {
		t.Error("nothing may follow the mirror: a failure there must not hide an earlier step")
	}
}

// The formula is made before anything is published, and reaches the tap only after the release has its files.
func TestReleasePublishesTheFormula(t *testing.T) {
	production := planSection(t, "CLI")
	order := []string{
		"scripts/release-version.sh out",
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
	production := planSection(t, "CLI")
	order := []string{
		"goreleaser release --clean",
		`WINK_CLIENT_ID="${bamboo_E2E_STAGING_CLIENT_ID:?`,
		`WINK_CLIENT_SECRET="${bamboo_E2E_STAGING_CLIENT_SECRET:?`,
		"scripts/smoke-release.sh dist",
		"cp dist/*.tar.gz",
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
		"E2E_STAGING_CLIENT_ID":  true,
		"WINK_E2E_RATE_PROVIDER": true, // an account id, which is no secret
		"NAME":                   true, // the placeholder in a comment
		"inject":                 true, // the version the build reports
		"buildFailed":            true, "buildNumber": true, "resultsUrl": true,
	}
	for _, match := range regexp.MustCompile(`\$\{?bamboo[_.]([A-Za-z0-9_]+)`).FindAllStringSubmatch(specs(t), -1) {
		name := match[1]
		lower := strings.ToLower(name)
		if !notSecret[name] && !strings.Contains(lower, "secret") && !strings.Contains(lower, "password") {
			t.Errorf("%s is read from Bamboo, which would show it in plain text", name)
		}
	}
}
