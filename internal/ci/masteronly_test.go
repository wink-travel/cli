package ci

import (
	"strings"
	"testing"
)

// masterOnlyBlock is the guard of one nightly job, which must come before anything from the checkout runs.
func masterOnlyBlock(t *testing.T, name string) string {
	t.Helper()
	before, after, found := strings.Cut(jobSection(t, name), "# >>> master only")
	block, _, closed := strings.Cut(after, "# <<< master only")
	if !found || !closed {
		t.Fatalf("the %s job has no master only block", name)
	}
	if strings.Contains(before, "scripts/") || strings.Contains(before, "make ") {
		t.Fatalf("the %s job runs the checkout before its guard", name)
	}
	lines := strings.Split(block, "\n")[1:]
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	base := []string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-c", "init.defaultBranch=master"}
	out, err := command(dir, nil, "git", append(base, args...)...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(out)
}

// A run by hand of a pull request must not act on staging or use the Claude subscription.
func TestStagingJobsRunOnlyForCommitsOnMaster(t *testing.T) {
	block := masterOnlyBlock(t, "Smoke")
	if agent := masterOnlyBlock(t, "Agent"); agent != block {
		t.Fatal("the smoke and agent guards differ")
	}

	origin := t.TempDir()
	git(t, origin, "init", "--quiet")
	git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "one")
	older := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "two")
	head := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "switch", "--quiet", "-c", "side")
	git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "unmerged")
	side := git(t, origin, "rev-parse", "HEAD")
	git(t, origin, "switch", "--quiet", "master")

	for name, c := range map[string]struct {
		commit      string
		shallow     bool
		unreachable bool
		runs        bool
	}{
		"head of master":           {commit: head, runs: true},
		"older commit of master":   {commit: older, runs: true},
		"shallow head of master":   {commit: head, shallow: true, runs: true},
		"commit not on master":     {commit: side},
		"shallow, not on master":   {commit: side, shallow: true},
		"GitHub cannot be reached": {commit: head, unreachable: true},
	} {
		t.Run(name, func(t *testing.T) {
			clone := t.TempDir()
			git(t, clone, "init", "--quiet")
			fetch := []string{"fetch", "--quiet"}
			if c.shallow {
				fetch = append(fetch, "--depth", "1")
			}
			// A file:// URL, as git ignores --depth for a plain path.
			git(t, origin, "config", "uploadpack.allowAnySHA1InWant", "true")
			git(t, clone, append(fetch, "file://"+origin, c.commit)...)
			git(t, clone, "checkout", "--quiet", "FETCH_HEAD")

			target := "file://" + origin
			if c.unreachable {
				target = "file://" + origin + "/missing"
			}
			env := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url." + target + ".insteadOf",
				"GIT_CONFIG_VALUE_0=https://github.com/wink-travel/cli.git"}
			out, err := command(clone, env, "bash", "-c", "set -euo pipefail\n"+block+"\necho RAN")

			if c.unreachable {
				if err == nil || strings.Contains(out, "RAN") || strings.Contains(out, "SKIPPED") {
					t.Fatalf("an unreachable remote must fail the job: %v\n%s", err, out)
				}
				return
			}
			if err != nil || strings.Contains(out, "RAN") != c.runs || strings.Contains(out, "SKIPPED") == c.runs {
				t.Fatalf("runs should be %v: %v\n%s", c.runs, err, out)
			}
		})
	}
}
