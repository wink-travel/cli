package update

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestUpgradeFollowsTheInstallMethod(t *testing.T) {
	fetched := &debug.BuildInfo{Main: debug.Module{Version: "v0.2.0", Sum: "h1:invented="}}
	checkout := &debug.BuildInfo{Main: debug.Module{Version: "v0.2.0"}}
	tests := []struct {
		name, executable string
		build            *debug.BuildInfo
		want             string
	}{
		{"homebrew on Apple silicon", "/opt/homebrew/Cellar/wink-cli/0.2.0/bin/wink", checkout, homebrewUpgrade},
		{"homebrew on Linux", "/home/linuxbrew/.linuxbrew/Cellar/wink-cli/0.2.0/bin/wink", checkout, homebrewUpgrade},
		{"go install", "/home/u/go/bin/wink", fetched, goUpgrade},
		{"download", "/usr/local/bin/wink", checkout, downloadUpgrade},
		{"no build information", "/usr/local/bin/wink", nil, downloadUpgrade},
		{"another formula", "/opt/homebrew/Cellar/wink/1.0/bin/wink", checkout, downloadUpgrade},
	}
	for _, tt := range tests {
		if got := Upgrade(tt.executable, tt.build); got != tt.want {
			t.Errorf("%s: %q", tt.name, got)
		}
	}
}

func TestUpgradeFollowsTheLinkOfHomebrew(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Homebrew")
	}
	prefix := t.TempDir()
	keg := filepath.Join(prefix, "Cellar", "wink-cli", "0.2.0", "bin")
	if err := os.MkdirAll(keg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keg, "wink"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(prefix, "wink")
	if err := os.Symlink(filepath.Join(keg, "wink"), link); err != nil {
		t.Fatal(err)
	}
	if got := Upgrade(link, nil); got != homebrewUpgrade {
		t.Errorf("%q", got)
	}
}
