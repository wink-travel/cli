package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recordGH stands in for the GitHub CLI. $FAKE_STATE/refs lists the tags and $FAKE_STATE/commit-<tag> says
// where each points. Everything that writes is logged, and the release notes are kept.
const recordGH = `#!/bin/bash
args="$*"
case "$1 $2" in
  "api --paginate")
    [[ -z "${FAKE_TAGS_FAIL:-}" ]] || { echo "HTTP 500" >&2; exit 1; }
    cat "$FAKE_STATE/refs" ;;
  "api repos/wink-travel/cli/commits/"*) cat "$FAKE_STATE/commit-${2##*/}" ;;
  "api -X") echo "ref $args" >> "$FAKE_LOG" ;;
  "release view")
    case "${FAKE_RELEASE:-missing}" in
      exists) ;;
      missing) echo "release not found" >&2; exit 1 ;;
      *) echo "HTTP 500" >&2; exit 1 ;;
    esac ;;
  "release create")
    echo "create $args" >> "$FAKE_LOG"
    while [[ $# -gt 0 ]]; do [[ "$1" != -F ]] || cp "$2" "$FAKE_STATE/body"; shift; done ;;
  *) exit 64 ;;
esac
`

const recordSHA = "0123456789012345678901234567890123456789"

const recordNotes = "## [0.2.0] - 2026-12-11\n\n### Features\n\n- Say \"$HOME\" and `backticks` (abc1234)\n"

type record struct {
	dir, state, log string
	env             []string
}

func newRecord(t *testing.T) record {
	t.Helper()
	root := t.TempDir()
	r := record{dir: filepath.Join(root, "out"), state: filepath.Join(root, "state"), log: filepath.Join(root, "log")}
	bin := filepath.Join(root, "bin")
	mustWrite(t, filepath.Join(bin, "gh"), recordGH, 0o700)
	for name, content := range map[string]string{"TAG": "v0.2.0\n", "COMMIT": recordSHA + "\n", "PREVIOUS": "v0.1.0\n", "NOTES.md": recordNotes} {
		mustWrite(t, filepath.Join(r.dir, name), content, 0o600)
	}
	r.tags(t, "v0.1.0")
	r.env = []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_STATE=" + r.state, "FAKE_LOG=" + r.log, "GH_TOKEN=t",
	}
	return r
}

// tags sets the tags GitHub has; "name=sha" says where one points.
func (r record) tags(t *testing.T, tags ...string) {
	t.Helper()
	var refs strings.Builder
	for _, tag := range tags {
		name, sha, found := strings.Cut(tag, "=")
		if !found {
			sha = strings.Repeat("f", 40)
		}
		refs.WriteString("refs/tags/" + name + "\n")
		mustWrite(t, filepath.Join(r.state, "commit-"+name), sha+"\n", 0o600)
	}
	mustWrite(t, filepath.Join(r.state, "refs"), refs.String(), 0o600)
}

func (r record) run(t *testing.T, env ...string) (string, string, error) {
	t.Helper()
	out, err := command(r.dir, append(r.env, env...), repoPath(t, "scripts", "record-release.sh"), r.dir)
	logged, readErr := os.ReadFile(r.log)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return out, string(logged), err
}

func TestRecordCreatesTheTagAndADraftWithTheNotes(t *testing.T) {
	r := newRecord(t)
	out, logged, err := r.run(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(logged), "\n")
	if len(lines) != 2 {
		t.Fatalf("want a tag and then a release:\n%s", logged)
	}
	for _, want := range []string{"POST repos/wink-travel/cli/git/refs", "ref=refs/tags/v0.2.0", "sha=" + recordSHA} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("the tag lacks %q: %s", want, lines[0])
		}
	}
	for _, want := range []string{"release create v0.2.0", "--draft", "--verify-tag"} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("the release lacks %q: %s", want, lines[1])
		}
	}
	body, err := os.ReadFile(filepath.Join(r.state, "body"))
	if err != nil {
		t.Fatal(err)
	}
	if _, want, _ := strings.Cut(recordNotes, "\n"); string(body) != want {
		t.Errorf("notes are %q, want %q", body, want)
	}
}

func TestRecordRefusesWithoutWriting(t *testing.T) {
	for name, prepare := range map[string]func(record){
		"a newer release exists":    func(r record) { r.tags(t, "v0.1.0", "v0.3.0") },
		"the tag is somewhere else": func(r record) { r.tags(t, "v0.1.0", "v0.2.0") },
		"released since this build": func(r record) { r.tags(t, "v0.1.0", "v0.1.1") },
		"there is nothing to list":  func(r record) { mustWrite(t, filepath.Join(r.dir, "NOTES.md"), "", 0o600) },
		"this is not a release tag": func(r record) { mustWrite(t, filepath.Join(r.dir, "TAG"), "v0.2.0-rc.1\n", 0o600) },
	} {
		r := newRecord(t)
		prepare(r)
		if out, logged, err := r.run(t); err == nil || logged != "" {
			t.Errorf("%s: expected a refusal and no write, got err=%v\n%s\n%s", name, err, logged, out)
		}
	}
}

func TestRecordResumesWhereAnEarlierRunStopped(t *testing.T) {
	r := newRecord(t)
	r.tags(t, "v0.1.0", "v0.2.0="+recordSHA)
	out, logged, err := r.run(t)
	if err != nil || strings.Contains(logged, "ref ") || !strings.HasPrefix(logged, "create ") {
		t.Errorf("want only the release made: err=%v\n%s\n%s", err, logged, out)
	}

	r = newRecord(t)
	r.tags(t, "v0.1.0", "v0.2.0="+recordSHA)
	if out, logged, err := r.run(t, "FAKE_RELEASE=exists"); err != nil || logged != "" {
		t.Errorf("want nothing written: err=%v\n%s\n%s", err, logged, out)
	}
}

// A build made before the last promotion is refused, and polling will not build its commit again.
func TestRecordSaysHowToGetANewBuild(t *testing.T) {
	for _, tags := range [][]string{{"v0.1.0", "v0.2.0"}, {"v0.1.0", "v0.1.1"}} {
		r := newRecord(t)
		r.tags(t, tags...)
		if out, _, err := r.run(t); err == nil || !strings.Contains(out, "run CLI-CLI by hand") {
			t.Errorf("%v: the refusal must say how to get a new build: err=%v\n%s", tags, err, out)
		}
	}
}

// Only "not found" means missing: any other failure of GitHub stops the run before it writes.
func TestRecordStopsWhenGitHubCannotBeRead(t *testing.T) {
	for _, failure := range []string{"FAKE_TAGS_FAIL=1", "FAKE_RELEASE=error"} {
		if out, logged, err := newRecord(t).run(t, failure); err == nil || logged != "" {
			t.Errorf("%s: expected failure and no write, got err=%v\n%s\n%s", failure, err, logged, out)
		}
	}
}
