package generate

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func contents(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string][]byte{}
	for _, e := range entries {
		if systemFile(e) {
			continue
		}
		if found[e.Name()], err = os.ReadFile(filepath.Join(dir, e.Name())); err != nil { //nolint:gosec // The test's own files.
			t.Fatal(err)
		}
	}
	return found
}

// The table is what the specs and the overrides give: "make specs" is followed by "make generate".
func TestCommittedTable(t *testing.T) {
	want, err := Files("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	got := contents(t, "../cmd/generated")
	if !maps.EqualFunc(got, want, bytes.Equal) {
		t.Errorf("run \"make generate\": committed %v, generated %v",
			slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
	}
}

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "generated")
	first := map[string][]byte{"a.go": []byte(header + "a"), "b.go": []byte(header + "b")}
	if err := Write(dir, first); err != nil {
		t.Fatal(err)
	}
	second := map[string][]byte{"b.go": []byte(header + "b2"), "c.go": []byte(header + "c")}
	if err := Write(dir, second); err != nil {
		t.Fatal(err)
	}
	if got := contents(t, dir); !maps.EqualFunc(got, second, bytes.Equal) {
		t.Errorf("%q", got)
	}
	// What was not generated is never removed or overwritten, and then nothing is written.
	if err := os.WriteFile(filepath.Join(dir, "hand.go"), []byte("package generated\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := contents(t, dir)
	if err := Write(dir, first); err == nil || !strings.Contains(err.Error(), "hand.go") {
		t.Errorf("%v", err)
	}
	if got := contents(t, dir); !maps.EqualFunc(got, before, bytes.Equal) {
		t.Errorf("changed: %q", got)
	}
}

// A file the system drops there, such as .DS_Store, is neither refused nor touched.
func TestWriteLeavesSystemFiles(t *testing.T) {
	dir := t.TempDir()
	dropped := []string{".DS_Store", "Thumbs.db", "desktop.ini"}
	for _, name := range dropped {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string][]byte{"a.go": []byte(header + "a")}
	for range 2 {
		if err := Write(dir, files); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range dropped {
		if content, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(content) != "x" { //nolint:gosec // The test's own file.
			t.Errorf("%s: %q, %v", name, content, err)
		}
	}
	// Any other hidden file is not the system's.
	if err := os.WriteFile(filepath.Join(dir, ".notes"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, files); err == nil || !strings.Contains(err.Error(), ".notes") {
		t.Errorf("%v", err)
	}
}

func TestWriteRefuses(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, nil); err == nil {
		t.Error("a directory inside is accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(file, nil); err == nil {
		t.Error("a file is accepted as the directory")
	}
}

func TestFilesRefuses(t *testing.T) {
	if _, err := Files(t.TempDir()); err == nil || !strings.Contains(err.Error(), "booking-engine") {
		t.Errorf("an empty directory: %v", err)
	}
	damaged := t.TempDir()
	if err := os.WriteFile(filepath.Join(damaged, "SOURCE.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Files(damaged); err == nil {
		t.Error("a damaged copy is accepted")
	}
}
