package skillkit

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func installSkill() Skill {
	return Skill{Name: "wink-cli", Version: "1.0.0", Files: []File{
		{Path: "SKILL.md", Data: []byte("# skill\n")},
		{Path: "references/a.md", Data: []byte("ref a\n")},
	}}
}

func mustInstall(t *testing.T, dest string, s Skill, force bool) Outcome {
	t.Helper()
	out, err := Install(dest, s, "v1", force)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	return out
}

func TestInstallWritesFilesAndManifest(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "a", "wink-cli")
	s := installSkill()
	out := mustInstall(t, dest, s, false)
	if out.Result != "written" || out.Dest != dest {
		t.Fatalf("outcome = %+v", out)
	}
	for _, f := range s.Files {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(f.Path))) //nolint:gosec // a path in a test temp dir
		if err != nil || string(got) != string(f.Data) {
			t.Fatalf("file %s: %q %v", f.Path, got, err)
		}
		if runtime.GOOS != "windows" {
			info, _ := os.Stat(filepath.Join(dest, filepath.FromSlash(f.Path)))
			if info.Mode().Perm() != 0o644 {
				t.Errorf("%s mode = %v", f.Path, info.Mode().Perm())
			}
		}
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(dest)
		if info.Mode().Perm() != 0o755 {
			t.Errorf("dest mode = %v", info.Mode().Perm())
		}
	}
	m, ok, err := readManifest(dest)
	if err != nil || !ok {
		t.Fatalf("manifest: %v %v", ok, err)
	}
	if m.Name != "wink-cli" || m.SkillVersion != "1.0.0" || m.CLIVersion != "v1" || m.Schema != manifestSchema {
		t.Errorf("manifest = %+v", m)
	}
	for p, h := range s.Hashes() {
		if m.Files[p] != h {
			t.Errorf("hash %s mismatch", p)
		}
	}
	if st, _ := Inspect(dest, s); st != StateCurrent {
		t.Errorf("state = %s", st)
	}
}

func TestInstallIsANoOpWhenCurrent(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	s := installSkill()
	mustInstall(t, dest, s, false)
	p := filepath.Join(dest, "SKILL.md")
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	out := mustInstall(t, dest, s, false)
	if out.Result != "unchanged" {
		t.Fatalf("result = %s", out.Result)
	}
	info, _ := os.Stat(p)
	if !info.ModTime().Equal(old) {
		t.Errorf("mtime changed: %v", info.ModTime())
	}
}

func TestInstallOverwritesAnOutdatedSkill(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	mustInstall(t, dest, installSkill(), false)
	next := installSkill()
	next.Version = "2.0.0"
	next.Files[0].Data = []byte("# new\n")
	out := mustInstall(t, dest, next, false)
	if out.Result != "written" {
		t.Fatalf("result = %s", out.Result)
	}
	got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")) //nolint:gosec // a path in a test temp dir
	if string(got) != "# new\n" {
		t.Errorf("content = %q", got)
	}
}

