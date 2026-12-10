package ci

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeTapGH stands in for the GitHub CLI against the tap. $FAKE_TAP is the formula on master (absent: there is
// none), and every call that writes is logged to $FAKE_LOG.
const fakeTapGH = `#!/bin/bash
args="$*"
case "$args" in
  *contents/Formula/wink-cli.rb*)
    if [[ -n "${FAKE_READ_ERROR:-}" ]]; then echo "gh: nope (HTTP $FAKE_READ_ERROR)" >&2; exit 1; fi
    if [[ ! -f "$FAKE_TAP" ]]; then echo '{"message":"Not Found"}'; echo "gh: Not Found (HTTP 404)" >&2; exit 1; fi
    cat "$FAKE_TAP" ;;
  "api -X DELETE "*) echo "delete $4" >> "$FAKE_LOG" ;;
  "api -X POST "*) echo "ref ${*:5}" >> "$FAKE_LOG" ;;
  *git/ref/heads/master*) echo base-sha ;;
  *git/ref/heads/*) [[ -n "${FAKE_BRANCH:-}" ]] || { echo "gh: Not Found (HTTP 404)" >&2; exit 1; } ;;
  "api graphql "*)
    [[ "$args" == *createCommitOnBranch* ]] || exit 64
    echo "commit $(printf '%s\n' "$@" | grep -E '^(repo|branch|head|title|content)=' | tr '\n' ' ')" >> "$FAKE_LOG"
    echo new-sha ;;
  "pr create "*) echo "pr create $*" | tr '\n' ' ' >> "$FAKE_LOG"; echo >> "$FAKE_LOG"; echo https://github.com/wink-travel/homebrew-tap/pull/7 ;;
  "pr merge "*)
    echo "$args" >> "$FAKE_LOG"
    [[ $(grep -c '^pr merge' "$FAKE_LOG") -gt ${FAKE_MERGE_FAILS:-0} ]] ;;
  *) echo "unexpected: $args" >&2; exit 64 ;;
esac
`

func formulaOf(version, note string) string {
	return "class WinkCli < Formula\n  # " + note + "\n" +
		`  url "https://github.com/wink-travel/cli/releases/download/v` + version + `/wink_` + version + `_darwin_arm64.tar.gz"` + "\n" +
		`  url "https://github.com/wink-travel/cli/releases/download/v` + version + `/wink_` + version + `_linux_amd64.tar.gz"` + "\nend\n"
}

// publish runs publish-formula.sh for a release, against a tap holding the given formula ("" for none).
func publish(t *testing.T, version, onTap string, env ...string) (out string, writes []string, err error) {
	t.Helper()
	root := t.TempDir()
	dir, log, tap := filepath.Join(root, "out"), filepath.Join(root, "log"), filepath.Join(root, "tap.rb")
	mustWrite(t, filepath.Join(root, "bin", "gh"), fakeTapGH, 0o700)
	mustWrite(t, filepath.Join(dir, "TAG"), "v"+version+"\n", 0o600)
	mustWrite(t, filepath.Join(dir, "wink-cli.rb"), formulaOf(version, "new"), 0o600)
	if onTap != "" {
		mustWrite(t, tap, onTap, 0o600)
	}
	env = append([]string{
		"PATH=" + filepath.Join(root, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_LOG=" + log, "FAKE_TAP=" + tap, "GH_TOKEN=t", "MERGE_ATTEMPTS=3", "MERGE_SECONDS=0",
	}, env...)
	out, err = command(dir, env, repoPath(t, "scripts", "publish-formula.sh"), dir)
	logged, readErr := os.ReadFile(log) //nolint:gosec // a temp file
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	if len(logged) > 0 {
		writes = strings.Split(strings.TrimSuffix(string(logged), "\n"), "\n")
	}
	return out, writes, err
}

func wantWrites(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("writes:\n%s\nwant %d starting with %q", strings.Join(got, "\n"), len(want), want)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("write %d is %q, want it to start with %q", i, got[i], want[i])
		}
	}
}

