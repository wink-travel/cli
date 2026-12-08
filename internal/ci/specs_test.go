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
	if got := strings.Count(content, "create: manually"); got != 3 {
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
	for name, wantAtLeast := range map[string]int{"bamboo_COSIGN_PRIVATE_KEY": 2, "bamboo_COSIGN_PASSWORD": 2, "bamboo_GITHUB_PRIVATE_ACCESS_KEY": 2} {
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
