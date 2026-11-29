package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func addProfile(name string, p Profile) func(File) (File, error) {
	return func(f File) (File, error) { return f.WithProfile(name, p), nil }
}

func mustUpdate(t *testing.T, path string, change func(File) (File, error)) File {
	t.Helper()
	if err := Update(path, change); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestFileChangesReturnNewValues(t *testing.T) {
	original := File{Active: "a", Profiles: map[string]Profile{"a": {Env: "prod"}}}
	added := original.WithProfile("b", Profile{Env: "local"})
	removed := added.Without("a")
	activated := removed.WithActive("b")
	if len(original.Profiles) != 1 || len(added.Profiles) != 2 || len(removed.Profiles) != 1 || original.Active != "a" {
		t.Errorf("original %+v, added %+v, removed %+v", original, added, removed)
	}
	if activated.Active != "b" || removed.Active != "a" {
		t.Errorf("activated %+v", activated)
	}
	if first := (File{}).WithProfile("a", Profile{}); len(first.Profiles) != 1 {
		t.Errorf("first = %+v", first)
	}
}

func TestUpdateRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "wink", "config.yaml")
	want := Profile{Env: "staging", Account: "007", Output: "yaml", APIHost: "https://example.test"}
	f := mustUpdate(t, path, func(f File) (File, error) { return f.WithProfile("s", want).WithActive("s"), nil })
	got, _ := f.Get("s")
	if len(got.ID) != 32 || f.ActiveName() != "s" {
		t.Fatalf("%+v", f)
	}
	want.ID = got.ID
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestUpdateKeepsIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	first := mustUpdate(t, path, addProfile("a", Profile{}))
	second := mustUpdate(t, path, addProfile("b", Profile{}))
	a, _ := first.Get("a")
	still, _ := second.Get("a")
	b, _ := second.Get("b")
	if a.ID != still.ID || a.ID == b.ID || b.ID == "" {
		t.Errorf("a %q then %q, b %q", a.ID, still.ID, b.ID)
	}
	mustUpdate(t, path, func(f File) (File, error) { return f.Without("a"), nil })
	recreated := mustUpdate(t, path, addProfile("a", Profile{}))
	if again, _ := recreated.Get("a"); again.ID == a.ID {
		t.Error("a re-created profile got the old id")
	}
}

func TestUpdateIsPrivateAndAtomic(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "wink")
	path := filepath.Join(dir, "config.yaml")
	mustUpdate(t, path, addProfile("a", Profile{}))
	if runtime.GOOS != "windows" {
		if mode := stat(t, dir).Mode().Perm(); mode != 0o700 {
			t.Errorf("directory mode = %o", mode)
		}
		if mode := stat(t, path).Mode().Perm(); mode != 0o600 {
			t.Errorf("mode = %o", mode)
		}
		if err := os.Chmod(path, 0o644); err != nil { //nolint:gosec // loosened on purpose
			t.Fatal(err)
		}
		mustUpdate(t, path, addProfile("b", Profile{}))
		if mode := stat(t, path).Mode().Perm(); mode != 0o600 {
			t.Errorf("mode after rewrite = %o", mode)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"config.yaml", "config.yaml.lock"}) {
		t.Errorf("left behind: %v", names)
	}
}

func stat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestUpdateWritesThroughASymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	target := writeConfig(t, "active_profile: default\n")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, path, addProfile("a", Profile{}))
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v %v", info, err)
	}
	if f, err := Load(target); err != nil || len(f.Profiles) != 1 {
		t.Errorf("target = %+v, %v", f, err)
	}
}

// A link into a dotfiles checkout may point at a file that is not there yet.
func TestUpdateCreatesTheTargetOfADanglingLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "wink"), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "wink", "config.yaml")
	// A relative link to a second link, whose target and its directory do not exist.
	middle := filepath.Join(dir, "middle.yaml")
	target := filepath.Join(dir, "dotfiles", "wink.yaml")
	if err := errors.Join(os.Symlink("../middle.yaml", path), os.Symlink(target, middle)); err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, path, addProfile("a", Profile{}))
	for _, link := range []string{path, middle} {
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s was replaced: %v", link, err)
		}
	}
	if f, err := Load(target); err != nil || len(f.Profiles) != 1 {
		t.Errorf("target = %+v, %v", f, err)
	}
}

func TestUpdateRefusesALinkLoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.Symlink(path, path); err != nil {
		t.Fatal(err)
	}
	err := Update(path, addProfile("a", Profile{}))
	if err == nil || clierr.CodeOf(err) != clierr.General {
		t.Errorf("err = %v", err)
	}
}

func TestFailedChangeWritesNothing(t *testing.T) {
	path := writeConfig(t, "active_profile: default\n")
	refused := clierr.Usagef("no")
	if err := Update(path, func(File) (File, error) { return File{}, refused }); !errors.Is(err, refused) {
		t.Errorf("err = %v", err)
	}
	if content, _ := os.ReadFile(path); string(content) != "active_profile: default\n" { //nolint:gosec // test file
		t.Errorf("content = %q", content)
	}
}

func TestUpdateRefusesToWriteWhatCannotBeRead(t *testing.T) {
	path := writeConfig(t, "")
	err := Update(path, addProfile("a", Profile{Env: "dev"}))
	if err == nil {
		t.Fatal("wrote an invalid profile")
	}
	if content, _ := os.ReadFile(path); len(content) != 0 { //nolint:gosec // test file
		t.Errorf("content = %q", content)
	}
}

func TestUpdateFailures(t *testing.T) {
	plainFile := writeConfig(t, "")
	broken := writeConfig(t, "token: x\n")
	occupied := t.TempDir()
	if err := os.Mkdir(filepath.Join(occupied, "config.yaml"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"no path":                "",
		"directory under a file": filepath.Join(plainFile, "config.yaml"),
		"broken file":            broken,
		"a directory in the way": filepath.Join(occupied, "config.yaml"),
	} {
		err := Update(path, addProfile("a", Profile{}))
		if err == nil || clierr.CodeOf(err) != clierr.General {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if err := Update("", addProfile("a", Profile{})); !strings.Contains(err.Error(), "WINK_CONFIG_DIR") {
		t.Errorf("no path: %v", err)
	}
}

func TestParallelUpdatesKeepEveryProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const writers = 20
	var wait sync.WaitGroup
	for i := range writers {
		wait.Go(func() {
			if err := Update(path, addProfile(fmt.Sprintf("p%d", i), Profile{})); err != nil {
				t.Error(err)
			}
		})
	}
	wait.Wait()
	f, err := Load(path)
	if err != nil || len(f.Profiles) != writers {
		t.Errorf("%d profiles, %v", len(f.Profiles), err)
	}
}