func TestInstallRefusesAnEditedSkill(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	s := installSkill()
	mustInstall(t, dest, s, false)
	p := filepath.Join(dest, "SKILL.md")
	if err := os.WriteFile(p, []byte("mine"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	out := mustInstall(t, dest, s, false)
	if out.Result != "refused" || out.Reason == "" || !strings.Contains(out.Reason, dest) {
		t.Fatalf("outcome = %+v", out)
	}
	if got, _ := os.ReadFile(p); string(got) != "mine" { //nolint:gosec // a path in a test temp dir
		t.Errorf("edit lost: %q", got)
	}
}

func TestInstallRefusesAnExtraFile(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	s := installSkill()
	mustInstall(t, dest, s, false)
	extra := filepath.Join(dest, "notes.md")
	if err := os.WriteFile(extra, []byte("x"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	if out := mustInstall(t, dest, s, false); out.Result != "refused" {
		t.Fatalf("result = %s", out.Result)
	}
	if _, err := os.Stat(extra); err != nil {
		t.Errorf("extra file removed: %v", err)
	}
}

func TestForceReplacesAModifiedSkill(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	s := installSkill()
	mustInstall(t, dest, s, false)
	_ = os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("mine"), 0o644) //nolint:gosec // test file modes
	_ = os.WriteFile(filepath.Join(dest, "notes.md"), []byte("x"), 0o644)    //nolint:gosec // test file modes
	if out := mustInstall(t, dest, s, true); out.Result != "written" {
		t.Fatalf("result = %s", out.Result)
	}
	if st, _ := Inspect(dest, s); st != StateCurrent {
		t.Errorf("state = %s", st)
	}
	if _, err := os.Stat(filepath.Join(dest, "notes.md")); err == nil {
		t.Error("extra file survived force")
	}
}

func TestForceNeverFollowsASymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on windows")
	}
	root := t.TempDir()
	target := filepath.Join(root, "elsewhere")
	if err := os.MkdirAll(target, 0o755); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	keep := filepath.Join(target, "keep.txt")
	_ = os.WriteFile(keep, []byte("keep"), 0o644) //nolint:gosec // test file modes
	dest := filepath.Join(root, "skills", "wink-cli")
	_ = os.MkdirAll(filepath.Dir(dest), 0o755) //nolint:gosec // test file modes
	if err := os.Symlink(target, dest); err != nil {
		t.Fatal(err)
	}
	out := mustInstall(t, dest, installSkill(), true)
	if out.Result != "refused" {
		t.Fatalf("result = %s", out.Result)
	}
	if !strings.Contains(out.Reason, "is a symlink") || !strings.Contains(out.Reason, "--force does not either") {
		t.Errorf("reason = %q", out.Reason)
	}
	if got, _ := os.ReadFile(keep); string(got) != "keep" { //nolint:gosec // a path in a test temp dir
		t.Errorf("target touched")
	}
	if entries, _ := os.ReadDir(target); len(entries) != 1 {
		t.Errorf("target has %d entries", len(entries))
	}
	if info, _ := os.Lstat(dest); info.Mode()&os.ModeSymlink == 0 {
		t.Error("symlink replaced")
	}
}

func TestInstallAFileInTheWayIsRefused(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	_ = os.WriteFile(dest, []byte("file"), 0o644) //nolint:gosec // test file modes
	for _, force := range []bool{false, true} {
		if out := mustInstall(t, dest, installSkill(), force); out.Result != "refused" {
			t.Fatalf("force=%v result = %s", force, out.Result)
		} else if !strings.Contains(out.Reason, "is a file") || strings.Contains(out.Reason, "symlink") {
			t.Errorf("force=%v reason = %q", force, out.Reason)
		}
	}
	if got, _ := os.ReadFile(dest); string(got) != "file" { //nolint:gosec // a path in a test temp dir
		t.Errorf("file changed: %q", got)
	}
}

func TestInstallManifestPathIsADirectoryIsRefused(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "wink-cli")
	if err := os.MkdirAll(filepath.Join(dest, ManifestFile), 0o755); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	out, err := Install(dest, installSkill(), "v1", false)
	if err == nil {
		t.Fatalf("an I/O error must be returned, not refused: out=%+v", out)
	}
}

func TestInstallRefusesAnInstallFromANewerWink(t *testing.T) {
	s := installSkill()
	dest := filepath.Join(t.TempDir(), "wink-cli")
	writeInstall(t, dest, s, Manifest{Schema: 2, Name: s.Name, SkillVersion: s.Version, CLIVersion: "v9", Files: s.Hashes()})
	out := mustInstall(t, dest, s, false)
	if out.Result != "refused" || !strings.Contains(out.Reason, "newer wink") || !strings.Contains(out.Reason, "upgrade wink") {
		t.Errorf("%+v", out)
	}
	if strings.Contains(out.Reason, "--force") {
		t.Errorf("the reason must not point at --force: %q", out.Reason)
	}
	if out := mustInstall(t, dest, s, true); out.Result != "written" {
		t.Errorf("--force should still replace it: %+v", out)
	}
}

