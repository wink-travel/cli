package skillkit

import (
	"strings"
	"testing"
)

const goodDoc = `---
name: wink-cli
description: Use the wink CLI.
license: Apache-2.0
compatibility: Needs wink on PATH.
metadata:
  version: 1.2.3
---

# Body
`

func TestParseFrontmatter(t *testing.T) {
	f, err := ParseFrontmatter([]byte(goodDoc))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.Name != "wink-cli" || f.Description != "Use the wink CLI." || f.License != "Apache-2.0" ||
		f.Compatibility != "Needs wink on PATH." || f.Version != "1.2.3" {
		t.Errorf("unexpected fields: %+v", f)
	}
	want := []string{"name", "description", "license", "compatibility", "metadata"}
	if strings.Join(f.Keys, ",") != strings.Join(want, ",") {
		t.Errorf("keys = %v, want %v", f.Keys, want)
	}
}

func TestParseFrontmatterErrors(t *testing.T) {
	for name, doc := range map[string]string{
		"no start":    "name: x\n---\n",
		"no end":      "---\nname: x\n",
		"invalid yml": "---\nname: [\n---\n",
		"not a map":   "---\n- a\n- b\n---\n",
	} {
		if _, err := ParseFrontmatter([]byte(doc)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func validFM() Frontmatter {
	return Frontmatter{
		Name: "wink-cli", Description: "d", License: "Apache-2.0", Compatibility: "c",
		Version: "1.0.0", Keys: []string{"name", "description", "license", "compatibility", "metadata"},
	}
}

func TestValidateFrontmatter(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	tests := []struct {
		name   string
		mutate func(*Frontmatter)
		folder string
		rule   string
	}{
		{"valid", func(*Frontmatter) {}, "wink-cli", ""},
		{"name differs from folder", func(*Frontmatter) {}, "other", "name must equal the folder"},
		{"bad name chars", func(f *Frontmatter) { f.Name = "Wink_CLI" }, "Wink_CLI", "name must match"},
		{"name too long", func(f *Frontmatter) { f.Name = long(65) }, long(65), "name must be at most 64"},
		{"empty description", func(f *Frontmatter) { f.Description = "" }, "wink-cli", "description must not be empty"},
		{"description too long", func(f *Frontmatter) { f.Description = long(1025) }, "wink-cli", "description must be at most 1024"},
		{"missing license", func(f *Frontmatter) { f.License = "" }, "wink-cli", "license must be Apache-2.0"},
		{"other license", func(f *Frontmatter) { f.License = "MIT" }, "wink-cli", "license must be Apache-2.0"},
		{"compatibility too long", func(f *Frontmatter) { f.Compatibility = long(501) }, "wink-cli", "compatibility must be at most 500"},
		{"missing version", func(f *Frontmatter) { f.Version = "" }, "wink-cli", "metadata.version is required"},
		{"unknown key", func(f *Frontmatter) { f.Keys = append(f.Keys, "foo") }, "wink-cli", "unknown key foo"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := validFM()
			tc.mutate(&f)
			errs := ValidateFrontmatter(f, tc.folder)
			if tc.rule == "" {
				if len(errs) != 0 {
					t.Fatalf("expected no errors, got %v", errs)
				}
				return
			}
			if len(errs) != 1 {
				t.Fatalf("expected exactly one error, got %v", errs)
			}
			if !strings.Contains(errs[0].Error(), tc.rule) {
				t.Errorf("error %q does not contain %q", errs[0], tc.rule)
			}
		})
	}
}
