package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/skillkit"
)

// withOlderBundle makes bundledSkills return the real skills with different file content, as an older
// release would have shipped, and restores the real ones when the returned function is called.
func withOlderBundle(t *testing.T) (restore func()) {
	t.Helper()
	bundled := bundledSkills
	bundledSkills = func() ([]skillkit.Skill, error) {
		all, err := bundled()
		if err != nil {
			return nil, err
		}
		old := make([]skillkit.Skill, len(all))
		for i, k := range all {
			files := make([]skillkit.File, len(k.Files))
			for j, f := range k.Files {
				files[j] = skillkit.File{Path: f.Path, Data: append(append([]byte{}, f.Data...), []byte("\nolder release\n")...)}
			}
			k.Files = files
			old[i] = k
		}
		return old, nil
	}
	return func() { bundledSkills = bundled }
}

func installOlder(t *testing.T, home, cwd string, args ...string) {
	t.Helper()
	restore := withOlderBundle(t)
	defer restore()
	if o := invokeSkills(t, home, cwd, append([]string{"skills", "install"}, args...)...); o.code != 0 {
		t.Fatal(o.stderr)
	}
}

func TestSkillsUpdateReportsAFailedDestinationAndCarriesOn(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	installOlder(t, home, cwd)
	readOnlyDir(t, filepath.Join(home, ".claude", "skills"))
	o := invokeSkills(t, home, cwd, "skills", "update")
	rows := rowsOf(t, o)
	if o.code != 1 || len(rows) != 2 || rows[0].Result != "failed" || rows[0].Reason == "" || rows[1].Result != "written" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsUpdateAndPathAcceptClientAll(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	if o := invokeSkills(t, home, cwd, "skills", "update", "--client", "all"); o.code != 0 || len(rowsOf(t, o)) == 0 {
		t.Errorf("update: %d %s", o.code, o.stderr)
	}
	if o := invokeSkills(t, home, cwd, "skills", "path", "wink-cli", "--client", "all"); o.code != 0 {
		t.Errorf("path: %d %s", o.code, o.stderr)
	}
	for _, cmd := range [][]string{{"skills", "update", "--client", "bogus"}, {"skills", "path", "wink-cli", "--client", "bogus"}} {
		if o := invokeSkills(t, home, cwd, cmd...); o.code != 2 {
			t.Errorf("%v: %d %s", cmd, o.code, o.stderr)
		}
	}
}

func TestSkillsUpdateRefreshesAnOutdatedInstall(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	installOlder(t, home, cwd)
	file := filepath.Join(home, ".claude", "skills", "wink-cli", "SKILL.md")
	if got, _ := os.ReadFile(file); !strings.Contains(string(got), "older release") { //nolint:gosec // a path in a test temp dir
		t.Fatal("setup: the old content was not installed")
	}
	o := invokeSkills(t, home, cwd, "skills", "update")
	rows := rowsOf(t, o)
	if o.code != 0 || len(rows) != 1 || rows[0].Result != "written" || rows[0].Client != "claude" || rows[0].Scope != "user" {
		t.Fatalf("%d %+v %s", o.code, rows, o.stderr)
	}
	if got, _ := os.ReadFile(file); strings.Contains(string(got), "older release") { //nolint:gosec // a path in a test temp dir
		t.Error("the file was not rewritten")
	}
}

func TestSkillsUpdateInstallsNothingNew(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	installOlder(t, home, cwd, "--client", "claude")
	o := invokeSkills(t, home, cwd, "skills", "update")
	rows := rowsOf(t, o)
	if o.code != 0 || len(rows) != 1 || rows[0].Client != "claude" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
	if _, err := os.Stat(filepath.Join(home, ".agents", "skills")); err == nil {
		t.Error("update installed into codex")
	}
	if _, err := os.Stat(filepath.Join(cwd, ".claude")); err == nil {
		t.Error("update installed into the project")
	}
}

func TestSkillsUpdateWithNothingInstalledIsAnEmptyListExit0(t *testing.T) {
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, t.TempDir(), "skills", "update")
	if rows := rowsOf(t, o); o.code != 0 || len(rows) != 0 {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsUpdateWithNothingInstalledSaysSoInText(t *testing.T) {
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, t.TempDir(), "skills", "update", "-o", "text")
	if o.code != 0 || !strings.Contains(o.stdout, "no wink skills are installed; run wink skills install") {
		t.Errorf("%d %q %s", o.code, o.stdout, o.stderr)
	}
}

func TestSkillsUpdateRefusesAnEditedSkill(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	installOlder(t, home, cwd)
	file := filepath.Join(home, ".claude", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := invokeSkills(t, home, cwd, "skills", "update")
	rows := rowsOf(t, o)
	if o.code != 2 || len(rows) != 1 || rows[0].Result != "refused" || rows[0].Reason == "" {
		t.Fatalf("%d %+v %s", o.code, rows, o.stderr)
	}
	if got, _ := os.ReadFile(file); string(got) != "mine" { //nolint:gosec // a path in a test temp dir
		t.Errorf("the edit was lost: %q", got)
	}
	o = invokeSkills(t, home, cwd, "skills", "update", "--force")
	if rows := rowsOf(t, o); o.code != 0 || len(rows) != 1 || rows[0].Result != "written" {
		t.Errorf("--force: %d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsUpdateNarrowedByClient(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	installOlder(t, home, cwd)
	o := invokeSkills(t, home, cwd, "skills", "update", "--client", "codex")
	rows := rowsOf(t, o)
	if o.code != 0 || len(rows) != 1 || rows[0].Client != "codex" {
		t.Fatalf("%d %+v %s", o.code, rows, o.stderr)
	}
	got, _ := os.ReadFile(filepath.Join(home, ".claude", "skills", "wink-cli", "SKILL.md")) //nolint:gosec // a path in a test temp dir
	if !strings.Contains(string(got), "older release") {
		t.Error("claude was updated although --client codex was given")
	}
}

func TestSkillsUpdateNarrowedByScopeAndName(t *testing.T) {
	repo := t.TempDir()
	mustMkdir(t, repo, ".git")
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	installOlder(t, home, repo)
	installOlder(t, home, repo, "--scope", "project", "--client", "claude")
	o := invokeSkills(t, home, repo, "skills", "update", "--scope", "project", "wink-cli")
	rows := rowsOf(t, o)
	if o.code != 0 || len(rows) != 1 || rows[0].Scope != "project" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsUpdateWithoutHomeIsExit2ExceptForProject(t *testing.T) {
	o := invokeSkills(t, "", t.TempDir(), "skills", "update")
	if o.code != 2 || !strings.Contains(o.stderr, "HOME is not set") {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
	o = invokeSkills(t, "", t.TempDir(), "skills", "update", "--scope", "project")
	if o.code != 0 {
		t.Errorf("project scope: %d: %s", o.code, o.stderr)
	}
}

func TestSkillsUpdateBadFlagsAndUnknownNameAreExit2(t *testing.T) {
	for _, args := range [][]string{{"--client", "vim"}, {"--scope", "galaxy"}, {"nope"}} {
		o := invokeSkills(t, t.TempDir(), t.TempDir(), append([]string{"skills", "update"}, args...)...)
		if o.code != 2 {
			t.Errorf("%v: %d: %s", args, o.code, o.stderr)
		}
	}
}