const mergeCall = "pr merge https://github.com/wink-travel/homebrew-tap/pull/7 --repo wink-travel/homebrew-tap --squash --delete-branch --match-head-commit new-sha"

func TestPublishFormulaByPullRequest(t *testing.T) {
	for name, onTap := range map[string]string{"first formula": "", "older formula": formulaOf("1.2.2", "old")} {
		t.Run(name, func(t *testing.T) {
			out, writes, err := publish(t, "1.2.3", onTap)
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			content := base64.StdEncoding.EncodeToString([]byte(formulaOf("1.2.3", "new")))
			wantWrites(t, writes,
				"ref -f ref=refs/heads/wink-cli-1.2.3 -f sha=base-sha",
				"commit repo=wink-travel/homebrew-tap branch=wink-cli-1.2.3 head=base-sha title=wink-cli 1.2.3 content="+content,
				"pr create pr create --repo wink-travel/homebrew-tap --base master --head wink-cli-1.2.3 --title wink-cli 1.2.3",
				mergeCall)
		})
	}
}

func TestPublishFormulaLeavesTheSameFileAlone(t *testing.T) {
	out, writes, err := publish(t, "1.2.3", formulaOf("1.2.3", "new"))
	if err != nil || len(writes) != 0 {
		t.Fatalf("want nothing written, got %v %v\n%s", err, writes, out)
	}
}

// Redeploying an old release must not move the tap backwards, and 0.10 is newer than 0.9.
func TestPublishFormulaNeverGoesBackwards(t *testing.T) {
	out, writes, err := publish(t, "0.9.0", formulaOf("0.10.0", "old"))
	if err != nil || len(writes) != 0 || !strings.Contains(out, "newer") {
		t.Fatalf("want nothing written and a word about the newer tap, got %v %v\n%s", err, writes, out)
	}
	out, writes, err = publish(t, "0.10.0", formulaOf("0.9.0", "old"))
	if err != nil || len(writes) != 4 {
		t.Fatalf("want 0.10.0 published over 0.9.0, got %v %v\n%s", err, writes, out)
	}
}

// "Cannot read the tap" is not "the tap has no formula".
func TestPublishFormulaStopsWhenItCannotTellWhatIsThere(t *testing.T) {
	for name, in := range map[string]struct{ onTap, env string }{
		"bad token":          {"", "FAKE_READ_ERROR=401"},
		"server error":       {"", "FAKE_READ_ERROR=500"},
		"unreadable version": {"class WinkCli < Formula\nend\n", "FAKE_READ_ERROR="},
		"no token":           {"", "GH_TOKEN="},
	} {
		out, writes, err := publish(t, "1.2.3", in.onTap, in.env)
		if err == nil || len(writes) != 0 {
			t.Errorf("%s: want a failure with nothing written, got %v %v\n%s", name, err, writes, out)
		}
	}
}

// A run that stopped halfway leaves its branch: it is made again, which also closes its pull request.
func TestPublishFormulaStartsAgainOverALeftoverBranch(t *testing.T) {
	out, writes, err := publish(t, "1.2.3", "", "FAKE_BRANCH=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(writes) != 5 || writes[0] != "delete repos/wink-travel/homebrew-tap/git/refs/heads/wink-cli-1.2.3" {
		t.Fatalf("want the old branch deleted first, got %v", writes)
	}
}

func TestPublishFormulaRetriesTheMerge(t *testing.T) {
	out, writes, err := publish(t, "1.2.3", "", "FAKE_MERGE_FAILS=1")
	if err != nil || len(writes) != 5 || writes[4] != mergeCall {
		t.Fatalf("want a second merge that works, got %v %v\n%s", err, writes, out)
	}
	const attempts = 3
	out, writes, err = publish(t, "1.2.3", "", "FAKE_MERGE_FAILS="+strconv.Itoa(attempts))
	if err == nil || len(writes) != 3+attempts {
		t.Fatalf("want a failure after %d merges, got %v %v\n%s", attempts, err, writes, out)
	}
}
