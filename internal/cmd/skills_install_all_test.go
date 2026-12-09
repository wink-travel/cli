package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// These tests use the real bundle (no onlyCoreSkill): one install writes every bundled skill.
func TestInstallAllSevenIntoOneDestination(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	o := runSkills(t, home, cwd, "skills", "install", "--client", "claude")
	rows := rowsOf(t, o)
	if o.code != 0 || len(rows) != 7 {
		t.Fatalf("%d rows, code %d: %s", len(rows), o.code, o.stderr)
	}
	manifests, err := filepath.Glob(filepath.Join(home, ".claude", "skills", "wink-cli*", ".wink-skill.json"))
	if err != nil || len(manifests) != 7 {
		t.Errorf("manifests = %v, %v", manifests, err)
	}
}

func TestInstallAllSevenRefusesOnlyTheEditedSkill(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	if o := runSkills(t, home, cwd, "skills", "install", "--client", "claude"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	edited := filepath.Join(home, ".claude", "skills", "wink-cli-rates", "SKILL.md")
	if err := os.WriteFile(edited, []byte("mine"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := runSkills(t, home, cwd, "skills", "install", "--client", "claude")
	rows := rowsOf(t, o)
	if o.code != 2 || len(rows) != 7 {
		t.Fatalf("code %d, %d rows: %s", o.code, len(rows), o.stderr)
	}
	for _, r := range rows {
		if r.Skill == "wink-cli-rates" {
			if r.Result != "refused" {
				t.Errorf("rates: %+v", r)
			}
		} else if r.Result != "written" && r.Result != "unchanged" {
			t.Errorf("%s: %+v", r.Skill, r)
		}
	}
	if b, _ := os.ReadFile(edited); string(b) != "mine" { //nolint:gosec // test path
		t.Error("the edited file was overwritten")
	}
}
