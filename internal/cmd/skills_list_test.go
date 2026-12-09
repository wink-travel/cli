package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type listedInstall struct {
	Client, Scope, Dest, State string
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
	if o := invokeSkills(t, home, "", cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	edited := filepath.Join(home, ".codex", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(edited, []byte("mine\n"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := invokeSkills(t, home, "", cwd, "skills", "list")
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
	o := invokeSkills(t, "", "", t.TempDir(), "skills", "list")
	if o.code != 2 || !strings.Contains(o.stderr, "HOME is not set") {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathPrintsInstalledDirs(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	if o := invokeSkills(t, home, "", cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	o := invokeSkills(t, home, "", cwd, "skills", "path", "wink-cli")
	var dirs []string
	if err := json.Unmarshal([]byte(o.stdout), &dirs); err != nil || o.code != 0 {
		t.Fatalf("%d %v: %q %s", o.code, err, o.stdout, o.stderr)
	}
	if len(dirs) != 1 || dirs[0] != filepath.Join(home, ".claude", "skills", "wink-cli") {
		t.Errorf("dirs: %v", dirs)
	}
	o = invokeSkills(t, home, "", cwd, "skills", "path", "wink-cli", "--scope", "project")
	if o.code != 5 {
		t.Errorf("project scope has nothing installed: %d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathNotInstalledIsExit5(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), "", t.TempDir(), "skills", "path", "wink-cli")
	if o.code != 5 {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsPathUnknownSkillIsExit2(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), "", t.TempDir(), "skills", "path", "nope")
	if o.code != 2 {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
	o = invokeSkills(t, t.TempDir(), "", t.TempDir(), "skills", "path")
	if o.code != 2 {
		t.Errorf("no name: %d: %s", o.code, o.stderr)
	}
}
