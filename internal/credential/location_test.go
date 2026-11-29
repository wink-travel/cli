package credential

import (
	"path/filepath"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func vars(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestDir(t *testing.T) {
	abs := t.TempDir()
	tests := []struct {
		goos   string
		values map[string]string
		want   string
	}{
		{"linux", map[string]string{"HOME": "/h"}, filepath.Join("/h", ".config", "wink", "credentials")},
		{"darwin", map[string]string{"XDG_CONFIG_HOME": abs}, filepath.Join(abs, "wink", "credentials")},
		{"darwin", map[string]string{"WINK_CONFIG_DIR": abs, "HOME": "/h"}, filepath.Join(abs, "credentials")},
		// The key stays on the machine, so the file does not roam.
		{"windows", map[string]string{"APPDATA": "/roaming", "LOCALAPPDATA": abs}, filepath.Join(abs, "wink", "credentials")},
		{"windows", map[string]string{"WINK_CONFIG_DIR": abs, "LOCALAPPDATA": "/local"}, filepath.Join(abs, "credentials")},
		{"windows", map[string]string{"APPDATA": "/roaming"}, ""},
		{"linux", nil, ""},
	}
	for _, tt := range tests {
		if got := Dir(tt.goos, vars(tt.values)); got != tt.want {
			t.Errorf("%s %v = %q, want %q", tt.goos, tt.values, got, tt.want)
		}
	}
}

func TestInsecure(t *testing.T) {
	for value, want := range map[string]bool{"1": true, "true": true, "": false, "0": false, "false": false} {
		got, err := Insecure(vars(map[string]string{"WINK_INSECURE_STORAGE": value}))
		if err != nil || got != want {
			t.Errorf("%q = %v, %v", value, got, err)
		}
	}
	_, err := Insecure(vars(map[string]string{"WINK_INSECURE_STORAGE": "yes please"}))
	if err == nil || clierr.CodeOf(err) != clierr.Usage {
		t.Errorf("%v", err)
	}
}
