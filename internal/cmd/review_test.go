package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputFlagsOverrideABadWinkOutput(t *testing.T) {
	env := plus(configDir(t, ""), "WINK_OUTPUT", "xml")
	for _, args := range [][]string{
		{"version", "-o", "json"}, {"version", "--jq", ".version"}, {"version", "--template", "{{.version}}"},
		{"version", "--columns", "version"}, {"config", "list", "-o", "json"}, {"config", "configurations", "list", "-o", "json"},
	} {
		if got := invokeWith(false, env, args...); got.code != 0 {
			t.Errorf("%v: %+v", args, got)
		}
	}
	for _, args := range [][]string{{"version"}, {"config", "list"}} {
		if got := invokeWith(false, env, args...); got.code != 2 || !strings.Contains(got.stderr, "WINK_OUTPUT") {
			t.Errorf("%v: %+v", args, got)
		}
	}
}

func TestCreateKeepsAnAccountOutOfAnotherEnvironment(t *testing.T) {
	env := configDir(t, "")
	staging := plus(env, "WINK_ENV", "staging")
	got := invokeWith(false, staging, "config", "configurations", "create", "x", "--account", "staging-acc")
	if got.code != 2 || !strings.Contains(got.stderr, "WINK_ENV") || !strings.Contains(got.stderr, "--env staging") {
		t.Errorf("%+v", got)
	}
	if len(stored(t, env).Profiles) != 0 {
		t.Error("something was written")
	}
	if got := invokeWith(false, plus(env, "WINK_ENV", "dev"), "config", "configurations", "create", "x", "--account", "a"); got.code != 2 {
		t.Errorf("bad WINK_ENV: %+v", got)
	}
	// Naming the environment says what the account is for, and without an account there is nothing to mix.
	wink(t, staging, "config", "configurations", "create", "s", "--env", "staging", "--account", "staging-acc")
	wink(t, staging, "config", "configurations", "create", "p", "--env", "prod", "--account", "prod-acc")
	wink(t, staging, "config", "configurations", "create", "bare")
	wink(t, plus(env, "WINK_ENV", "prod"), "config", "configurations", "create", "q", "--account", "prod-acc")
}

func TestEmptySelectionFlagsAreRefused(t *testing.T) {
	env := configDir(t, "")
	wink(t, env, "config", "set", "account", "keep-me")
	for _, args := range [][]string{
		{"config", "set", "--profile", "", "env", "staging"}, {"config", "get", "env", "--profile="},
		{"version", "--env", ""}, {"version", "--account", ""}, {"config", "configurations", "create", "n", "--account", ""},
	} {
		got := invokeWith(false, env, args...)
		if got.code != 2 || !strings.Contains(got.stderr, "empty") {
			t.Errorf("%q: %+v", args, got)
		}
	}
	if p, _ := stored(t, env).Get("default"); p.Env != "" || p.Account != "keep-me" {
		t.Errorf("%+v", p)
	}
}

func TestConfigurationsRefuseFlagsTheyWouldIgnore(t *testing.T) {
	env := configDir(t, "profiles:\n  s:\n")
	for _, verb := range [][]string{{"activate", "s"}, {"list"}, {"describe", "s"}, {"delete", "s"}} {
		for _, flag := range []string{"--env=prod", "--account=abc"} {
			args := append(append([]string{"config", "configurations"}, verb...), flag)
			got := invokeWith(false, env, args...)
			if got.code != 2 || !strings.Contains(got.stderr, "cannot be used") {
				t.Errorf("%v: %+v", args, got)
			}
		}
	}
	if f := stored(t, env); f.ActiveName() != "default" || len(f.Profiles) != 1 {
		t.Errorf("%+v", f)
	}
}

func TestChangingNothingLeavesTheFileAlone(t *testing.T) {
	const content = "# my note\nprofiles:\n  default:\n    account: acc\n"
	env := configDir(t, content)
	for _, args := range [][]string{
		{"config", "unset", "output"}, {"config", "set", "account", "acc"}, {"config", "configurations", "activate", "default"},
	} {
		got := wink(t, env, args...)
		if args[1] != "configurations" && !strings.Contains(got.stderr, "Nothing changed") {
			t.Errorf("%v: %q", args, got.stderr)
		}
		after, err := os.ReadFile(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")) //nolint:gosec // test file
		if err != nil || string(after) != content {
			t.Errorf("%v rewrote the file: %q, %v", args, after, err)
		}
	}
	fresh := configDir(t, "")
	wink(t, fresh, "config", "unset", "account")
	if _, err := os.Stat(filepath.Join(fresh["WINK_CONFIG_DIR"], "config.yaml")); err == nil {
		t.Error("unset on a fresh install wrote a file")
	}
}
