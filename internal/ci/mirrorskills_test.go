package ci

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mirrorRun is a copy of the CLI repository (two skills and files that are not skills) and a wink-skills checkout.
type mirrorRun struct {
	t      *testing.T
	source string
	target string
}

func newMirror(t *testing.T) mirrorRun {
	t.Helper()
	root := t.TempDir()
	m := mirrorRun{t: t, source: filepath.Join(root, "cli"), target: filepath.Join(root, "wink-skills")}
	for path, content := range map[string]string{
		"skills/wink-cli/SKILL.md":                  "---\nname: wink-cli\nmetadata:\n  version: \"1.0.0\"\n---\n\n# wink-cli\n",
		"skills/wink-cli/references/auth.md":        "# Signing in\n",
		"skills/wink-cli-rates/SKILL.md":            "---\nname: wink-cli-rates\n---\n\n# rates\n",
		"skills/wink-cli-rates/references/extra.md": "# Extra\n",
		"skills/evals/wink-cli.json":                "{}\n",
		"skills/embed.go":                           "package skills\n",
		"README.md":                                 "not mirrored\n",
	} {
		mustWrite(t, filepath.Join(m.source, path), content, 0o600)
	}
	for path, content := range map[string]string{
		"package.json":                       "{}\n",
		"README.md":                          "# Wink Skills\n\n## Skills\n\ntable\n\n## Install\n\ntext\n",
		".prettierignore":                    "LICENSE\nnode_modules\n",
		"skills/wink-hotel-booking/SKILL.md": "---\nname: wink-hotel-booking\n---\n",
	} {
		mustWrite(t, filepath.Join(m.target, path), content, 0o600)
	}
	gitRepo{t: t, dir: m.source}.git("init", "-q", "-b", "master")
	gitRepo{t: t, dir: m.source}.git("add", "-A")
	gitRepo{t: t, dir: m.source}.git("commit", "-q", "-m", "init")
	return m
}

func (m mirrorRun) run(args ...string) (string, error) {
	m.t.Helper()
	return command(m.source, isolatedGit, repoPath(m.t, "scripts", "mirror-skills.sh"), append([]string{m.target}, args...)...)
}

func (m mirrorRun) mustRun(args ...string) string {
	m.t.Helper()
	out, err := m.run(args...)
	if err != nil {
		m.t.Fatalf("%v\n%s", err, out)
	}
	return out
}

func (m mirrorRun) read(base, path string) string {
	m.t.Helper()
	b, err := os.ReadFile(filepath.Join(base, path)) //nolint:gosec // paths under t.TempDir()
	if err != nil {
		m.t.Fatal(err)
	}
	return string(b)
}

func (m mirrorRun) exists(path string) bool {
	_, err := os.Stat(filepath.Join(m.target, path))
	return err == nil
}

