package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type skillRow struct {
	Skill  string `json:"skill"`
	Client string `json:"client"`
	Scope  string `json:"scope"`
	Dest   string `json:"dest"`
	Result string `json:"result"`
	Reason string `json:"reason"`
}

// invokeSkills runs wink from cwd with the given HOME and CODEX_HOME.
func invokeSkills(t *testing.T, home, codexHome, cwd string, args ...string) outcome {
	t.Helper()
	t.Setenv("HOME", home)
	t.Chdir(cwd)
	values := map[string]string{"HOME": home, "CODEX_HOME": codexHome, "WINK_CONFIG_DIR": os.Getenv("WINK_CONFIG_DIR")}
	io, stdout, stderr := testIO(false)
	io.Getenv = func(k string) string { return values[k] }
	code := Execute(testInfo, args, io)
	return outcome{code, stdout.String(), stderr.String()}
}

func rowsOf(t *testing.T, o outcome) []skillRow {
	t.Helper()
	var rows []skillRow
	if err := json.Unmarshal([]byte(o.stdout), &rows); err != nil {
		t.Fatalf("stdout is not a JSON list: %v: %q", err, o.stdout)
	}
	return rows
}

func mustMkdir(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	return dir
}

func mustExist(t *testing.T, parts ...string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(parts...)); err != nil {
		t.Errorf("missing: %v", err)
	}
}

func TestSkillsInstallUserScopeBothClients(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	o := invokeSkills(t, home, "", cwd, "skills", "install")
	if o.code != 0 {
		t.Fatalf("%d: %s", o.code, o.stderr)
	}
	rows := rowsOf(t, o)
	if len(rows) != 2 || rows[0].Result != "written" || rows[1].Result != "written" || rows[0].Skill != "wink-cli" {
		t.Errorf("rows: %+v", rows)
	}
	for _, root := range []string{".claude", ".codex"} {
		mustExist(t, home, root, "skills", "wink-cli", "SKILL.md")
		mustExist(t, home, root, "skills", "wink-cli", ".wink-skill.json")
	}
}

func TestSkillsInstallSkipsAMissingClientHome(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, "", cwd, "skills", "install")
	if rows := rowsOf(t, o); o.code != 0 || len(rows) != 1 || rows[0].Client != "claude" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsInstallNothingToInstallIsExit2(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), "", t.TempDir(), "skills", "install")
	if o.code != 2 || !strings.Contains(o.stderr, "--client") {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsInstallWithoutHomeIsExit2(t *testing.T) {
	o := invokeSkills(t, "", "", t.TempDir(), "skills", "install", "--client", "claude")
	if o.code != 2 || !strings.Contains(o.stderr, "HOME is not set") {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
}

func TestSkillsInstallBadFlagValuesAreExit2(t *testing.T) {
	for _, args := range [][]string{{"--client", "vim"}, {"--scope", "galaxy"}} {
		o := invokeSkills(t, t.TempDir(), "", t.TempDir(), append([]string{"skills", "install"}, args...)...)
		if o.code != 2 {
			t.Errorf("%v: %d: %s", args, o.code, o.stderr)
		}
	}
}

func TestSkillsInstallProjectScopeUsesTheGitRoot(t *testing.T) {
	repo := t.TempDir()
	mustMkdir(t, repo, ".git")
	sub := mustMkdir(t, repo, "a", "b")
	o := invokeSkills(t, t.TempDir(), "", sub, "skills", "install", "--scope", "project", "--client", "all")
	if o.code != 0 {
		t.Fatalf("%d: %s", o.code, o.stderr)
	}
	mustExist(t, repo, ".claude", "skills", "wink-cli", "SKILL.md")
	mustExist(t, repo, ".agents", "skills", "wink-cli", "SKILL.md")
}

func TestSkillsInstallRefusesEditedSkillExit2AndKeepsOthers(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	mustMkdir(t, home, ".codex")
	if o := invokeSkills(t, home, "", cwd, "skills", "install"); o.code != 0 {
		t.Fatal(o.stderr)
	}
	claude := filepath.Join(home, ".claude", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(claude, []byte("mine"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(home, ".codex", "skills")); err != nil {
		t.Fatal(err)
	}
	o := invokeSkills(t, home, "", cwd, "skills", "install")
	rows := rowsOf(t, o)
	if o.code != 2 || len(rows) != 2 || rows[0].Result != "refused" || rows[0].Reason == "" || rows[1].Result != "written" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
	if got, _ := os.ReadFile(claude); string(got) != "mine" { //nolint:gosec // a path in a test temp dir
		t.Errorf("the edit was lost: %q", got)
	}
	mustExist(t, home, ".codex", "skills", "wink-cli", "SKILL.md")
}

func readOnlyDir(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory permissions are not enforced here")
	}
	if err := os.Chmod(dir, 0o555); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) }) //nolint:gosec // test file modes
}

