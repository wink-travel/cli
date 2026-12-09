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