func (m mirrorRun) commit() string {
	m.t.Helper()
	out, err := command(m.source, isolatedGit, "git", "rev-parse", "HEAD")
	if err != nil {
		m.t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

func TestMirrorSkillsWritesOnlyTheCLISkillsWithAHeader(t *testing.T) {
	m := newMirror(t)
	m.mustRun("v1.2.3")
	header := "<!-- GENERATED from wink-travel/cli at " + m.commit() + " (v1.2.3). Do not edit here: change it in wink-travel/cli. -->"

	skill := m.read(m.target, "skills/wink-cli/SKILL.md")
	if !strings.HasPrefix(skill, "---\nname: wink-cli\n") {
		t.Errorf("the frontmatter must stay first:\n%s", skill)
	}
	if !strings.Contains(skill, "---\n\n"+header+"\n\n# wink-cli") {
		t.Errorf("the header must follow the frontmatter:\n%s", skill)
	}
	if got := m.read(m.target, "skills/wink-cli/references/auth.md"); !strings.HasPrefix(got, header+"\n\n# Signing in") {
		t.Errorf("a reference starts with the header:\n%s", got)
	}
	for _, path := range []string{"skills/evals/wink-cli.json", "skills/embed.go"} {
		if m.exists(path) {
			t.Errorf("%s is not a skill and must not be mirrored", path)
		}
	}
	if got := m.read(m.target, "skills/wink-hotel-booking/SKILL.md"); got != "---\nname: wink-hotel-booking\n---\n" {
		t.Errorf("a skill of wink-skills was touched:\n%s", got)
	}
}

func TestMirrorSkillsListsTheSkillsInTheReadmeAndIgnoresThemInPrettier(t *testing.T) {
	m := newMirror(t)
	m.mustRun()
	readme := m.read(m.target, "README.md")
	for _, want := range []string{"## CLI skills", "wink skills install", "[`wink-cli`](skills/wink-cli/)", "[`wink-cli-rates`](skills/wink-cli-rates/)"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README lacks %q:\n%s", want, readme)
		}
	}
	if strings.Index(readme, "## CLI skills") > strings.Index(readme, "## Install") || !strings.Contains(readme, "table\n") {
		t.Errorf("the block goes before Install and nothing else changes:\n%s", readme)
	}
	if got := m.read(m.target, ".prettierignore"); !strings.Contains(got, "skills/wink-cli-*/") || !strings.HasPrefix(got, "LICENSE\nnode_modules\n") {
		t.Errorf("prettierignore:\n%s", got)
	}
}

func TestMirrorSkillsIsIdempotent(t *testing.T) {
	m := newMirror(t)
	m.mustRun("v1")
	first := m.read(m.target, "README.md") + m.read(m.target, ".prettierignore") + m.read(m.target, ".mirror/wink-cli.sha256")
	m.mustRun("v1")
	if second := m.read(m.target, "README.md") + m.read(m.target, ".prettierignore") + m.read(m.target, ".mirror/wink-cli.sha256"); second != first {
		t.Errorf("a second run changed something:\n%s\n---\n%s", first, second)
	}
}

func TestMirrorSkillsReportsAHandEditAndLeavesIt(t *testing.T) {
	m := newMirror(t)
	m.mustRun("v1")
	mustWrite(t, filepath.Join(m.target, "skills/wink-cli-rates/SKILL.md"), "edited by hand\n", 0o600)
	mustWrite(t, filepath.Join(m.source, "skills/wink-cli/references/auth.md"), "# Signing in, new\n", 0o600)

	out, err := m.run("v2")
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("want exit status 3, got %v\n%s", err, out)
	}
	if !strings.Contains(out, "hand edit: skills/wink-cli-rates/SKILL.md") {
		t.Errorf("the hand edit must be named:\n%s", out)
	}
	if got := m.read(m.target, "skills/wink-cli-rates/SKILL.md"); got != "edited by hand\n" {
		t.Errorf("a hand edit was overwritten:\n%s", got)
	}
	if got := m.read(m.target, "skills/wink-cli/references/auth.md"); !strings.Contains(got, "Signing in, new") || !strings.Contains(got, "(v2)") {
		t.Errorf("the untouched files must still be updated:\n%s", got)
	}
	// Still reported on the next run: the manifest keeps the old hash.
	if out, err = m.run("v2"); err == nil || !strings.Contains(out, "hand edit: skills/wink-cli-rates/SKILL.md") {
		t.Errorf("the hand edit must stay reported:\n%v\n%s", err, out)
	}
}

func TestMirrorSkillsReportsFilesItDidNotWrite(t *testing.T) {
	m := newMirror(t)
	mustWrite(t, filepath.Join(m.target, "skills/wink-cli/SKILL.md"), "someone else\n", 0o600)
	mustWrite(t, filepath.Join(m.target, "skills/wink-cli-rates/notes.md"), "added by hand\n", 0o600)

	out, err := m.run()
	if err == nil {
		t.Fatalf("want exit status 3\n%s", out)
	}
	for _, want := range []string{"unmanaged: skills/wink-cli/SKILL.md", "unmanaged: skills/wink-cli-rates/notes.md"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if m.read(m.target, "skills/wink-cli/SKILL.md") != "someone else\n" || !m.exists("skills/wink-cli-rates/notes.md") {
		t.Error("files the mirror did not write must be left alone")
	}
}

func TestMirrorSkillsRemovesWhatTheSourceDroppedUnlessEdited(t *testing.T) {
	m := newMirror(t)
	m.mustRun("v1")
	if err := os.Remove(filepath.Join(m.source, "skills/wink-cli-rates/references/extra.md")); err != nil {
		t.Fatal(err)
	}
	m.mustRun("v2")
	if m.exists("skills/wink-cli-rates/references/extra.md") {
		t.Error("an untouched file the source dropped must be removed")
	}

	mustWrite(t, filepath.Join(m.target, "skills/wink-cli/references/auth.md"), "edited\n", 0o600)
	if err := os.Remove(filepath.Join(m.source, "skills/wink-cli/references/auth.md")); err != nil {
		t.Fatal(err)
	}
	if out, err := m.run("v3"); err == nil || !strings.Contains(out, "hand edit: skills/wink-cli/references/auth.md") {
		t.Errorf("an edited file the source dropped is reported:\n%v\n%s", err, out)
	}
	if !m.exists("skills/wink-cli/references/auth.md") {
		t.Error("an edited file must be kept")
	}
}

func TestMirrorSkillsRefusesWhatIsNotAWinkSkillsCheckout(t *testing.T) {
	m := newMirror(t)
	if err := os.Remove(filepath.Join(m.target, "package.json")); err != nil {
		t.Fatal(err)
	}
	if out, err := m.run(); err == nil || !strings.Contains(out, "is not a checkout of wink-skills") {
		t.Errorf("want a refusal:\n%v\n%s", err, out)
	}
	if m.exists("README.md") && strings.Contains(m.read(m.target, "README.md"), "CLI skills") {
		t.Error("nothing may be written to a directory that is not wink-skills")
	}
}
