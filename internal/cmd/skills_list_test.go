package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/skillkit"
)

type listedInstall struct {
	Client, Scope, Dest, State, Reason string
}

type listedSkill struct {
	Name, Version, Description string
	Installs                   []listedInstall
}

func TestSkillsListShowsStatePerInstall(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	// project scope: older release (outdated); user claude: current; user codex: edited.
	installOlder(t, home, cwd, "--scope", "project", "--client", "claude")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	edited := filepath.Join(home, ".agents", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(edited, []byte("mine\n"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := invokeSkills(t, home, cwd, "skills", "list")
	if o.code != 0 {
		t.Fatalf("%d: %s", o.code, o.stderr)
	}
	var listed []listedSkill
	if err := json.Unmarshal([]byte(o.stdout), &listed); err != nil {
		t.Fatalf("%v: %q", err, o.stdout)
	}
	if len(listed) == 0 || listed[0].Name != "wink-cli" || listed[0].Version == "" || listed[0].Description == "" || len(listed[0].Installs) != 4 {
		t.Fatalf("listed: %+v", listed)
	}
	got := map[string]string{}
	for _, i := range listed[0].Installs {
		got[i.Scope+"/"+i.Client] = i.State
		if !filepath.IsAbs(i.Dest) {
			t.Errorf("dest is not absolute: %q", i.Dest)
		}
	}
	want := map[string]string{"user/claude": "current", "user/codex": "modified", "project/claude": "outdated", "project/codex": "not-installed"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: %q, want %q (all: %v)", k, got[k], v, got)
		}
	}
}

func TestSkillsListWithoutHomeIsExit2(t *testing.T) {
	o := invokeSkills(t, "", t.TempDir(), "skills", "list")
	if o.code != 2 || !strings.Contains(o.stderr, "HOME is not set") {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathPrintsInstalledDirs(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	o := invokeSkills(t, home, cwd, "skills", "path", "wink-cli")
	var dirs []string
	if err := json.Unmarshal([]byte(o.stdout), &dirs); err != nil || o.code != 0 {
		t.Fatalf("%d %v: %q %s", o.code, err, o.stdout, o.stderr)
	}
	if len(dirs) != 1 || dirs[0] != filepath.Join(home, ".claude", "skills", "wink-cli") {
		t.Errorf("dirs: %v", dirs)
	}
	o = invokeSkills(t, home, cwd, "skills", "path", "wink-cli", "--scope", "project")
	if o.code != 5 {
		t.Errorf("project scope has nothing installed: %d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathNotInstalledIsExit5(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), t.TempDir(), "skills", "path", "wink-cli")
	if o.code != 5 {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathUnknownSkillIsExit2(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), t.TempDir(), "skills", "path", "nope")
	if o.code != 2 {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
	o = invokeSkills(t, t.TempDir(), t.TempDir(), "skills", "path")
	if o.code != 2 {
		t.Errorf("no name: %d: %s", o.code, o.stderr)
	}
}

// listedInstallsFixture builds one outdated, one current and one modified install.
func listedInstallsFixture(t *testing.T) (home, cwd string) {
	t.Helper()
	home, cwd = t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	installOlder(t, home, cwd, "--scope", "project", "--client", "claude")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	edited := filepath.Join(home, ".agents", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(edited, []byte("mine\n"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	return home, cwd
}

func TestSkillsListTableAndTextShowStateAndDestPerInstall(t *testing.T) {
	home, cwd := listedInstallsFixture(t)
	want := map[string]string{
		"current":  filepath.Join(home, ".claude", "skills", "wink-cli"),
		"modified": filepath.Join(home, ".agents", "skills", "wink-cli"),
		"outdated": filepath.Join(cwd, ".claude", "skills", "wink-cli"),
	}
	for _, format := range []string{"table", "text"} {
		o := invokeSkills(t, home, cwd, "skills", "list", "-o", format)
		if o.code != 0 {
			t.Fatalf("%s: %d: %s", format, o.code, o.stderr)
		}
		for state, dest := range want {
			var row string
			for _, line := range strings.Split(o.stdout, "\n") {
				if strings.Contains(line, dest) {
					row = line
				}
			}
			if row == "" || !strings.Contains(row, state) || !strings.Contains(row, "wink-cli") {
				t.Errorf("%s: no row with dest %s and state %s in:\n%s", format, dest, state, o.stdout)
			}
		}
		if strings.Contains(o.stdout, "not-installed") {
			t.Errorf("%s: a missing install should have no row:\n%s", format, o.stdout)
		}
	}
}

func TestSkillsListTableOfNothingInstalledIsOneNotInstalledRow(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, cwd, "skills", "list", "-o", "table")
	if o.code != 0 || strings.Count(o.stdout, "wink-cli") != 1 || !strings.Contains(o.stdout, "not-installed") {
		t.Errorf("%d: %s", o.code, o.stdout)
	}
}

func TestSkillsListJSONKeepsNestedShape(t *testing.T) {
	home, cwd := listedInstallsFixture(t)
	o := invokeSkills(t, home, cwd, "skills", "list", "-o", "json")
	var raw []map[string]any
	if err := json.Unmarshal([]byte(o.stdout), &raw); err != nil || len(raw) == 0 {
		t.Fatalf("%v: %q", err, o.stdout)
	}
	for _, key := range []string{"name", "version", "description", "installs"} {
		if _, ok := raw[0][key]; !ok {
			t.Errorf("missing %q in %v", key, raw[0])
		}
	}
	if len(raw[0]) != 4 || len(raw[0]["installs"].([]any)) != 4 {
		t.Errorf("shape changed: %v", raw[0])
	}
}

func TestSkillsFromTheHomeDirectoryDoNotListUserInstallsTwice(t *testing.T) {
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	if o := invokeSkills(t, home, home, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	var listed []listedSkill
	o := invokeSkills(t, home, home, "skills", "list", "-o", "json")
	if err := json.Unmarshal([]byte(o.stdout), &listed); err != nil || len(listed) == 0 {
		t.Fatalf("%v: %q", err, o.stdout)
	}
	if len(listed[0].Installs) != 2 {
		t.Fatalf("installs: %+v", listed[0].Installs)
	}
	for _, i := range listed[0].Installs {
		if i.Scope != "user" {
			t.Errorf("scope %q, want user: %+v", i.Scope, i)
		}
	}
}

func TestSkillsProjectScopeAtHomeIsExit2(t *testing.T) {
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	for _, args := range [][]string{
		{"skills", "install", "--scope", "project"},
		{"skills", "update", "--scope", "project"},
		{"skills", "path", "wink-cli", "--scope", "project"},
	} {
		o := invokeSkills(t, home, home, args...)
		if o.code != 2 || !strings.Contains(o.stderr, "home directory") {
			t.Errorf("%v: %d: %s", args, o.code, o.stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills")); err == nil {
		t.Error("nothing should have been written")
	}
}

func TestSkillsPathSkipsADirectoryWinkDidNotWrite(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".claude", "skills", "wink-cli") // hand-made, no manifest
	if err := os.Symlink(cwd, filepath.Join(mustMkdir(t, home, ".agents", "skills"), "wink-cli")); err != nil {
		t.Fatal(err)
	}
	o := invokeSkills(t, home, cwd, "skills", "path", "wink-cli")
	if o.code != 5 || strings.Contains(o.stdout, "wink-cli") {
		t.Errorf("foreign dirs must not count: %d: %q %s", o.code, o.stdout, o.stderr)
	}
}

func TestSkillsPathStillPrintsAnEditedManagedInstall(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	dest := filepath.Join(home, ".claude", "skills", "wink-cli")
	if err := os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("mine\n"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := invokeSkills(t, home, cwd, "skills", "path", "wink-cli")
	var dirs []string
	if err := json.Unmarshal([]byte(o.stdout), &dirs); err != nil || o.code != 0 || len(dirs) != 1 || dirs[0] != dest {
		t.Errorf("%d %v: %q %s", o.code, err, o.stdout, o.stderr)
	}
}

// unreadableManifestFixture installs the skill for claude and codex at user scope, then makes the
// claude manifest unreadable so that inspecting that one destination fails.
func unreadableManifestFixture(t *testing.T) (home, cwd, brokenDest, healthyDest string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file permissions are not enforced here")
	}
	home, cwd = t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	if o := invokeSkills(t, home, cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	brokenDest = filepath.Join(home, ".claude", "skills", "wink-cli")
	manifest := filepath.Join(brokenDest, skillkit.ManifestFile)
	if err := os.Chmod(manifest, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(manifest, 0o644) }) //nolint:gosec // test file modes
	return home, cwd, brokenDest, filepath.Join(home, ".agents", "skills", "wink-cli")
}

func TestSkillsListReportsAFailedDestinationAndCarriesOn(t *testing.T) {
	home, cwd, broken, healthy := unreadableManifestFixture(t)
	o := invokeSkills(t, home, cwd, "skills", "list")
	var listed []listedSkill
	if err := json.Unmarshal([]byte(o.stdout), &listed); err != nil {
		t.Fatalf("%v: %q (stderr %s)", err, o.stdout, o.stderr)
	}
	got := map[string]listedInstall{}
	for _, i := range listed[0].Installs {
		got[i.Dest] = i
	}
	if o.code != 1 || len(listed[0].Installs) != 4 {
		t.Fatalf("%d %+v %s", o.code, listed, o.stderr)
	}
	if got[broken].State != "failed" || got[broken].Reason == "" || got[healthy].State != "current" || got[healthy].Reason != "" {
		t.Errorf("installs: %+v", got)
	}
}

func TestSkillsListTableShowsTheReasonOfAFailedDestination(t *testing.T) {
	home, cwd, broken, healthy := unreadableManifestFixture(t)
	for _, format := range []string{"table", "text"} {
		o := invokeSkills(t, home, cwd, "skills", "list", "-o", format)
		if o.code != 1 || !strings.Contains(o.stdout, broken) || !strings.Contains(o.stdout, "failed") ||
			!strings.Contains(o.stdout, "permission denied") || !strings.Contains(o.stdout, healthy) {
			t.Errorf("%s: %d %q %s", format, o.code, o.stdout, o.stderr)
		}
	}
}

func TestSkillsPathWarnsAboutAFailedDestinationAndPrintsTheRest(t *testing.T) {
	home, cwd, broken, healthy := unreadableManifestFixture(t)
	o := invokeSkills(t, home, cwd, "skills", "path", "wink-cli")
	var dirs []string
	if err := json.Unmarshal([]byte(o.stdout), &dirs); err != nil {
		t.Fatalf("%v: %q (stderr %s)", err, o.stdout, o.stderr)
	}
	if o.code != 1 || len(dirs) != 1 || dirs[0] != healthy {
		t.Errorf("%d %v %s", o.code, dirs, o.stderr)
	}
	if !strings.Contains(o.stderr, broken) || !strings.Contains(o.stderr, "permission denied") {
		t.Errorf("stderr lacks the warning: %q", o.stderr)
	}
}
