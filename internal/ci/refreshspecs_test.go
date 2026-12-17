package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// refreshGH is a fake gh: it answers from $FAKE_* variables and logs everything that writes, one line per
// call. A request body sent with --input is logged with it.
const refreshGH = `#!/bin/bash
args=$(tr '\n' ' ' <<< "$*")
case "$1 $2" in
  "api user") echo "${FAKE_BOT-spec-bot}" ;;
  "api repos/spec-bot/cli")
    [[ -z "${FAKE_NO_FORK:-}" ]] || exit 1
    echo "${FAKE_PARENT-wink-travel/cli}" ;;
  "api repos/wink-travel/cli") echo "${FAKE_PUSH-false}" ;;
  "api repos/spec-bot/cli/git/ref/heads/specs/refresh") [[ -n "${FAKE_BRANCH:-}" ]] || exit 1 ;;
  "api repos/spec-bot/cli/git/ref/heads/specs/refresh-tmp") [[ -n "${FAKE_TMP:-}" ]] || exit 1 ;;
  "api -X") echo "api $args" >> "$FAKE_LOG" ;;
  "api graphql")
    input=${args#*--input }; input=${input%% *}
    echo "graphql $(tr '\n' ' ' < "$input")" >> "$FAKE_LOG"
    n=$(($(cat "$FAKE_STATE/n" 2>/dev/null || echo 0) + 1)); echo $n > "$FAKE_STATE/n"; echo "oid$n" ;;
  "pr list")
    while [[ $# -gt 0 ]]; do [[ "$1" != --jq ]] || jq -r "$2" <<< "${FAKE_PRS:-[]}"; shift; done ;;
  "pr create"|"pr edit") echo "$args" >> "$FAKE_LOG"
    while [[ $# -gt 0 ]]; do [[ "$1" != --body-file ]] || echo "body: $(cat "$2")" >> "$FAKE_LOG"; shift; done
    echo https://github.com/wink-travel/cli/pull/7 ;;
  "pr close") echo "close $args" >> "$FAKE_LOG" ;;
  *) echo "unexpected $args" >> "$FAKE_LOG"; exit 64 ;;
esac
`

const (
	refreshPRs     = `[{"number":9,"headRepositoryOwner":{"login":"spec-bot"},"body":"old\n\n<!-- specs-refresh: FP -->"},{"number":4,"headRepositoryOwner":{"login":"somebody"},"body":"other"}]`
	refreshSummary = "## Platform API 41.0.0\n\n- added: GET /thing\n"
)

type refreshRun struct {
	t     *testing.T
	repo  string
	state string
	log   string
	bin   string
}

// newRefresh makes a repository with a committed copy of the specs and some generated code.
func newRefresh(t *testing.T) refreshRun {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not installed")
	}
	root := t.TempDir()
	r := refreshRun{t: t, repo: filepath.Join(root, "repo"), state: filepath.Join(root, "state"), log: filepath.Join(root, "log"), bin: filepath.Join(root, "bin")}
	mustWrite(t, filepath.Join(r.bin, "gh"), refreshGH, 0o700)
	for path, content := range map[string]string{
		"specs/SOURCE.json":                "{\n  \"version\": \"40.0.1\"\n}\n",
		"specs/user.json":                  "{\"a\":1}\n",
		"specs/old.json":                   "{\"gone\":true}\n",
		"internal/cmd/generated/user_1.go": "package generated\n",
		"README.md":                        "readme\n",
	} {
		mustWrite(t, filepath.Join(r.repo, path), content, 0o600)
	}
	r.git("init", "-q", "-b", "master")
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "init")
	return r
}

