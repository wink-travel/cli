package skillkit

import (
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
