package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestCheckWritable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new")
	path := filepath.Join(dir, "config.yaml")
	if err := CheckWritable(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("it wrote the file")
	}
	if matches, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(matches) != 0 {
		t.Errorf("left %v", matches)
	}
	for name, path := range map[string]string{"nowhere": "", "broken": writeConfig(t, "token: x\n")} {
		if err := CheckWritable(path); err == nil || clierr.CodeOf(err) != clierr.General {
			t.Errorf("%s: %v", name, err)
		}
	}
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("directory permissions do not stop writing here")
	}
	// A managed file: the link can be read, but nothing can be written beside its target.
	target := writeConfig(t, "profiles:\n  a:\n")
	link := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(target), 0o500); err != nil { //nolint:gosec // loosened again below
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(filepath.Dir(target), 0o700) }() //nolint:gosec // so that it can be removed
	if err := CheckWritable(link); err == nil || clierr.CodeOf(err) != clierr.General {
		t.Errorf("read-only target: %v", err)
	}
}
