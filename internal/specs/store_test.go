package specs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func fetched(t *testing.T, version string, modified time.Time) []File {
	t.Helper()
	var files []File
	for _, group := range Groups {
		body := []byte(specFor(version, group))
		spec, err := Read(body)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, File{group, body, modified, spec})
	}
	return files
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, e := range entries {
		found = append(found, e.Name())
	}
	return found
}

func written(t *testing.T, dir, version string, modified time.Time) bool {
	t.Helper()
	changed, err := Write(dir, "https://example.test/d", fetched(t, version, modified))
	if err != nil {
		t.Fatal(err)
	}
	return changed
}

var monday = time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)

func TestWrite(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "specs")
	if !written(t, dir, "1.0.0", monday) {
		t.Fatal("unchanged")
	}
	if err := os.WriteFile(filepath.Join(dir, "old.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !written(t, dir, "1.0.0", monday) {
		t.Fatal("a stray file was left")
	}
	if got := names(t, dir); len(got) != 13 || slices.Contains(got, "old.json") || !slices.Equal(names(t, parent), []string{"specs"}) {
		t.Errorf("%v", got)
	}
	record, _ := os.ReadFile(filepath.Join(dir, "SOURCE.json")) //nolint:gosec // The test made it.
	text := string(record)
	if !strings.Contains(text, `"version": "1.0.0"`) || !strings.Contains(text, "2026-01-05T10:00:00Z") ||
		strings.Index(text, "booking-engine") > strings.Index(text, "webhooks") {
		t.Errorf("%s", text)
	}
	source, loaded, err := Load(dir)
	if err != nil || source.Version != "1.0.0" || source.Base != "https://example.test/d" || len(loaded) != 12 ||
		!source.LastModified.Equal(monday) {
		t.Errorf("%+v %v", source, err)
	}
}

func TestWriteUnchanged(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specs")
	written(t, dir, "1.0.0", monday)
	before, _ := os.ReadFile(filepath.Join(dir, "SOURCE.json")) //nolint:gosec // The test made it.
	if written(t, dir, "1.0.0", monday.Add(time.Hour)) {
		t.Error("changed")
	}
	if after, _ := os.ReadFile(filepath.Join(dir, "SOURCE.json")); string(after) != string(before) { //nolint:gosec // As above.
		t.Error("the record was rewritten")
	}
}

func TestWriteAllOrNothing(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "specs")
	written(t, dir, "1.0.0", monday)
	if err := os.Chmod(parent, 0o500); err != nil { //nolint:gosec // The test needs it unwritable.
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) }) //nolint:gosec // So that it can be removed.
	if _, err := Write(dir, "b", fetched(t, "2.0.0", monday)); err == nil {
		t.Skip("this system lets the directory be written all the same")
	}
	if source, _, err := Load(dir); err != nil || source.Version != "1.0.0" {
		t.Errorf("%+v %v", source, err)
	}
	if got := names(t, parent); !slices.Equal(got, []string{"specs"}) {
		t.Errorf("%v", got)
	}
}

// The directory is replaced as a whole, so one holding anything else is left alone.
func TestWriteRefusesAForeignDirectory(t *testing.T) {
	for _, name := range []string{"README.md", "package.json"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Write(dir, "b", fetched(t, "1.0.0", monday)); err == nil || !slices.Equal(names(t, dir), []string{name}) {
			t.Errorf("%s: %v", name, err)
		}
	}
	empty := t.TempDir()
	if !written(t, empty, "1.0.0", monday) {
		t.Error("an empty directory is fine")
	}
}

func TestLoadRefusesATamperedFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specs")
	if source, loaded, err := Load(dir); err != nil || source.Version != "" || len(loaded) != 0 {
		t.Errorf("%+v %v", source, err)
	}
	written(t, dir, "1.0.0", monday)
	if err := os.WriteFile(filepath.Join(dir, "social.json"), []byte(specFor("1.0.0", "edited")), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "social") {
		t.Errorf("%v", err)
	}
	if !written(t, dir, "1.0.0", monday) {
		t.Error("an edited file was kept")
	}
}
