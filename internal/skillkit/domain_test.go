package skillkit

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/skills"
)

func domainFixture() Skill {
	md := "---\nname: wink-cli-demo\n---\n\nThe `wink-cli` skill applies first.\n\nRun with --dry-run first.\n"
	return Skill{
		Name:        "wink-cli-demo",
		Description: "Use when the customer wants a demo. Not for wink-cli-other jobs.",
		Files:       []File{{Path: "SKILL.md", Data: []byte(md)}},
	}
}

func TestValidateDomainSkill(t *testing.T) {
	withMD := func(s Skill, md string) Skill {
		s.Files = []File{{Path: "SKILL.md", Data: []byte(md)}}
		return s
	}
	cases := []struct {
		name string
		edit func(Skill) Skill
		want string // empty: valid
	}{
		{"valid", func(s Skill) Skill { return s }, ""},
		{"name prefix", func(s Skill) Skill { s.Name = "other-demo"; return s }, "name must start with"},
		{"use when", func(s Skill) Skill {
			s.Description = "When the customer wants a demo. Not for wink-cli-other jobs."
			return s
		}, "must start with \"Use when\""},
		{"not for", func(s Skill) Skill { s.Description = "Use when the customer wants a demo."; return s }, "sentence starting with \"Not for\""},
		{"core mention", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\nRun with --dry-run first.\n")
		}, "must mention `wink-cli`"},
		{"core mention only in heading", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\n# wink-cli-demo\n\nRun with --dry-run first.\n")
		}, "must mention `wink-cli`"},
		{"core mention only after the first paragraph", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\n# wink-cli-demo\n\nRun with --dry-run first.\n\nThe `wink-cli` skill applies first.\n")
		}, "first paragraph"},
		{"comment in a fence is not a heading", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\n# wink-cli-demo\n\nThe `wink-cli` skill applies first.\n\n```bash\n# comment\n```\n\nRun with --dry-run first.\n")
		}, ""},
		{"dry run", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\nThe `wink-cli` skill applies first.\n")
		}, "must mention --dry-run"},
		{"too long", func(s Skill) Skill {
			return withMD(s, "---\nname: wink-cli-demo\n---\n`wink-cli` --dry-run\n"+strings.Repeat("line\n", 130))
		}, "at most 130 lines"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := ValidateDomainSkill(c.edit(domainFixture()))
			if c.want == "" {
				if len(errs) != 0 {
					t.Fatalf("want no errors, got %v", errs)
				}
				return
			}
			if len(errs) != 1 || !strings.Contains(errs[0].Error(), c.want) {
				t.Fatalf("want exactly one error containing %q, got %v", c.want, errs)
			}
		})
	}
}

func TestValidateDomainSkillIgnoresMentionsInFrontmatter(t *testing.T) {
	s := domainFixture()
	s.Files = []File{{Path: "SKILL.md", Data: []byte("---\nname: wink-cli-demo\ndescription: `wink-cli` --dry-run\n---\nbody\n")}}
	if errs := ValidateDomainSkill(s); len(errs) != 2 {
		t.Fatalf("want the two body-mention errors, got %v", errs)
	}
}

func TestBundledDomainSkillsFollowTheRules(t *testing.T) {
	all, err := Bundled(skills.FS)
	if err != nil {
		t.Fatalf("Bundled: %v", err)
	}
	for _, s := range all {
		if s.Name == coreSkillName {
			continue
		}
		for _, e := range ValidateDomainSkill(s) {
			t.Errorf("%s: %v", s.Name, e)
		}
	}
}
