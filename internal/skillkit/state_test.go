package skillkit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func testSkill(body string) Skill {
	return Skill{Name: "wink-cli", Version: "1", Files: []File{
		{Path: "SKILL.md", Data: []byte(body)},
		{Path: "ref/a.md", Data: []byte("a")},
	}}
}

func writeInstall(t *testing.T, dir string, s Skill, m Manifest) {
	t.Helper()
	for _, f := range s.Files {
		p := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { //nolint:gosec // test file modes
			t.Fatal(err)
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil { //nolint:gosec // test file modes
			t.Fatal(err)
		}
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), b, 0o644); err != nil { //nolint:gosec // test file modes
		t.Fatal(err)
	}
}

func goodManifest(s Skill) Manifest {
	return Manifest{Schema: 1, Name: s.Name, SkillVersion: s.Version, CLIVersion: "x", Files: s.Hashes()}
}

func TestInspect(t *testing.T) {
	bundled := testSkill("v2")
	old := testSkill("v1")
	cases := []struct {
		name  string
		setup func(t *testing.T, root string) string
		want  State
	}{
		{"absent", func(_ *testing.T, root string) string { return filepath.Join(root, "none") }, StateNotInstalled},
		{"current", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			return root
		}, StateCurrent},
		{"outdated", func(t *testing.T, root string) string {
			writeInstall(t, root, old, goodManifest(old))
			return root
		}, StateOutdated},
		{"edited file", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			if err := os.WriteFile(filepath.Join(root, "ref/a.md"), []byte("edit"), 0o644); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"extra file", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			if err := os.WriteFile(filepath.Join(root, "extra.md"), []byte("x"), 0o644); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"deleted file", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			if err := os.Remove(filepath.Join(root, "ref/a.md")); err != nil {
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"manifest missing", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			if err := os.Remove(filepath.Join(root, ManifestFile)); err != nil {
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"manifest unreadable json", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			if err := os.WriteFile(filepath.Join(root, ManifestFile), []byte("{"), 0o644); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"another skill", func(t *testing.T, root string) string {
			m := goodManifest(bundled)
			m.Name = "other"
			writeInstall(t, root, bundled, m)
			return root
		}, StateModified},
		{"schema 2", func(t *testing.T, root string) string {
			m := goodManifest(bundled)
			m.Schema = 2
			writeInstall(t, root, bundled, m)
			return root
		}, StateModified},
		{"schema missing", func(t *testing.T, root string) string {
			writeInstall(t, root, bundled, goodManifest(bundled))
			b := []byte(`{"name":"wink-cli","files":{}}`)
			if err := os.WriteFile(filepath.Join(root, ManifestFile), b, 0o644); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			return root
		}, StateModified},
		{"dest is a file", func(t *testing.T, root string) string {
			p := filepath.Join(root, "f")
			if err := os.WriteFile(p, []byte("x"), 0o644); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			return p
		}, StateModified},
		{"dest is a symlink", func(t *testing.T, root string) string {
			target := filepath.Join(root, "real")
			if err := os.Mkdir(target, 0o755); err != nil { //nolint:gosec // test file modes
				t.Fatal(err)
			}
			writeInstall(t, target, bundled, goodManifest(bundled))
			link := filepath.Join(root, "link")
			if err := os.Symlink(target, link); err != nil {
				t.Skip("symlinks unavailable")
			}
			return link
		}, StateModified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dest := tc.setup(t, t.TempDir())
			got, err := Inspect(dest, bundled)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestHasManifest(t *testing.T) {
	s := testSkill("x")
	managed := filepath.Join(t.TempDir(), "wink-cli")
	writeInstall(t, managed, s, goodManifest(s))
	other := filepath.Join(t.TempDir(), "wink-cli")
	writeInstall(t, other, s, Manifest{Schema: 1, Name: "other", Files: s.Hashes()})
	bare := filepath.Join(t.TempDir(), "wink-cli")
	mkdir(t, bare)
	link := filepath.Join(t.TempDir(), "wink-cli")
	if err := os.Symlink(managed, link); err != nil {
		t.Fatal(err)
	}
	for dest, want := range map[string]bool{managed: true, other: false, bare: false, link: false, filepath.Join(bare, "missing"): false} {
		if got := HasManifest(dest, s.Name); got != want {
			t.Errorf("HasManifest(%s) = %v, want %v", dest, got, want)
		}
	}
}
