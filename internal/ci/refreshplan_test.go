package ci

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// The daily refresh holds the release token, which Bamboo may show to every step of its plan. The plan
// therefore runs only reviewed code from master, and the token reaches one command.
func TestSpecsRefreshPlanRunsDailyFromMasterOnly(t *testing.T) {
	plan := planSection(t, "CLIS")
	for _, want := range []string{"name: CLI specs", "expression: 0 0 3 ? * *", "- Refresh\n", "create: manually"} {
		if !strings.Contains(plan, want) {
			t.Errorf("the specs plan lacks %q", want)
		}
	}
	for _, banned := range []string{"polling:", "- tag:", "shared: true", "ANTHROPIC", "API_KEY", "GITHUB_PRIVATE_ACCESS_KEY", "git push"} {
		if strings.Contains(plan, banned) {
			t.Errorf("the specs plan must not contain %q", banned)
		}
	}
	if got := strings.Count(plan, "# >>> master only"); got != 2 {
		t.Errorf("each of the two steps must check that the commit is on master, found %d checks", got)
	}
	if !regexp.MustCompile(`(?m)^\s+- cron:\n\s+expression:`).MatchString(plan) {
		t.Error("the plan must run on a schedule")
	}
}

func TestSpecsRefreshFetchesThenPublishes(t *testing.T) {
	requireOrder(t, planSection(t, "CLIS"),
		"make specs SPECS_SUMMARY=\"$PWD/specs-summary.md\"",
		"make generate",
		"description: Fetch the specs and regenerate the commands",
		"scripts/refresh-specs-pr.sh specs-summary.md",
		"description: Open, update or close the pull request",
		"pattern: specs-summary.md",
	)
}

// "make specs" writes the summary only when something changed, and the artifact is not required, but Bamboo
// still logs an error for a missing file on every quiet day. The plan makes sure the file exists, after
// "make specs" so that a real summary is never replaced, and in dash syntax ([ ], not [[ ]]).
func TestSpecsRefreshAlwaysLeavesASummaryForTheArtifact(t *testing.T) {
	requireOrder(t, planSection(t, "CLIS"),
		"make specs SPECS_SUMMARY=\"$PWD/specs-summary.md\"",
		"if [ ! -e specs-summary.md ]; then",
		"echo \"make specs reported no change to the specs.\" > specs-summary.md",
		"\n            fi\n",
		"make generate",
	)
}

// Only the publishing command sees the token, and it is not exported.
func TestSpecsRefreshTokenReachesOnlyThePublishingCommand(t *testing.T) {
	plan := planSection(t, "CLIS")
	if got := strings.Count(plan, "bamboo_CLI_RELEASE_SECRET"); got != 1 {
		t.Fatalf("the token must be read in one place, found %d", got)
	}
	requireOrder(t, plan,
		"make generate",
		`GH_TOKEN="${bamboo_CLI_RELEASE_SECRET:?`,
		"scripts/refresh-specs-pr.sh specs-summary.md",
	)
	if strings.Contains(plan, "export GH_TOKEN") {
		t.Error("the token must not be exported: it is for one command only")
	}
}

// Bamboo refuses to import specs whose names or descriptions hold one of  " & ' < > \ , which leaves every plan
// of the project as it was, or disabled. It cannot be seen before a scan, so it is checked here.
func TestSpecsNamesAndDescriptionsHoldNoCharacterBambooRefuses(t *testing.T) {
	line := regexp.MustCompile(`(?m)^\s*(?:- )?(?:name|description): (.*)$`)
	for _, match := range line.FindAllStringSubmatch(specs(t), -1) {
		if strings.ContainsAny(match[1], "\"&'<>\\") {
			t.Errorf("Bamboo refuses one of \" & ' < > \\ in %q", match[0])
		}
	}
}

// The summary is written into the checkout, where Bamboo keeps it as an artifact. The script sends only files
// that differ from the commit, so an untracked summary would stop it.
func TestSpecsSummaryIsIgnoredByGit(t *testing.T) {
	if out, err := command(repoPath(t), nil, "git", "check-ignore", "--quiet", "specs-summary.md"); err != nil {
		t.Errorf("specs-summary.md must be in .gitignore: %v\n%s", err, out)
	}
}

func TestRefreshSpecsScriptNeverMergesOrApproves(t *testing.T) {
	content, err := os.ReadFile(repoPath(t, "scripts", "refresh-specs-pr.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"pr merge", "pr review", "--admin", "--auto", "api -X PUT", "/merge"} {
		if strings.Contains(string(content), banned) {
			t.Errorf("the script must not contain %q: merging is the owner's", banned)
		}
	}
}
