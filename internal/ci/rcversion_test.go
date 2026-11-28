package ci

import (
	"os/exec"
	"strings"
	"testing"
)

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

func (r gitRepo) commit(subject string) { r.git("commit", "--allow-empty", "-m", subject) }

func TestRCVersion(t *testing.T) {
	if _, err := exec.LookPath("git-cliff"); err != nil {
		t.Skip("git-cliff is not installed")
	}

	tests := []struct {
		name  string
		setup func(gitRepo)
		want  string
	}{
		{
			name:  "no release yet",
			setup: func(r gitRepo) { r.commit("feat: first") },
			want:  "0.1.0-rc.7",
		},
		{
			name:  "feature after a release bumps the minor version",
			setup: func(r gitRepo) { r.commit("feat: first"); r.git("tag", "v0.1.0"); r.commit("feat: second") },
			want:  "0.2.0-rc.7",
		},
		{
			name:  "fix after a release bumps the patch version",
			setup: func(r gitRepo) { r.commit("feat: first"); r.git("tag", "v0.1.0"); r.commit("fix: bug") },
			want:  "0.1.1-rc.7",
		},
		{
			name:  "just released still sorts above the release",
			setup: func(r gitRepo) { r.commit("feat: first"); r.git("tag", "v0.1.9") },
			want:  "0.1.10-rc.7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := gitRepo{t: t, dir: t.TempDir()}
			repo.git("init", "--quiet")
			tt.setup(repo)

			env := append([]string{"CLIFF_CONFIG=" + repoPath(t, "cliff.toml")}, isolatedGit...)
			out, err := command(repo.dir, env, repoPath(t, "scripts", "rc-version.sh"), "7")
			if err != nil {
				t.Fatalf("rc-version.sh: %v\n%s", err, out)
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if got := lines[len(lines)-1]; got != tt.want {
				t.Errorf("rc version = %q, want %q (output: %s)", got, tt.want, out)
			}
		})
	}
}
