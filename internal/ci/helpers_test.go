package ci

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join(append([]string{"..", ".."}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func command(dir string, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...) //nolint:gosec,noctx // fixed test inputs
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

type gitRepo struct {
	t   *testing.T
	dir string
}

var isolatedGit = []string{
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
	"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
}

func (r gitRepo) git(args ...string) {
	r.t.Helper()
	if out, err := command(r.dir, isolatedGit, "git", args...); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
