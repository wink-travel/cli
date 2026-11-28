package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// releaseGH stands in for the GitHub CLI; "pr merge" does a real squash merge into the bare origin.
const releaseGH = `#!/bin/bash
set -e
case "$1 $2" in
  "api user") echo me ;;
  "api orgs/"*) echo "${FAKE_ROLE:-admin}" ;;
  "repo view") echo wink-travel ;;
  "pr list")
    # Only the branch that was actually merged has a merged PR.
    [[ "$*" != *merged* || ! -f "$FAKE_STATE/sha" || "$*" != *"--head $(cat "$FAKE_STATE/head") "* ]] || echo 1
    ;;
  "pr create")
    while [[ $# -gt 0 ]]; do [[ "$1" != --head ]] || echo "$2" > "$FAKE_STATE/head"; shift; done
    echo https://github.com/wink-travel/cli/pull/1
    ;;
  "pr merge")
    rm -rf "$FAKE_STATE/merge"
    git clone --quiet "$FAKE_ORIGIN" "$FAKE_STATE/merge"
    cd "$FAKE_STATE/merge"
    git push --quiet origin "origin/$(cat "$FAKE_STATE/head"):refs/pull/1/head" --force
    [[ -z "${FAKE_RACE:-}" ]] || git commit --quiet --allow-empty -m "feat: raced in"
    git merge --quiet --squash "origin/$(cat "$FAKE_STATE/head")" > /dev/null
    git commit --quiet -m "build: release [no ci]"
    git push --quiet origin master
    git rev-parse HEAD > "$FAKE_STATE/sha"
    ;;
  "pr view") cat "$FAKE_STATE/sha" ;;
  "release create") echo "$3" > "$FAKE_STATE/release" ;;
  *) exit 64 ;;
esac
`

type releaseRepo struct {
	gitRepo
	origin, state string
	env           []string
}

func newReleaseRepo(t *testing.T) releaseRepo {
	t.Helper()
	if _, err := exec.LookPath("git-cliff"); err != nil {
		t.Skip("git-cliff is not installed")
	}
	root := t.TempDir()
	r := releaseRepo{
		gitRepo: gitRepo{t: t, dir: filepath.Join(root, "work")},
		origin:  filepath.Join(root, "origin.git"),
		state:   filepath.Join(root, "state"),
	}
	bin := filepath.Join(root, "bin")
	mustWrite(t, filepath.Join(bin, "gh"), releaseGH, 0o700)
	for name, mode := range map[string]os.FileMode{"release.bash": 0o700, "cliff.toml": 0o600} {
		content, err := os.ReadFile(repoPath(t, name))
		if err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(r.dir, name), string(content), mode)
	}
	mustWrite(t, filepath.Join(r.state, ".keep"), "", 0o600)
	r.env = append([]string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"FAKE_ORIGIN=" + r.origin, "FAKE_STATE=" + r.state,
	}, isolatedGit...)

	r.git("init", "--quiet", "--bare", "--initial-branch=master", r.origin)
	r.git("init", "--quiet", "--initial-branch=master")
	r.git("remote", "add", "origin", r.origin)
	r.git("add", ".")
	r.git("commit", "--quiet", "-m", "feat: first")
	r.git("push", "--quiet", "origin", "master")
	return r
}

func (r releaseRepo) release(args ...string) (string, error) {
	return command(r.dir, r.env, "./release.bash", args...)
}

func (r releaseRepo) output(args ...string) string {
	r.t.Helper()
	out, err := command(r.dir, isolatedGit, "git", args...)
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func TestReleaseDryRunChangesNothing(t *testing.T) {
	r := newReleaseRepo(t)
	out, err := r.release("--dry-run")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "v0.1.0") {
		t.Errorf("dry run should announce v0.1.0:\n%s", out)
	}
	if tags := r.output("tag"); tags != "" {
		t.Errorf("dry run created tags: %s", tags)
	}
}