func TestSkillsInstallReportsAFailedDestinationAndCarriesOn(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".codex")
	readOnlyDir(t, mustMkdir(t, home, ".claude", "skills"))
	o := invokeSkills(t, home, "", cwd, "skills", "install")
	rows := rowsOf(t, o)
	if o.code != 1 || len(rows) != 2 || rows[0].Result != "failed" || rows[0].Reason == "" || rows[1].Result != "written" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
	mustExist(t, home, ".codex", "skills", "wink-cli", "SKILL.md")
}

func TestSkillsInstallRejectsARelativeCodexHome(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, "rel/codex", cwd, "skills", "install")
	if o.code != 2 || !strings.Contains(o.stderr, "CODEX_HOME") {
		t.Errorf("%d %s", o.code, o.stderr)
	}
}

func TestSkillsInstallRejectsARelativeHome(t *testing.T) {
	cwd := t.TempDir()
	o := invokeSkills(t, ".", "", cwd, "skills", "install", "--scope", "user")
	if o.code != 2 || !strings.Contains(o.stderr, "HOME") {
		t.Errorf("%d %s", o.code, o.stderr)
	}
	if entries, _ := os.ReadDir(cwd); len(entries) != 0 {
		t.Errorf("wrote under the cwd: %v", entries)
	}
}

// The wink-cli skill tells agents to read .error.title and .error.detail from stderr.
func TestUsageErrorHasTheShapeTheSkillDocuments(t *testing.T) {
	o := invokeSkills(t, t.TempDir(), "", t.TempDir(), "skills", "install", "no-such-skill")
	var body struct {
		Error struct{ Title, Detail string } `json:"error"`
	}
	if err := json.Unmarshal([]byte(o.stderr), &body); err != nil {
		t.Fatalf("stderr is not JSON: %v: %q", err, o.stderr)
	}
	if o.code != 2 || body.Error.Title == "" || body.Error.Detail == "" {
		t.Errorf("%d %+v", o.code, body)
	}
}

func TestSkillsInstallIgnoresARepeatedName(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, "", cwd, "skills", "install", "wink-cli", "wink-cli")
	if rows := rowsOf(t, o); o.code != 0 || len(rows) != 1 {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
}

func TestSkillsInstallForce(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	mustMkdir(t, home, ".claude")
	invokeSkills(t, home, "", cwd, "skills", "install")
	claude := filepath.Join(home, ".claude", "skills", "wink-cli", "SKILL.md")
	if err := os.WriteFile(claude, []byte("mine"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	o := invokeSkills(t, home, "", cwd, "skills", "install", "--force")
	if rows := rowsOf(t, o); o.code != 0 || rows[0].Result != "written" {
		t.Errorf("%d %+v %s", o.code, rows, o.stderr)
	}
	if got, _ := os.ReadFile(claude); string(got) == "mine" { //nolint:gosec // a path in a test temp dir
		t.Error("--force kept the edit")
	}
}

func TestSkillsInstallUnknownNameWritesNothing(t *testing.T) {
	for _, name := range []string{"nope", "../x"} {
		home := t.TempDir()
		mustMkdir(t, home, ".claude")
		o := invokeSkills(t, home, "", t.TempDir(), "skills", "install", "wink-cli", name)
		if o.code != 2 || !strings.Contains(o.stderr, "wink-cli") {
			t.Errorf("%s: %d: %s", name, o.code, o.stderr)
		}
		if _, err := os.Stat(filepath.Join(home, ".claude", "skills")); err == nil {
			t.Errorf("%s: something was written", name)
		}
	}
}

func TestSkillsNeedNoLoginOrConfig(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("a: [unclosed\n\t- : :"), 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
	t.Setenv("WINK_CONFIG_DIR", dir)
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, "", t.TempDir(), "skills", "install")
	if o.code != 0 {
		t.Errorf("%d: %s", o.code, o.stderr)
	}
	mustExist(t, home, ".claude", "skills", "wink-cli", "SKILL.md")
}

func TestSkillsInstallHonoursTheOutputFormat(t *testing.T) {
	home := t.TempDir()
	mustMkdir(t, home, ".claude")
	o := invokeSkills(t, home, "", t.TempDir(), "skills", "install", "-o", "yaml")
	if o.code != 0 || !strings.Contains(o.stdout, "result: unchanged") && !strings.Contains(o.stdout, "result: written") || strings.HasPrefix(strings.TrimSpace(o.stdout), "[") {
		t.Errorf("%d: %s", o.code, o.stdout)
	}
}
