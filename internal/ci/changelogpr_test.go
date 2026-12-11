package ci

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// changelogGH serves $FAKE_STATE/CHANGELOG.md and logs everything that writes, one line per call.
const changelogGH = `#!/bin/bash
args=$(tr '\n' ' ' <<< "$*")
case "$1 $2" in
  "api repos/wink-travel/cli/git/ref/heads/master") echo abc123 ;;
  "api -H")
    [[ -z "${FAKE_READ_FAIL:-}" ]] || exit 1
    cat "$FAKE_STATE/CHANGELOG.md" ;;
  "pr list")
    [[ -z "${FAKE_LIST_FAIL:-}" ]] || exit 1
    while [[ $# -gt 0 ]]; do [[ "$1" != --jq ]] || jq -r "$2" <<< "${FAKE_PRS:-[]}"; shift; done ;;
  "release view")
    [[ -z "${FAKE_VIEW_FAIL:-}" ]] || exit 1
    echo "${FAKE_PUBLISHED_AT-2026-12-20T03:04:05Z}" ;;
  "api repos/wink-travel/cli/git/ref/heads/release/"*) [[ -n "${FAKE_BRANCH:-}" ]] || exit 1 ;;
  "api -X") echo "api $args" >> "$FAKE_LOG" ;;
  "api graphql") echo "graphql $args" >> "$FAKE_LOG"; echo def456 ;;
  "pr create") echo "create $args" >> "$FAKE_LOG"; echo https://github.com/wink-travel/cli/pull/7 ;;
  *) echo "unexpected $args" >> "$FAKE_LOG"; exit 64 ;;
esac
`

const (
	oldChangelog = "# wink changelog\n\n## [0.1.0] - 2026-12-10\n\n- Old \\n \"$x\"\n"
	newNotes     = "## [0.2.0] - 2026-12-11\n\n### Features\n\n- Say \"$HOME\", `ticks` and \\t (abc1234)\n"
)

func runChangelogPR(t *testing.T, changelog string, env ...string) (string, string, error) {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not installed")
	}
	root := t.TempDir()
	dir, bin, state, log := filepath.Join(root, "out"), filepath.Join(root, "bin"), filepath.Join(root, "state"), filepath.Join(root, "log")
	mustWrite(t, filepath.Join(bin, "gh"), changelogGH, 0o700)
	mustWrite(t, filepath.Join(dir, "TAG"), "v0.2.0\n", 0o600)
	mustWrite(t, filepath.Join(dir, "NOTES.md"), newNotes, 0o600)
	mustWrite(t, filepath.Join(state, "CHANGELOG.md"), changelog, 0o600)
	out, err := command(dir, append([]string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_STATE=" + state, "FAKE_LOG=" + log, "GH_TOKEN=t",
	}, env...), repoPath(t, "scripts", "changelog-pr.sh"), dir)
	logged, readErr := os.ReadFile(log) //nolint:gosec // paths under t.TempDir()
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return out, string(logged), err
}

func TestChangelogPROpensOneWithTheNotesOnTop(t *testing.T) {
	out, logged, err := runChangelogPR(t, oldChangelog)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	title := "build: :bookmark: release version 0.2.0 [no ci]"
	for _, want := range []string{
		"ref=refs/heads/release/0.2.0", "sha=abc123", "createCommitOnBranch", "branch=release/0.2.0", "head=abc123",
		"title=" + title, "create pr create", "--base master", "--head release/0.2.0", "--title " + title,
	} {
		if !strings.Contains(logged, want) {
			t.Errorf("log lacks %q:\n%s", want, logged)
		}
	}
	if strings.Contains(logged, "merge") || strings.Contains(logged, "unexpected") {
		t.Errorf("the pull request is the owner's to merge:\n%s", logged)
	}
	_, after, found := strings.Cut(logged, "content=")
	if !found {
		t.Fatalf("nothing committed:\n%s", logged)
	}
	committed, err := base64.StdEncoding.DecodeString(strings.Fields(after)[0])
	if err != nil {
		t.Fatal(err)
	}
	// The notes were written when the build was made; the entry carries the day it was released.
	released := strings.Replace(newNotes, "2026-12-11", "2026-12-20", 1)
	want := "# wink changelog\n\n" + released + "\n" + strings.TrimPrefix(oldChangelog, "# wink changelog\n\n")
	if string(committed) != want {
		t.Errorf("committed\n%q\nwant\n%q", committed, want)
	}
}

func TestChangelogPRLeavesWhatIsThere(t *testing.T) {
	for name, run := range map[string]func() (string, string, error){
		"master has the entry": func() (string, string, error) { return runChangelogPR(t, newNotes) },
		"a pull request exists": func() (string, string, error) {
			return runChangelogPR(t, oldChangelog, `FAKE_PRS=[{"isCrossRepository":false}]`)
		},
	} {
		if out, logged, err := run(); err != nil || logged != "" {
			t.Errorf("%s: want nothing written, got err=%v\n%s\n%s", name, err, logged, out)
		}
	}
}

// The repository is public: anyone can open a pull request from a fork branch with the same name.
func TestChangelogPRIsNotStoppedByAPullRequestFromAFork(t *testing.T) {
	out, logged, err := runChangelogPR(t, oldChangelog, `FAKE_PRS=[{"isCrossRepository":true}]`)
	if err != nil || !strings.Contains(logged, "create pr create") {
		t.Errorf("the pull request must still be opened: err=%v\n%s\n%s", err, logged, out)
	}
}

func TestChangelogPRRemakesABranchLeftWithoutOne(t *testing.T) {
	out, logged, err := runChangelogPR(t, oldChangelog, "FAKE_BRANCH=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.HasPrefix(logged, "api api -X DELETE repos/wink-travel/cli/git/refs/heads/release/0.2.0") {
		t.Errorf("the left branch must go first:\n%s", logged)
	}
}

func TestChangelogPRStopsWhenGitHubCannotBeRead(t *testing.T) {
	for _, failure := range []string{"FAKE_READ_FAIL=1", "FAKE_LIST_FAIL=1", "FAKE_VIEW_FAIL=1", "FAKE_PUBLISHED_AT=", "GH_TOKEN="} {
		if out, logged, err := runChangelogPR(t, oldChangelog, failure); err == nil || logged != "" {
			t.Errorf("%s: expected failure and no write, got err=%v\n%s\n%s", failure, err, logged, out)
		}
	}
}
