package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type versionRepo struct {
	gitRepo
	out string
}

func newVersionRepo(t *testing.T) versionRepo {
	t.Helper()
	if _, err := exec.LookPath("git-cliff"); err != nil {
		t.Skip("git-cliff is not installed")
	}
	root := t.TempDir()
	r := versionRepo{gitRepo: gitRepo{t: t, dir: filepath.Join(root, "work")}, out: filepath.Join(root, "out")}
	cliff, err := os.ReadFile(repoPath(t, "cliff.toml"))
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(r.dir, "cliff.toml"), string(cliff), 0o600)
	r.git("init", "--quiet", "--initial-branch=master")
	r.git("add", ".")
	r.git("commit", "--quiet", "-m", "feat: first")
	r.git("tag", "-a", "v0.1.0", "-m", "v0.1.0")
	return r
}

func (r versionRepo) commit(subject string) {
	r.git("commit", "--quiet", "--allow-empty", "-m", subject)
}

func (r versionRepo) run() (string, error) {
	return command(r.dir, isolatedGit, repoPath(r.t, "scripts", "release-version.sh"), r.out)
}

// require runs the script and checks the one-line files it writes.
func (r versionRepo) require(tag, previous string) {
	r.t.Helper()
	if out, err := r.run(); err != nil {
		r.t.Fatalf("%v\n%s", err, out)
	}
	head, err := command(r.dir, isolatedGit, "git", "rev-parse", "HEAD")
	if err != nil {
		r.t.Fatal(err)
	}
	for name, want := range map[string]string{
		"TAG": tag, "PREVIOUS": previous, "COMMIT": strings.TrimSpace(head),
		"version.properties": "version=" + strings.TrimPrefix(tag, "v"),
	} {
		if got := strings.TrimSpace(r.read(name)); got != want {
			r.t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
}

func (r versionRepo) read(name string) string {
	r.t.Helper()
	content, err := os.ReadFile(filepath.Join(r.out, name)) //nolint:gosec // paths under t.TempDir()
	if err != nil {
		r.t.Fatal(err)
	}
	return string(content)
}

func TestVersionBumpsFromTheCommits(t *testing.T) {
	r := newVersionRepo(t)
	r.commit("feat: a")
	r.require("v0.2.0", "v0.1.0")
	notes := r.read("NOTES.md")
	if !strings.HasPrefix(notes, "## [0.2.0] - ") || !strings.Contains(notes, "- A (") {
		t.Errorf("notes of 0.2.0:\n%s", notes)
	}
	if strings.Contains(notes, "First") {
		t.Errorf("notes must not repeat the previous release:\n%s", notes)
	}
}

// A squash merge puts the pull request's description in the body, which may well talk about the marker.
func TestVersionCountsACommitThatOnlyMentionsNoCIInItsBody(t *testing.T) {
	r := newVersionRepo(t)
	r.git("commit", "--quiet", "--allow-empty", "-m", "feat: a", "-m", "The changelog commit says [no ci].")
	r.require("v0.2.0", "v0.1.0")
	if notes := r.read("NOTES.md"); !strings.Contains(notes, "- A (") {
		t.Errorf("the change must be listed:\n%s", notes)
	}
}

// The merge of a changelog pull request is built like any other, but there is nothing to release.
func TestVersionWithOnlyBookkeepingStillBuilds(t *testing.T) {
	r := newVersionRepo(t)
	r.commit("build: x [no ci]")
	r.require("v0.1.1", "v0.1.0")
	if notes := r.read("NOTES.md"); notes != "" {
		t.Errorf("there is nothing to list, got:\n%s", notes)
	}
}

func TestVersionOfATaggedCommitIsItsTag(t *testing.T) {
	r := newVersionRepo(t)
	r.commit("feat: a")
	r.git("tag", "v0.2.0")
	r.require("v0.2.0", "v0.1.0")
	if notes := r.read("NOTES.md"); !strings.HasPrefix(notes, "## [0.2.0] - ") || !strings.Contains(notes, "- A (") {
		t.Errorf("notes of 0.2.0:\n%s", notes)
	}
}

func TestVersionRefusesACommitBehindTheLatestRelease(t *testing.T) {
	r := newVersionRepo(t)
	r.commit("feat: a")
	r.commit("feat: b")
	r.git("tag", "v0.2.0")
	r.git("switch", "--quiet", "--detach", "HEAD~1")
	out, err := r.run()
	if err == nil || !strings.Contains(out, "v0.2.0") {
		t.Errorf("expected a refusal naming v0.2.0, got err=%v\n%s", err, out)
	}
}
