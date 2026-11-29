package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

// tree makes cfg/ and store/sub/ with cfg/dl -> ../store/sub, and links cfg/config.yaml to target.
func tree(t *testing.T, target string) (dir, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir = t.TempDir()
	path = filepath.Join(dir, "cfg", "config.yaml")
	err := errors.Join(
		os.MkdirAll(filepath.Join(dir, "cfg"), 0o700),
		os.MkdirAll(filepath.Join(dir, "store", "sub"), 0o700),
		os.Symlink("../store/sub", filepath.Join(dir, "cfg", "dl")),
		os.Symlink(target, path),
	)
	if err != nil {
		t.Fatal(err)
	}
	return dir, path
}

// ".." after a link goes up from where the link points, not from where it sits.
func TestUpdateWritesTheFileItReads(t *testing.T) {
	for _, exists := range []bool{true, false} {
		dir, path := tree(t, "dl/../real.yaml")
		wanted, decoy := filepath.Join(dir, "store", "real.yaml"), filepath.Join(dir, "cfg", "real.yaml")
		if err := os.WriteFile(decoy, []byte("unrelated"), 0o600); err != nil {
			t.Fatal(err)
		}
		if exists {
			if err := os.WriteFile(wanted, []byte("profiles:\n  old:\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		f := mustUpdate(t, path, addProfile("a", Profile{}))
		if _, ok := f.Get("a"); !ok {
			t.Errorf("exists %v: the change was not read back: %+v", exists, f)
		}
		if written, err := Load(wanted); err != nil || len(written.Profiles) != len(f.Profiles) {
			t.Errorf("exists %v: %+v, %v", exists, written, err)
		}
		if content, _ := os.ReadFile(decoy); string(content) != "unrelated" { //nolint:gosec // test file
			t.Errorf("exists %v: another file was overwritten: %q", exists, content)
		}
	}
}

func TestUpdateRefusesALinkThatCannotBeFollowed(t *testing.T) {
	// The system cannot go up out of a directory that is not there.
	dir, path := tree(t, "missing/../real.yaml")
	err := Update(path, addProfile("a", Profile{}))
	if err == nil || clierr.CodeOf(err) != clierr.General {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cfg", "real.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("wrote somewhere else: %v", err)
	}
}

func TestUpdateThroughALinkedDirectory(t *testing.T) {
	dir, _ := tree(t, "unused")
	// cfg/dl is store/sub, so this link's "../x.yaml" is store/x.yaml.
	if err := os.Symlink("../x.yaml", filepath.Join(dir, "store", "sub", "config.yaml")); err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, filepath.Join(dir, "cfg", "dl", "config.yaml"), addProfile("a", Profile{}))
	if f, err := Load(filepath.Join(dir, "store", "x.yaml")); err != nil || len(f.Profiles) != 1 {
		t.Errorf("%+v, %v", f, err)
	}
}

// ".." from a working directory reached through a link goes up from the real directory.
func TestUpdateWithARelativePathFromALinkedWorkingDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	bystander := filepath.Join(dir, "home", "cfg", "config.yaml")
	err := errors.Join(
		os.MkdirAll(filepath.Join(dir, "real", "work"), 0o700),
		os.MkdirAll(filepath.Dir(bystander), 0o700),
		os.Symlink("../real/work", filepath.Join(dir, "home", "work")),
		os.WriteFile(bystander, []byte("profiles:\n  victim:\n"), 0o600),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "home", "work"))
	f := mustUpdate(t, "../cfg/config.yaml", addProfile("a", Profile{}))
	if _, ok := f.Get("a"); !ok {
		t.Errorf("the change was not read back: %+v", f)
	}
	if other, err := Load(bystander); err != nil || len(other.Profiles) != 1 {
		t.Errorf("another config was replaced: %+v, %v", other, err)
	}
}

func TestUpdateRefusesALinkToADirectoryName(t *testing.T) {
	for _, target := range []string{"../newdir/", "../newdir/."} {
		dir, path := tree(t, target)
		err := Update(path, addProfile("a", Profile{}))
		if err == nil || clierr.CodeOf(err) != clierr.General {
			t.Errorf("%s: %v", target, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "newdir")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: created %v", target, err)
		}
	}
}
