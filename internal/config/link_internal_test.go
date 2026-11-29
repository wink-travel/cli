package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSameAsRead(t *testing.T) {
	one, two := writeConfig(t, ""), writeConfig(t, "")
	missing := filepath.Join(t.TempDir(), "none")
	if err := sameAsRead(one, one); err != nil {
		t.Error(err)
	}
	if err := sameAsRead(missing, filepath.Join(t.TempDir(), "other")); err != nil {
		t.Error(err)
	}
	// Nothing was read, so nothing may be replaced.
	if err := sameAsRead(missing, two); err == nil {
		t.Error("would replace a file that was not read")
	}
	for _, target := range []string{two, missing} {
		if err := sameAsRead(one, target); err == nil {
			t.Errorf("%s accepted for %s", target, one)
		}
	}
}

func TestFromRoot(t *testing.T) {
	root := string(os.PathSeparator)
	if dir, names := fromRoot("a/./b/../c", "/d"); dir != "/d" || len(names) != 4 {
		t.Errorf("relative: %q %q", dir, names)
	}
	if dir, names := fromRoot("/a/b", "/d"); dir != root || len(names) != 2 {
		t.Errorf("absolute: %q %q", dir, names)
	}
}

// "D:cfg" is cfg in the current directory of drive D, not of the current drive.
func TestADriveRelativePathKeepsItsDrive(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("drive letters exist only on Windows")
	}
	dir, names := fromRoot(`D:cfg\config.yaml`, ".")
	if dir != "D:." || len(names) != 2 {
		t.Errorf("%q %q", dir, names)
	}
	if got := up("D:."); got != "D:.." {
		t.Errorf("up = %q", got)
	}
}

func TestABareShareIsARoot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("network shares are a Windows path form")
	}
	if dir, names := fromRoot(`\\server\share`, `C:\cfg`); dir != `\\server\share\` || len(names) != 0 {
		t.Errorf("%q %q", dir, names)
	}
}