func (r refreshRun) git(args ...string) string {
	r.t.Helper()
	out, err := command(r.repo, isolatedGit, "git", args...)
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (r refreshRun) write(path, content string) {
	r.t.Helper()
	mustWrite(r.t, filepath.Join(r.repo, path), content, 0o600)
}

// platformMoves is what "make specs && make generate" leaves behind: two files changed or added, one removed.
func (r refreshRun) platformMoves() {
	r.t.Helper()
	r.write("specs/SOURCE.json", "{\n  \"version\": \"41.0.0\"\n}\n")
	r.write("specs/user.json", "{\"a\":2}\n")
	r.write("internal/cmd/generated/user_2.go", "package generated\n// new\n")
	if err := os.Remove(filepath.Join(r.repo, "specs/old.json")); err != nil {
		r.t.Fatal(err)
	}
}

func (r refreshRun) run(summary string, env ...string) (string, string, error) {
	r.t.Helper()
	summaryFile := filepath.Join(r.state, "summary.md")
	mustWrite(r.t, summaryFile, summary, 0o600)
	out, err := command(r.repo, append([]string{
		"PATH=" + r.bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_STATE=" + r.state, "FAKE_LOG=" + r.log, "GH_TOKEN=t",
	}, env...), repoPath(r.t, "scripts", "refresh-specs-pr.sh"), summaryFile)
	logged, readErr := os.ReadFile(r.log) //nolint:gosec // paths under t.TempDir()
	if readErr != nil && !os.IsNotExist(readErr) {
		r.t.Fatal(readErr)
	}
	if err := os.RemoveAll(r.log); err != nil {
		r.t.Fatal(err)
	}
	return out, string(logged), err
}

func requireNone(t *testing.T, logged string, unwanted ...string) {
	t.Helper()
	for _, bad := range append(unwanted, "unexpected", "merge", "review") {
		if strings.Contains(logged, bad) {
			t.Errorf("the log must not contain %q:\n%s", bad, logged)
		}
	}
}

func requireAll(t *testing.T, logged string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(logged, want) {
			t.Errorf("log lacks %q:\n%s", want, logged)
		}
	}
}

func TestRefreshSpecsDoesNothingWhenNothingChanged(t *testing.T) {
	r := newRefresh(t)
	out, logged, err := r.run(refreshSummary)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if logged != "" {
		t.Errorf("nothing changed, nothing may be written:\n%s", logged)
	}
}

func TestRefreshSpecsClosesItsPullRequestWhenMasterCaughtUp(t *testing.T) {
	r := newRefresh(t)
	out, logged, err := r.run(refreshSummary, "FAKE_PRS="+refreshPRs, "FAKE_BRANCH=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	requireAll(t, logged,
		"close pr close 9 --repo wink-travel/cli",
		"api -X DELETE repos/spec-bot/cli/git/refs/heads/specs/refresh",
	)
	requireNone(t, logged, "pr close 4", "graphql")
}

func TestRefreshSpecsClosesItsPullRequestEvenWhenTheBranchIsGone(t *testing.T) {
	r := newRefresh(t)
	out, logged, err := r.run(refreshSummary, "FAKE_PRS="+refreshPRs)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	requireAll(t, logged, "close pr close 9 --repo wink-travel/cli")
	requireNone(t, logged, "DELETE")
}

func TestRefreshSpecsOpensOnePullRequestFromTheFork(t *testing.T) {
	r := newRefresh(t)
	r.platformMoves()
	out, logged, err := r.run(refreshSummary)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	head := strings.TrimSpace(r.git("rev-parse", "HEAD"))
	requireAll(t, logged,
		"api -X POST repos/spec-bot/cli/git/refs -f ref=refs/heads/specs/refresh-tmp -f sha="+head,
		"api -X POST repos/spec-bot/cli/git/refs -f ref=refs/heads/specs/refresh -f sha=oid4",
		"api -X DELETE repos/spec-bot/cli/git/refs/heads/specs/refresh-tmp",
		"pr create --repo wink-travel/cli --base master --head spec-bot:specs/refresh --title chore: update API specs to 41.0.0 --body-file",
		"body: ## Platform API 41.0.0",
		"<!-- specs-refresh: ",
	)
	// One commit per file, each on top of the last, each on the bot's own fork.
	if got := strings.Count(logged, "graphql "); got != 4 {
		t.Errorf("want four commits (SOURCE.json, user.json, user_2.go, old.json removed), got %d:\n%s", got, logged)
	}
	requireAll(t, logged,
		`"head":"`+head+`"`, `"head":"oid1"`, `"head":"oid3"`,
		`"repo":"spec-bot/cli"`, `"path":"specs/old.json"`, "deletions: [{path: $path}]",
		`"path":"internal/cmd/generated/user_2.go","content":"cGFja2FnZSBnZW5lcmF0ZWQKLy8gbmV3Cg=="`,
	)
	requireNone(t, logged, "pr edit", "pr close", "-X PATCH")
}

