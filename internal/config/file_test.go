package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

const id1, id2 = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	path := writeConfig(t, "active_profile: staging\nprofiles:\n  staging:\n    id: "+id1+
		"\n    env: staging\n    account: 007\n    output: table\n    api_host: HTTPS://Example.test:443/\n")
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Profile{ID: id1, Env: "staging", Account: "007", Output: "table", APIHost: "https://example.test"}
	if got, ok := f.Get("staging"); !ok || got != want {
		t.Errorf("staging = %+v, %v", got, ok)
	}
	if f.ActiveName() != "staging" || !slices.Equal(f.Names(), []string{"default", "staging"}) {
		t.Errorf("active %q, names %v", f.ActiveName(), f.Names())
	}
}

func TestLoadWithNothingStored(t *testing.T) {
	files := map[string]string{
		"missing":                    filepath.Join(t.TempDir(), "none.yaml"),
		"no path":                    "",
		"empty":                      writeConfig(t, ""),
		"comments only":              writeConfig(t, "# nothing here\n"),
		"no profiles":                writeConfig(t, "profiles:\n"),
		"a profile with no settings": writeConfig(t, "active_profile: default\nprofiles:\n  default:\n"),
	}
	for name, path := range files {
		f, err := Load(path)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, ok := f.Get(DefaultProfile)
		if !ok || got != (Profile{}) || f.ActiveName() != DefaultProfile || !slices.Equal(f.Names(), []string{DefaultProfile}) {
			t.Errorf("%s: %+v", name, f)
		}
		if _, ok := f.Get("other"); ok {
			t.Errorf("%s: found a profile that does not exist", name)
		}
	}
}

func TestLoadRejects(t *testing.T) {
	tests := map[string]struct {
		content string
		parts   []string
	}{
		"unknown top key":     {"token: x\n", []string{`unknown key "token"`, "active_profile, profiles"}},
		"unknown profile key": {"profiles:\n  a:\n    token: x\n", []string{`unknown key "token"`, "api_host"}},
		"bad value":           {"profiles:\n  a:\n    env: dev\n", []string{"a", "env", "staging"}},
		"bad host":            {"profiles:\n  a:\n    iam_host: http://example.test\n", []string{"iam_host"}},
		"bad name":            {"profiles:\n  A:\n    env: prod\n", []string{"profile name"}},
		"bad active name":     {"active_profile: Gone!\n", []string{"active_profile", "profile name"}},
		"bad id":              {"profiles:\n  a:\n    id: me\n", []string{"id"}},
		"shared id":           {"profiles:\n  a:\n    id: " + id1 + "\n  b:\n    id: " + id1 + "\n", []string{"id", "b"}},
		"wrong type":          {"profiles:\n  - a\n", nil},
		"not yaml":            {"profiles: [\n", nil},
		"two documents":       {"active_profile: default\n---\nprofiles:\n", []string{"one document"}},
		"duplicate profile":   {"profiles:\n  a:\n  a:\n", nil},
		"control characters":  {"\"\\e]0;x\": 1\n", nil},
	}
	for name, tt := range tests {
		path := writeConfig(t, tt.content)
		_, err := Load(path)
		if err == nil || clierr.CodeOf(err) != clierr.General {
			t.Errorf("%s: err = %v, want a general error", name, err)
			continue
		}
		for _, part := range append(tt.parts, path) {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("%s: %q does not mention %q", name, err, part)
			}
		}
		if strings.ContainsAny(err.Error(), "\n\x1b") || strings.Contains(err.Error(), "config.Profile") {
			t.Errorf("%s: not a plain line: %q", name, err)
		}
	}
}

func TestLoadUnreadable(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil || clierr.CodeOf(err) != clierr.General {
		t.Errorf("err = %v", err)
	}
}

func TestTwoProfilesMayHaveDifferentIDs(t *testing.T) {
	path := writeConfig(t, "profiles:\n  a:\n    id: "+id1+"\n  b:\n    id: "+id2+"\n  c:\n  d:\n")
	if _, err := Load(path); err != nil {
		t.Error(err)
	}
}

// The commands that repair a stale active_profile have to be able to read the file.
func TestAStaleActiveProfileStillLoads(t *testing.T) {
	f, err := Load(writeConfig(t, "active_profile: gone\nprofiles:\n  a:\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = Selected(f, Inputs{Getenv: env(nil)})
	wantUsage(t, err, "active_profile", "gone", "a, default")
	if name, _, err := Selected(f, Inputs{Profile: "a", Getenv: env(nil)}); err != nil || name != "a" {
		t.Errorf("--profile: %q, %v", name, err)
	}
}
