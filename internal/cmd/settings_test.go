package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// invokeWith runs wink with only the environment variables given.
func invokeWith(tty bool, env map[string]string, args ...string) outcome {
	io, stdout, stderr := testIO(tty)
	io.Getenv = func(name string) string { return env[name] }
	code := Execute(testInfo, args, io)
	return outcome{code, stdout.String(), stderr.String()}
}

// configDir returns the environment of a wink whose config file holds content.
func configDir(t *testing.T, content string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return map[string]string{"WINK_CONFIG_DIR": dir}
}

func plus(env map[string]string, name, value string) map[string]string {
	result := map[string]string{name: value}
	for k, v := range env {
		if k != name {
			result[k] = v
		}
	}
	return result
}

const yamlProfile = "active_profile: y\nprofiles:\n  y:\n    output: yaml\n  t:\n    output: table\n"

func TestTheConfiguredOutputApplies(t *testing.T) {
	env := configDir(t, yamlProfile)
	if got := invokeWith(false, env, "version"); got.code != 0 || !strings.Contains(got.stdout, "commit: abc\n") {
		t.Errorf("profile: %+v", got)
	}
	if got := invokeWith(false, env, "version", "--profile", "t"); !strings.HasPrefix(got.stdout, "KEY ") {
		t.Errorf("--profile: %+v", got)
	}
	if got := invokeWith(false, plus(env, "WINK_OUTPUT", "text"), "version"); got.stdout != testInfo.String()+"\n" {
		t.Errorf("WINK_OUTPUT: %+v", got)
	}
	if got := invokeWith(false, plus(env, "WINK_OUTPUT", "text"), "version", "-o", "json"); !json.Valid([]byte(got.stdout)) {
		t.Errorf("-o: %+v", got)
	}
}

func TestFilterFlagsOverrideTheConfiguredOutput(t *testing.T) {
	env := plus(configDir(t, yamlProfile), "WINK_PROFILE", "t")
	for _, args := range [][]string{
		{"version", "--jq", ".version"},
		{"version", "--template", "{{.version}}"},
		{"version", "--columns", "version"},
	} {
		if got := invokeWith(false, env, args...); got.code != 0 || !strings.Contains(got.stdout, "1.2.3") {
			t.Errorf("%v: %+v", args, got)
		}
	}
	got := invokeWith(false, plus(env, "WINK_OUTPUT", "yaml"), "version", "--columns", "version")
	if got.code != 0 || !strings.HasPrefix(got.stdout, "KEY ") {
		t.Errorf("--columns with yaml configured: %+v", got)
	}
}

func TestErrorsFollowTheConfiguredFormat(t *testing.T) {
	env := configDir(t, yamlProfile)
	for _, args := range [][]string{{"--nope"}, {"bogus"}, {"version", "--env", "dev"}} {
		if got := invokeWith(true, env, args...); got.code != 2 || !strings.HasPrefix(got.stderr, "error:\n") {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if got := invokeWith(false, env, "bogus", "--profile", "t"); !strings.HasPrefix(got.stderr, "Error: ") {
		t.Errorf("table profile: %+v", got)
	}
	if got := invokeWith(true, env, "bogus", "-o", "json"); !strings.HasPrefix(got.stderr, "{") {
		t.Errorf("-o: %+v", got)
	}
	if got := invokeWith(true, env, "bogus", "--jq", "."); !strings.HasPrefix(got.stderr, "{") {
		t.Errorf("--jq: %+v", got)
	}
	// A configuration that cannot be used leaves the choice to the terminal.
	if got := invokeWith(true, plus(configDir(t, "x: 1\n"), "WINK_OUTPUT", "xml"), "bogus"); !strings.HasPrefix(got.stderr, "Error: ") {
		t.Errorf("broken: %+v", got)
	}
}

func TestBadSettingsExitTwo(t *testing.T) {
	env := configDir(t, "")
	tests := []struct {
		env  map[string]string
		args []string
		part string
	}{
		{env, []string{"version", "--env", "dev"}, "staging"},
		{env, []string{"version", "--profile", "nope"}, "default"},
		{env, []string{"version", "--account", "a\x01b"}, "--account"},
		{plus(env, "WINK_OUTPUT", "xml"), []string{"version"}, "WINK_OUTPUT"},
		{plus(env, "WINK_ENV", "dev"), []string{"version"}, "WINK_ENV"},
	}
	for _, tt := range tests {
		got := invokeWith(false, tt.env, tt.args...)
		if got.code != 2 || got.stdout != "" || !strings.Contains(parseError(t, got.stderr).Error.Detail, tt.part) {
			t.Errorf("%v %v: %+v", tt.args, tt.env, got)
		}
	}
}

func TestABrokenFileStopsNeitherVersionNorHelp(t *testing.T) {
	env := configDir(t, "token: x\n")
	got := invokeWith(false, env, "version")
	if got.code != 0 || !json.Valid([]byte(got.stdout)) || !strings.HasPrefix(got.stderr, "Warning: config file ") {
		t.Errorf("version: %+v", got)
	}
	if got := invokeWith(false, plus(env, "WINK_OUTPUT", "text"), "version"); got.stdout != testInfo.String()+"\n" {
		t.Errorf("WINK_OUTPUT: %+v", got)
	}
	for _, args := range [][]string{
		{}, {"--version"}, {"help"}, {"help", "version"}, {"version", "--help"}, {"exit-codes"},
		{"completion"}, {"completion", "bash"}, {"__complete", "ver"},
	} {
		if got := invokeWith(false, env, args...); got.code != 0 || strings.Contains(got.stderr, "config file") {
			t.Errorf("%v: code %d, stderr %q", args, got.code, got.stderr)
		}
	}
}

func TestVersionWritesNoConfigFile(t *testing.T) {
	env := configDir(t, "")
	invokeWith(false, env, "version")
	entries, err := os.ReadDir(env["WINK_CONFIG_DIR"])
	if err != nil || len(entries) != 0 {
		t.Errorf("%v, %v", entries, err)
	}
}