func TestRefreshSpecsMovesItsBranchAndEditsItsPullRequest(t *testing.T) {
	r := newRefresh(t)
	r.platformMoves()
	out, logged, err := r.run(refreshSummary, "FAKE_PRS="+refreshPRs, "FAKE_BRANCH=1", "FAKE_TMP=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	requireAll(t, logged,
		"api -X DELETE repos/spec-bot/cli/git/refs/heads/specs/refresh-tmp", // a leftover is removed first
		"api -X PATCH repos/spec-bot/cli/git/refs/heads/specs/refresh -f sha=oid4 -F force=true",
		"pr edit 9 --repo wink-travel/cli --title chore: update API specs to 41.0.0 --body-file",
	)
	requireNone(t, logged, "pr create", "pr close")
}

func TestRefreshSpecsLeavesAPullRequestThatHoldsTheSameContent(t *testing.T) {
	r := newRefresh(t)
	r.platformMoves()
	_, first, err := r.run(refreshSummary)
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(first, "<!-- specs-refresh: ")
	fingerprint, _, _ := strings.Cut(after, " -->")
	if !found || len(fingerprint) != 64 {
		t.Fatalf("the body must carry a SHA-256 fingerprint of the files:\n%s", first)
	}
	prs := strings.ReplaceAll(refreshPRs, "FP", fingerprint)
	out, logged, err := r.run(refreshSummary, "FAKE_PRS="+prs, "FAKE_BRANCH=1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if logged != "" {
		t.Errorf("the pull request already holds this content, nothing may be written:\n%s", logged)
	}
	// Another change is another fingerprint.
	r.write("specs/user.json", "{\"a\":3}\n")
	if _, logged, err = r.run(refreshSummary, "FAKE_PRS="+prs, "FAKE_BRANCH=1"); err != nil || !strings.Contains(logged, "pr edit 9") {
		t.Errorf("new content must update the pull request (%v):\n%s", err, logged)
	}
}

func TestRefreshSpecsCutsALongSummary(t *testing.T) {
	r := newRefresh(t)
	r.platformMoves()
	_, logged, err := r.run(strings.Repeat("x", 70000))
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(logged, "body: ")
	body, _, _ = strings.Cut(body, "\npr ")
	if len(body) > 65536 || !strings.Contains(body, "cut") || !strings.Contains(body, "<!-- specs-refresh: ") {
		t.Errorf("the description must fit GitHub's limit, say it was cut and keep its fingerprint (%d bytes)", len(body))
	}
}

func TestRefreshSpecsSaysSoWhenThereIsNoSummary(t *testing.T) {
	r := newRefresh(t)
	r.platformMoves()
	_, logged, err := r.run("")
	if err != nil || !strings.Contains(logged, "no summary") {
		t.Errorf("an empty summary must be said, not left as an empty description (%v):\n%s", err, logged)
	}
}

func TestRefreshSpecsRefusesWhatItMustNot(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(refreshRun)
		env     []string
		want    string
	}{
		"a token with write access to the repository": {env: []string{"FAKE_PUSH=true"}, want: "write access"},
		"a fork of another repository":                {env: []string{"FAKE_PARENT=someone/else"}, want: "not a fork of wink-travel/cli"},
		"no fork":                                     {env: []string{"FAKE_NO_FORK=1"}, want: "fork"},
		"no token":                                    {env: []string{"GH_TOKEN="}, want: "GH_TOKEN"},
		"a change to an unrelated file": {prepare: func(r refreshRun) {
			r.write("README.md", "changed\n")
		}, want: "README.md"},
		"a path it cannot send safely": {prepare: func(r refreshRun) {
			r.write("internal/cmd/generated/a b.go", "x\n")
		}, want: "a b.go"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRefresh(t)
			r.platformMoves()
			if tc.prepare != nil {
				tc.prepare(r)
			}
			out, logged, err := r.run(refreshSummary, tc.env...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Errorf("want a refusal naming %q, got %v\n%s", tc.want, err, out)
			}
			requireNone(t, logged, "graphql", "pr create", "-X POST")
		})
	}
}
