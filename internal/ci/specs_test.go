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
		t.Errorf("both build plans need \"create: manually\", found %d", got)
	}
	if strings.Contains(content, "for-pull-request") || strings.Contains(content, "for-new-branch") {
		t.Error("automatic branch plans are not allowed")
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
