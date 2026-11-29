package config

import (
	"path/filepath"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestPath(t *testing.T) {
	abs := t.TempDir()
	tests := []struct {
		name, goos string
		values     map[string]string
		want       string
	}{
		{"override", "darwin", map[string]string{"WINK_CONFIG_DIR": abs, "XDG_CONFIG_HOME": "/x", "HOME": "/h"}, filepath.Join(abs, "config.yaml")},
		{"override on windows", "windows", map[string]string{"WINK_CONFIG_DIR": abs, "APPDATA": "/a"}, filepath.Join(abs, "config.yaml")},
		{"xdg", "linux", map[string]string{"XDG_CONFIG_HOME": abs, "HOME": "/h"}, filepath.Join(abs, "wink", "config.yaml")},
		{"relative xdg is ignored", "linux", map[string]string{"XDG_CONFIG_HOME": "rel", "HOME": "/h"}, filepath.Join("/h", ".config", "wink", "config.yaml")},
		{"macOS", "darwin", map[string]string{"HOME": "/h"}, filepath.Join("/h", ".config", "wink", "config.yaml")},
		{"windows", "windows", map[string]string{"APPDATA": abs, "HOME": "/h", "XDG_CONFIG_HOME": "/x"}, filepath.Join(abs, "wink", "config.yaml")},
		{"nothing set", "linux", nil, ""},
		{"nothing set on windows", "windows", map[string]string{"HOME": "/h"}, ""},
	}
	for _, tt := range tests {
		if got := Path(tt.goos, env(tt.values)); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