func TestInstallRefusesANewerManifestWithAnUndecodableShape(t *testing.T) {
	s := installSkill()
	dest := filepath.Join(t.TempDir(), "wink-cli")
	writeInstall(t, dest, s, Manifest{Schema: 1, Name: s.Name, Files: s.Hashes()})
	if err := os.WriteFile(filepath.Join(dest, ManifestFile), []byte(`{"schema":2,"name":"wink-cli","files":["a"]}`), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	if st, err := Inspect(dest, s); err != nil || st != StateModified {
		t.Fatalf("state %q, err %v", st, err)
	}
	out := mustInstall(t, dest, s, false)
	if out.Result != "refused" || !strings.Contains(out.Reason, "upgrade wink") || strings.Contains(out.Reason, "--force") {
		t.Errorf("%+v", out)
	}
	if out := mustInstall(t, dest, s, true); out.Result != "written" {
		t.Errorf("--force should still replace it: %+v", out)
	}
}

func TestInstallInAReadOnlyParentLeavesTheOldSkill(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a non-root unix user")
	}
	parent := filepath.Join(t.TempDir(), "skills")
	dest := filepath.Join(parent, "wink-cli")
	mustInstall(t, dest, installSkill(), false)
	if err := os.Chmod(parent, 0o555); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) }) //nolint:gosec // test file modes
	next := installSkill()
	next.Files[0].Data = []byte("# new\n")
	if _, err := Install(dest, next, "v1", false); err == nil {
		t.Fatal("expected an error")
	}
	_ = os.Chmod(parent, 0o755)                                                             //nolint:gosec // test file modes
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); string(got) != "# skill\n" { //nolint:gosec // a path in a test temp dir
		t.Errorf("old skill damaged: %q", got)
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 {
		t.Errorf("leftovers in parent: %v", entries)
	}
}

func TestInstallFailedSwapRestoresTheOldSkill(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "skills")
	dest := filepath.Join(parent, "wink-cli")
	mustInstall(t, dest, installSkill(), false)

	calls := 0
	orig := rename
	rename = func(from, to string) error {
		calls++
		if calls == 2 { // the old copy is already aside; fail moving the new one in
			return errors.New("injected rename failure")
		}
		return orig(from, to)
	}
	t.Cleanup(func() { rename = orig })

	next := installSkill()
	next.Files[0].Data = []byte("# new\n")
	if _, err := Install(dest, next, "v1", false); err == nil {
		t.Fatal("expected an error")
	}
	if calls < 3 {
		t.Fatalf("restore did not run, rename calls = %d", calls)
	}
	for _, f := range installSkill().Files {
		got, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(f.Path))) //nolint:gosec // a path in a test temp dir
		if err != nil || string(got) != string(f.Data) {
			t.Errorf("%s not restored: %q %v", f.Path, got, err)
		}
	}
	if st, _ := Inspect(dest, installSkill()); st != StateCurrent {
		t.Errorf("state = %s", st)
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 1 {
		t.Errorf("leftovers in parent: %v", entries)
	}
}

// newerSkillInstall writes an install whose manifest records skillVersion, with files that differ from the bundle.
func newerSkillInstall(t *testing.T, skillVersion string) (string, Skill) {
	t.Helper()
	bundled := installSkill()
	bundled.Version = "1.0.1"
	installed := installSkill()
	installed.Version = skillVersion
	installed.Files[0].Data = []byte("# other release\n")
	dest := filepath.Join(t.TempDir(), "wink-cli")
	writeInstall(t, dest, installed, Manifest{Schema: 1, Name: installed.Name, SkillVersion: skillVersion, CLIVersion: "v9", Files: installed.Hashes()})
	return dest, bundled
}

func TestInstallRefusesASkillInstalledByANewerSkillVersion(t *testing.T) {
	dest, s := newerSkillInstall(t, "9.0.0")
	if st, err := Inspect(dest, s); err != nil || st != StateModified {
		t.Fatalf("state %q, err %v", st, err)
	}
	out := mustInstall(t, dest, s, false)
	if out.Result != "refused" || !strings.Contains(out.Reason, "newer wink") || !strings.Contains(out.Reason, "upgrade wink") || strings.Contains(out.Reason, "--force") {
		t.Errorf("%+v", out)
	}
	if out := mustInstall(t, dest, s, true); out.Result != "written" {
		t.Errorf("--force should replace it: %+v", out)
	}
}

func TestInstallUpdatesAnEqualOrLowerOrUnparsableSkillVersion(t *testing.T) {
	for _, v := range []string{"1.0.1", "1.0.0", "0.9.9", "1.0", "garbage", "", "2.0.0-beta"} {
		dest, s := newerSkillInstall(t, v)
		if st, err := Inspect(dest, s); err != nil || st != StateOutdated {
			t.Errorf("%q: state %q, err %v", v, st, err)
		}
		if out := mustInstall(t, dest, s, false); out.Result != "written" {
			t.Errorf("%q: %+v", v, out)
		}
	}
}

func TestInstallComparesSkillVersionsNumerically(t *testing.T) {
	dest, s := newerSkillInstall(t, "1.10.0")
	s.Version = "1.9.0"
	if out := mustInstall(t, dest, s, false); out.Result != "refused" {
		t.Errorf("1.10.0 is newer than 1.9.0: %+v", out)
	}
}
