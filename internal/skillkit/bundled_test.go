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

// A request about notifications must find its commands in the settings skill, with every removal previewed.
func TestSettingsSkillCoversNotifications(t *testing.T) {
	settings := skillNamed(t, "wink-cli-settings")
	md, ok := fileOf(settings, "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	text := string(md)
	for _, want := range []string{
		"wink settings notification list", "wink user notification list-all-notifications", "notification remove",
		`.group == "user"`, // the destructive commands the skill lists include the user group
	} {
		if !strings.Contains(text, want) {
			t.Errorf("wink-cli-settings SKILL.md does not contain %q", want)
		}
	}
	var settingsPreview, userPreview, caveat bool
	for _, line := range strings.Split(text, "\n") {
		settingsPreview = settingsPreview || strings.Contains(line, "settings notification remove") && strings.Contains(line, "--dry-run")
		userPreview = userPreview || strings.Contains(line, "user notification") && strings.Contains(line, "--dry-run")
		caveat = caveat || strings.Contains(line, "markedAsRemoved") && strings.Contains(line, "not documented")
		if strings.Contains(line, "user notification") && strings.Contains(line, "--account") &&
			!strings.Contains(line, "takes no account") && !strings.Contains(line, "is refused") {
			t.Errorf("a line suggests --account for user notification: %q", line)
		}
	}
	if !settingsPreview || !userPreview {
		t.Errorf("both removals need a --dry-run preview in SKILL.md: settings %v, user %v", settingsPreview, userPreview)
	}
	if !caveat {
		t.Error("SKILL.md does not say that the meaning of markedAsRemoved is not documented")
	}
	if n := strings.Count(text, "\n"); n > 130 {
		t.Errorf("SKILL.md has %d lines, want at most 130", n)
	}
	if !strings.Contains(text, "and the notifications of the signed-in user") {
		t.Error("the introduction does not say that the skill covers the signed-in user's notifications")
	}
	description := settings.Description
	if n := strings.Count(description, `" or "`); n > 1 {
		t.Errorf("the description chains quoted phrases with %d bare \"or\": use commas and one \"or\"", n)
	}
	examples, ok := fileOf(settings, "references/worked-examples.md")
	if !ok {
		t.Fatal("worked-examples.md is not bundled")
	}
	if strings.Contains(string(examples), "All commands need an account in force") {
		t.Error("worked-examples.md says every command needs an account, but user notification takes none")
	}
	for _, want := range []string{"## 4.", "wink user notification remove <message> --dry-run", "wink user notification list-all-notifications --jq '.[] | {id, name, createdDate, markedAsRemoved}'"} {
		if !strings.Contains(string(examples), want) {
			t.Errorf("worked-examples.md does not contain %q", want)
		}
	}
}

// An agent that finds wink missing should offer Homebrew first, where brew exists, and still ask before installing.
func TestCoreSkillOffersHomebrew(t *testing.T) {
	md, ok := fileOf(coreSkill(t), "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	text := string(md)
	for _, want := range []string{"brew install wink-travel/tap/wink-cli", "brew update && brew upgrade wink-cli", "do not install without asking"} {
		if !strings.Contains(text, want) {
			t.Errorf("wink-cli SKILL.md does not contain %q", want)
		}
	}
	conditional := false
	for _, line := range strings.Split(text, "\n") {
		conditional = conditional || strings.Contains(line, "brew") && strings.Contains(line, "on the PATH")
	}
	if !conditional {
		t.Error("no line offers brew only when it is on the PATH")
	}
	if brew, goInstall := strings.Index(text, "brew install"), strings.Index(text, "go install"); brew < 0 || goInstall < 0 || brew > goInstall {
		t.Errorf("Homebrew should come before go install: brew at %d, go install at %d", brew, goInstall)
	}
}

// Each install bullet names its own command, so that the order of the lines in the block below cannot mislead.
func TestCoreSkillInstallBulletsNameTheirCommands(t *testing.T) {
	md, ok := fileOf(coreSkill(t), "SKILL.md")
	if !ok {
		t.Fatal("SKILL.md is not bundled")
	}
	var brewBullet, goBullet string
	for _, line := range strings.Split(string(md), "\n") {
		if !strings.HasPrefix(line, "- ") {
			continue
		}
		if strings.Contains(line, "brew") {
			brewBullet = line
		}
		if strings.Contains(line, "With Go") {
			goBullet = line
		}
	}
	for _, want := range []string{"`brew install wink-travel/tap/wink-cli`", "`brew update && brew upgrade wink-cli`", "on the PATH"} {
		if !strings.Contains(brewBullet, want) {
			t.Errorf("the Homebrew bullet does not contain %q: %q", want, brewBullet)
		}
	}
	if !strings.Contains(goBullet, "`go install` line") || strings.Contains(goBullet, "the command below") {
		t.Errorf("the Go bullet must name its line, not say \"the command below\": %q", goBullet)
	}
}
