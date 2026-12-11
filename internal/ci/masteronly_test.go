package ci

import (
	"strings"
	"testing"
)

// masterOnlyBlocks are the guards of one nightly job, one per script of it. Every script, final tasks
// included, must have its guard before anything from the checkout runs: a skipped job still runs its final
// task, with the issue token in reach.
func masterOnlyBlocks(t *testing.T, name string) []string {
	t.Helper()
	scripts := strings.Split(jobSection(t, name), "- script:")[1:]
	if len(scripts) != 2 {
		t.Fatalf("want the task and the final task of the %s job, found %d scripts", name, len(scripts))
	}
	blocks := make([]string, 0, len(scripts))
	for i, script := range scripts {
		before, after, found := strings.Cut(script, "# >>> master only")
		block, _, closed := strings.Cut(after, "# <<< master only")
		if !found || !closed {
			t.Fatalf("script %d of the %s job has no master only block", i+1, name)
		}
		if strings.Contains(before, "scripts/") || strings.Contains(before, "make ") {
			t.Fatalf("script %d of the %s job runs the checkout before its guard", i+1, name)
		}
		lines := strings.Split(block, "\n")[1:]
		for j := range lines {
			lines[j] = strings.TrimSpace(lines[j])
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	return blocks
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := command(dir, isolatedGit, "git", append([]string{"-c", "init.defaultBranch=master"}, args...)...)
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(out)
}

// A run by hand of a pull request must not act on staging or use the Claude subscription.
func TestStagingJobsRunOnlyForCommitsOnMaster(t *testing.T) {
	blocks := append(masterOnlyBlocks(t, "Smoke"), masterOnlyBlocks(t, "Agent")...)
	block := blocks[0]
	for _, other := range blocks[1:] {
		if other != block {
			t.Fatal("the guards differ")
		}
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
