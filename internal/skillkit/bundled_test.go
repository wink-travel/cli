package skillkit

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wink-travel/cli/skills"
)

func TestBundledReadsTheEmbeddedSkills(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	i := slices.IndexFunc(got, func(k Skill) bool { return k.Name == "wink-cli" })
	if i < 0 {
		t.Fatalf("want wink-cli among the skills, got %+v", got)
	}
	s := got[i]
	if s.Version == "" || s.Description == "" {
		t.Errorf("version/description empty: %+v", s)
	}
	var paths []string
	for _, f := range s.Files {
		paths = append(paths, f.Path)
	}
	if !slices.Contains(paths, "SKILL.md") {
		t.Errorf("SKILL.md missing from %v", paths)
	}
	if !slices.IsSorted(paths) {
		t.Errorf("files not sorted: %v", paths)
	}
}

func TestBundledSetIsExactlyTheSevenSkills(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var names []string
	for _, k := range got {
		names = append(names, k.Name)
	}
	slices.Sort(names)
	want := []string{"wink-cli", "wink-cli-analytics", "wink-cli-distribution", "wink-cli-property", "wink-cli-rates", "wink-cli-reservations", "wink-cli-settings"}
	if !slices.Equal(names, want) {
		t.Errorf("bundled skills = %v, want %v", names, want)
	}
}

func TestCoreSkillRoutesToEveryDomainSkill(t *testing.T) {
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	var core string
	for _, k := range got {
		if k.Name == "wink-cli" {
			for _, f := range k.Files {
				if f.Path == "SKILL.md" {
					core = string(f.Data)
				}
			}
		}
	}
	for _, k := range got {
		if k.Name != "wink-cli" && !strings.Contains(core, k.Name) {
			t.Errorf("wink-cli SKILL.md does not name %s", k.Name)
		}
	}
}

func TestBundledRejectsAnInvalidSkill(t *testing.T) {
	fsys := fstest.MapFS{
		"Bad_Skill/SKILL.md": {Data: []byte("---\nname: Bad_Skill\ndescription: x\n---\nbody\n")},
	}
	_, err := Bundled(fsys)
	if err == nil || !strings.Contains(err.Error(), "Bad_Skill") {
		t.Fatalf("want error naming Bad_Skill, got %v", err)
	}
}

func TestHashesAreStable(t *testing.T) {
	s := Skill{Name: "x", Files: []File{{Path: "SKILL.md", Data: []byte("abc")}}}
	h := s.Hashes()
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if len(h) != 1 || h["SKILL.md"] != want {
		t.Fatalf("got %v", h)
	}
}

// coreSkill returns the bundled wink-cli skill.
func coreSkill(t *testing.T) Skill {
	t.Helper()
	return skillNamed(t, "wink-cli")
}

// skillNamed returns a bundled skill.
func skillNamed(t *testing.T, name string) Skill {
	t.Helper()
	got, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	i := slices.IndexFunc(got, func(k Skill) bool { return k.Name == name })
	if i < 0 {
		t.Fatalf("%s is not bundled", name)
	}
	return got[i]
}

func fileOf(s Skill, path string) ([]byte, bool) {
	i := slices.IndexFunc(s.Files, func(f File) bool { return f.Path == path })
	if i < 0 {
		return nil, false
	}
	return s.Files[i].Data, true
}

func TestCoreSkillBundlesTheMigrationReference(t *testing.T) {
	core := coreSkill(t)
	if _, ok := fileOf(core, "references/mcp-migration.md"); !ok {
		t.Fatal("references/mcp-migration.md is not bundled; run make generate")
	}
	md, _ := fileOf(core, "SKILL.md")
	for _, want := range []string{"](references/mcp-migration.md)", "--mcp-tool"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("wink-cli SKILL.md does not contain %q", want)
		}
	}
}

func TestMigrationReferenceMatchesTheDocument(t *testing.T) {
	ref, ok := fileOf(coreSkill(t), "references/mcp-migration.md")
	if !ok {
		t.Fatal("references/mcp-migration.md is not bundled; run make generate")
	}
	doc, err := os.ReadFile("../../docs/mcp-migration.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(ref) != string(doc) {
		t.Error("the skill's mcp-migration.md differs from docs/mcp-migration.md: run make generate")
	}
}

// A request about notifications must find its commands in the settings skill, with the removal previewed.
func TestSettingsSkillCoversNotifications(t *testing.T) {
	settings := skillNamed(t, "wink-cli-settings")
	md, _ := fileOf(settings, "SKILL.md")
	text := string(md)
	for _, want := range []string{"wink settings notification list", "wink user notification list-all-notifications", "notification remove", "--dry-run"} {
		if !strings.Contains(text, want) {
			t.Errorf("wink-cli-settings SKILL.md does not contain %q", want)
		}
	}
	previewed := false
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "notification remove") && strings.Contains(line, "--dry-run") {
			previewed = true
		}
		if strings.Contains(line, "user notification") && strings.Contains(line, "--account") && !strings.Contains(line, "no account") && !strings.Contains(line, "not ") {
			t.Errorf("a line suggests --account for user notification: %q", line)
		}
	}
	if !previewed {
		t.Error("no line previews notification remove with --dry-run")
	}
	if n := strings.Count(text, "\n"); n > 130 {
		t.Errorf("SKILL.md has %d lines, want at most 130", n)
	}
	examples, _ := fileOf(settings, "references/worked-examples.md")
	if !strings.Contains(string(examples), "## 4.") {
		t.Error("worked-examples.md has no example 4")
	}
}