func TestReleaseTagsTheMergedReleaseCommit(t *testing.T) {
	r := newReleaseRepo(t)
	// Two releases in a row: the second one has to extend the existing changelog.
	for _, want := range []string{"0.1.0", "0.1.1"} {
		out, err := r.release("--yes")
		if err != nil {
			t.Fatalf("release %s: %v\n%s", want, err, out)
		}
		remote := r.output("ls-remote", "--tags", "origin")
		if !strings.Contains(remote, "refs/tags/v"+want) {
			t.Fatalf("tag v%s was not pushed: %s", want, remote)
		}
		changelog := r.output("show", "v"+want+":CHANGELOG.md")
		if !strings.Contains(changelog, "## ["+want+"]") {
			t.Errorf("changelog at v%s lacks its entry:\n%s", want, changelog)
		}
		released, err := os.ReadFile(filepath.Join(r.state, "release"))
		if err != nil || strings.TrimSpace(string(released)) != "v"+want {
			t.Errorf("GitHub release = %q (%v), want v%s", released, err, want)
		}
		if err := os.RemoveAll(filepath.Join(r.state, "merge")); err != nil {
			t.Fatal(err)
		}
		if want == "0.1.0" {
			r.git("commit", "--quiet", "--allow-empty", "-m", "fix: bug")
			r.git("push", "--quiet", "origin", "master")
		}
	}
	changelog := r.output("show", "v0.1.1:CHANGELOG.md")
	if strings.Count(changelog, "# wink changelog") != 1 || !strings.Contains(changelog, "## [0.1.0]") {
		t.Errorf("changelog must keep one header and the earlier entry:\n%s", changelog)
	}
}

func TestReleaseRefusesWhenThereIsNothingToRelease(t *testing.T) {
	r := newReleaseRepo(t)
	r.git("tag", "v0.1.0")
	r.git("push", "--quiet", "origin", "v0.1.0")
	out, err := r.release("--dry-run")
	if err == nil || !strings.Contains(out, "nothing to release") {
		t.Errorf("expected \"nothing to release\", got err=%v\n%s", err, out)
	}
}

func TestReleaseResumesAPendingReleaseEvenAfterNewCommits(t *testing.T) {
	r := newReleaseRepo(t)
	r.git("tag", "v0.1.0")
	r.git("push", "--quiet", "origin", "v0.1.0")
	r.git("commit", "--quiet", "--allow-empty", "-m", "fix: bug")
	r.git("push", "--quiet", "origin", "master")
	hook := filepath.Join(r.origin, "hooks", "pre-receive")
	mustWrite(t, hook, "#!/bin/sh\nwhile read -r old new ref; do case $ref in refs/tags/*) exit 1;; esac; done\n", 0o700)
	if out, err := r.release("--yes"); err == nil {
		t.Fatalf("the tag push should have been refused:\n%s", out)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	r.git("pull", "--quiet", "--ff-only", "origin", "master")
	released := r.output("rev-parse", "HEAD")
	r.git("commit", "--quiet", "--allow-empty", "-m", "feat: landed later")
	r.git("push", "--quiet", "origin", "master")

	out, err := r.release("--yes")
	if err != nil {
		t.Fatalf("resume: %v\n%s", err, out)
	}
	if got := r.output("rev-parse", "v0.1.1^{commit}"); got != released {
		t.Errorf("v0.1.1 = %s, want the release commit %s\n%s", got, released, out)
	}
}

func TestReleaseNeverTagsAMergeThatPickedUpOtherCommits(t *testing.T) {
	r := newReleaseRepo(t)
	r.env = append(r.env, "FAKE_RACE=1")
	for attempt := 1; attempt <= 2; attempt++ {
		out, err := r.release("--yes")
		if err == nil || !strings.Contains(out, "Not tagging") {
			t.Fatalf("attempt %d: expected a refusal, got err=%v\n%s", attempt, err, out)
		}
		if tags := r.output("ls-remote", "--tags", "origin"); tags != "" {
			t.Fatalf("attempt %d pushed a tag: %s", attempt, tags)
		}
		r.git("pull", "--quiet", "--ff-only", "origin", "master")
	}
}

func TestReleaseBranchOverrideIsForDryRunsOnly(t *testing.T) {
	r := newReleaseRepo(t)
	r.git("switch", "--quiet", "-c", "other")
	r.git("push", "--quiet", "origin", "other")
	r.env = append(r.env, "RELEASE_BRANCH=other")
	if out, err := r.release("--yes"); err == nil || !strings.Contains(out, "only for --dry-run") {
		t.Errorf("expected a refusal, got err=%v\n%s", err, out)
	}
	if out, err := r.release("--dry-run"); err != nil {
		t.Errorf("dry run from another branch must work: %v\n%s", err, out)
	}
}

func TestReleaseRefusesNonOwners(t *testing.T) {
	r := newReleaseRepo(t)
	r.env = append(r.env, "FAKE_ROLE=member")
	out, err := r.release("--dry-run")
	if err == nil || !strings.Contains(out, "organization owner") {
		t.Errorf("expected an owner error, got err=%v\n%s", err, out)
	}
}
