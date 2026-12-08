package cmd

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/config"
)

// wink runs a command that must succeed.
func wink(t *testing.T, env map[string]string, args ...string) outcome {
	t.Helper()
	got := invokeWith(false, env, args...)
	if got.code != 0 {
		t.Fatalf("%v: %+v", args, got)
	}
	return got
}

func decode[T any](t *testing.T, got outcome) T {
	t.Helper()
	var value T
	if err := json.Unmarshal([]byte(got.stdout), &value); err != nil {
		t.Fatalf("%v: %q", err, got.stdout)
	}
	return value
}

func stored(t *testing.T, env map[string]string) config.File {
	t.Helper()
	f, err := config.Load(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

type profileRow struct {
	Name, Env, Account string
	Active             bool
}

func TestProfileLifecycle(t *testing.T) {
	env := configDir(t, "")
	created := wink(t, env, "config", "configurations", "create", "stage", "--env", "staging", "--account", "acc-1")
	if created.stdout != "" || !strings.Contains(created.stderr, "stage") {
		t.Errorf("create: %+v", created)
	}
	rows := decode[[]profileRow](t, wink(t, env, "config", "configurations", "list"))
	want := []profileRow{{"default", "prod", "", true}, {"stage", "staging", "acc-1", false}}
	if len(rows) != 2 || rows[0] != want[0] || rows[1] != want[1] {
		t.Errorf("list = %+v", rows)
	}
	if got := wink(t, env, "config", "configurations", "activate", "stage"); got.stdout != "" || strings.Contains(got.stderr, "Warning") {
		t.Errorf("activate: %+v", got)
	}
	described := decode[map[string]any](t, wink(t, env, "config", "configurations", "describe", "stage"))
	hosts, _ := described["hosts"].(map[string]any)
	if described["name"] != "stage" || described["active"] != true || described["account"] != "acc-1" ||
		hosts["api"] != "https://staging-api.wink.travel" || described["id"] != nil || described["output"] != nil {
		t.Errorf("describe = %+v", described)
	}
	wink(t, env, "config", "configurations", "activate", "default")
	wink(t, env, "config", "configurations", "delete", "stage")
	if _, ok := stored(t, env).Get("stage"); ok {
		t.Error("stage is still there")
	}
}

func TestSetGetUnsetList(t *testing.T) {
	env := configDir(t, "")
	if got := decode[string](t, wink(t, env, "config", "get", "account")); got != "" {
		t.Errorf("unset get = %q", got)
	}
	if got := wink(t, env, "config", "list"); got.stdout != "{}\n" {
		t.Errorf("empty list = %q", got.stdout)
	}
	wink(t, env, "config", "set", "account", "acc-1")
	wink(t, env, "config", "set", "api_host", "HTTPS://Example.test:443/")
	if got := decode[string](t, wink(t, env, "config", "get", "api_host")); got != "https://example.test" {
		t.Errorf("get = %q", got)
	}
	if got := invokeWith(true, env, "config", "get", "account"); got.stdout != "acc-1\n" {
		t.Errorf("get on a terminal = %q", got.stdout)
	}
	want := map[string]string{"account": "acc-1", "api_host": "https://example.test"}
	if got := decode[map[string]string](t, wink(t, env, "config", "list")); !maps.Equal(got, want) {
		t.Errorf("list = %v", got)
	}
	wink(t, env, "config", "unset", "api_host")
	if got := decode[map[string]string](t, wink(t, env, "config", "list")); len(got) != 1 {
		t.Errorf("after unset = %v", got)
	}
}

func TestSetActsOnTheChosenProfile(t *testing.T) {
	env := configDir(t, "profiles:\n  a:\n  b:\n")
	wink(t, env, "config", "set", "account", "for-a", "--profile", "a")
	wink(t, plus(env, "WINK_PROFILE", "b"), "config", "set", "account", "for-b")
	f := stored(t, env)
	a, _ := f.Get("a")
	b, _ := f.Get("b")
	if a.Account != "for-a" || b.Account != "for-b" || f.ActiveName() != "default" {
		t.Errorf("%+v", f)
	}
}

func TestChangingTheEnvironmentClearsWhatBelongedToTheOldOne(t *testing.T) {
	env := configDir(t, "")
	wink(t, env, "config", "set", "env", "staging")
	wink(t, env, "config", "set", "account", "acc-1")
	wink(t, env, "config", "set", "iam_host", "https://iam.example.test")
	wink(t, env, "config", "set", "output", "yaml")
	if got := wink(t, env, "config", "set", "env", "staging"); strings.Contains(got.stderr, "acc-1") {
		t.Errorf("the same env removed something: %q", got.stderr)
	}
	got := wink(t, env, "config", "set", "env", "local")
	for _, part := range []string{"account", "acc-1", "iam_host", "staging"} {
		if !strings.Contains(got.stderr, part) {
			t.Errorf("%q does not mention %q", got.stderr, part)
		}
	}
	p, _ := stored(t, env).Get("default")
	if p.Account != "" || p.IAMHost != "" || p.Output != "yaml" || p.Env != "local" || p.ID == "" {
		t.Errorf("%+v", p)
	}
	wink(t, env, "config", "set", "account", "acc-2")
	wink(t, env, "config", "unset", "env")
	if p, _ := stored(t, env).Get("default"); p.Account != "" || p.Env != "" {
		t.Errorf("unset env: %+v", p)
	}
	// An unset env is prod, so naming it changes nothing.
	wink(t, env, "config", "set", "account", "acc-3")
	wink(t, env, "config", "set", "env", "prod")
	if p, _ := stored(t, env).Get("default"); p.Account != "acc-3" {
		t.Errorf("set env prod: %+v", p)
	}
}

func TestAnotherEnvironmentCannotWriteIntoAProfile(t *testing.T) {
	env := configDir(t, "")
	staging := plus(env, "WINK_ENV", "staging")
	for _, args := range [][]string{
		{"config", "set", "account", "acc"}, {"config", "set", "api_host", "https://example.test"},
		{"config", "unset", "account"}, {"config", "unset", "iam_host"},
	} {
		if got := invokeWith(false, staging, args...); got.code != 2 || !strings.Contains(got.stderr, "WINK_ENV") {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if len(stored(t, env).Profiles) != 0 {
		t.Error("something was written")
	}
	// Settings that belong to no environment, and a matching WINK_ENV, are fine.
	wink(t, staging, "config", "set", "output", "json")
	wink(t, plus(env, "WINK_ENV", "prod"), "config", "set", "account", "acc")
	if got := invokeWith(false, plus(env, "WINK_ENV", "dev"), "config", "set", "account", "acc"); got.code != 2 {
		t.Errorf("bad WINK_ENV: %+v", got)
	}
}

func TestConfigUsageErrors(t *testing.T) {
	env := configDir(t, "active_profile: work\nprofiles:\n  work:\n  other:\n")
	tests := []struct {
		args []string
		part string
	}{
		{[]string{"configurations", "create", "work"}, "work"},
		{[]string{"configurations", "create", "default"}, "default"},
		{[]string{"configurations", "create", "Bad_Name"}, "profile name"},
		{[]string{"configurations", "create", "new", "--env", "dev"}, "staging"},
		{[]string{"configurations", "create", "new", "--account", "a b"}, "account"},
		{[]string{"configurations", "create"}, "arg"},
		{[]string{"configurations", "activate", "nope"}, "default, other, work"},
		{[]string{"configurations", "describe", "nope"}, "nope"},
		{[]string{"configurations", "delete", "nope"}, "nope"},
		{[]string{"configurations", "delete", "work"}, "active"},
		{[]string{"configurations", "delete", "default"}, "default"},
		// What is not a typo of a command is not repeated: it may be part of a value.
		{[]string{"configurations", "bogus"}, "wink config configurations"},
		{[]string{"set", "token", "x"}, "api_host"},
		{[]string{"get", "id"}, "api_host"},
		{[]string{"unset", "nope"}, "api_host"},
		{[]string{"set", "env", "dev"}, "staging"},
		{[]string{"set", "env", ""}, "unset"},
		{[]string{"set", "env"}, "arg"},
		{[]string{"set", "env", "prod", "--env", "prod"}, "--env"},
		{[]string{"get", "env", "--account", "x"}, "--account"},
		{[]string{"unset", "env", "--env", "prod"}, "--env"},
		{[]string{"list", "--env", "prod"}, "--env"},
		{[]string{"list", "--profile", "nope"}, "nope"},
		{[]string{"set", "env", "prod", "--profile", "nope"}, "nope"},
	}
	before := stored(t, env)
	for _, tt := range tests {
		got := invokeWith(false, env, append([]string{"config"}, tt.args...)...)
		if got.code != 2 || got.stdout != "" || !strings.Contains(parseError(t, got.stderr).Error.Detail, tt.part) {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
	if after := stored(t, env); len(after.Profiles) != len(before.Profiles) || after.Active != before.Active {
		t.Errorf("a refused command wrote: %+v", after)
	}
}

func TestABrokenFileStopsConfigCommands(t *testing.T) {
	env := configDir(t, "token: x\n")
	for _, args := range [][]string{
		{"configurations", "list"}, {"configurations", "create", "a"}, {"configurations", "activate", "default"},
		{"configurations", "describe", "default"}, {"list"}, {"get", "env"}, {"set", "env", "prod"},
	} {
		got := invokeWith(false, env, append([]string{"config"}, args...)...)
		if got.code != 1 || !strings.Contains(got.stderr, filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")) {
			t.Errorf("%v: %+v", args, got)
		}
	}
}

func TestNowhereToWrite(t *testing.T) {
	got := invokeWith(false, nil, "config", "set", "env", "prod")
	if got.code != 1 || !strings.Contains(got.stderr, "WINK_CONFIG_DIR") {
		t.Errorf("%+v", got)
	}
}

// A selection that points nowhere must not stop the commands that repair it.
func TestAStaleSelectionDoesNotBlockConfigurations(t *testing.T) {
	env := plus(plus(configDir(t, ""), "WINK_PROFILE", "gone"), "WINK_API_HOST", "nonsense")
	wink(t, env, "config", "configurations", "list")
	wink(t, env, "config", "configurations", "create", "gone")
	wink(t, env, "config", "configurations", "describe", "gone")
	got := wink(t, env, "config", "configurations", "activate", "default")
	if !strings.Contains(got.stderr, "WINK_PROFILE") {
		t.Errorf("no warning that WINK_PROFILE overrides: %q", got.stderr)
	}
	wink(t, env, "config", "set", "output", "json")
}

func TestSwitchingProfilesChangesHostsAndAccount(t *testing.T) {
	env := configDir(t, "")
	wink(t, env, "config", "configurations", "create", "p", "--account", "prod-acc")
	wink(t, env, "config", "configurations", "create", "s", "--env", "staging", "--account", "staging-acc")
	for name, want := range map[string]config.Settings{
		"p": {Account: "prod-acc", Hosts: config.Preset("prod")},
		"s": {Account: "staging-acc", Hosts: config.Preset("staging")},
	} {
		wink(t, env, "config", "configurations", "activate", name)
		got, err := config.Resolve(stored(t, env), config.Inputs{Getenv: func(string) string { return "" }})
		if err != nil || got.Account != want.Account || got.Hosts != want.Hosts || got.LoginID == "" {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

func TestConfigCommandsFollowTheConfiguredOutput(t *testing.T) {
	env := configDir(t, "profiles:\n  default:\n    output: table\n")
	if got := wink(t, env, "config", "configurations", "list"); !strings.HasPrefix(got.stdout, "NAME ") {
		t.Errorf("%q", got.stdout)
	}
	if _, err := os.Stat(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml.lock")); err == nil {
		t.Error("reading took the write lock")
	}
}

func TestAStaleActiveProfileCanBeRepaired(t *testing.T) {
	const stale = "active_profile: gone\nprofiles:\n  a:\n    output: yaml\n  b:\n"
	env := configDir(t, stale)
	rows := decode[[]profileRow](t, wink(t, env, "config", "configurations", "list"))
	if len(rows) != 3 || rows[0].Active || rows[1].Active || rows[2].Active {
		t.Errorf("list = %+v", rows)
	}
	wink(t, env, "config", "configurations", "describe", "a")
	wink(t, env, "config", "configurations", "delete", "b")
	wink(t, env, "config", "set", "account", "acc", "--profile", "a")
	for _, args := range [][]string{{"config", "list"}, {"config", "set", "output", "json"}} {
		got := invokeWith(false, env, args...)
		if got.code != 2 || !strings.Contains(parseError(t, got.stderr).Error.Detail, "active_profile") {
			t.Errorf("%v: %+v", args, got)
		}
	}
	// version is what someone runs when things are wrong, so it only warns.
	if got := invokeWith(false, env, "version"); got.code != 0 || !strings.HasPrefix(got.stderr, "Warning: active_profile") {
		t.Errorf("version: %+v", got)
	}
	if got := invokeWith(false, env, "version", "--profile", "a"); got.code != 0 || got.stderr != "" || !strings.Contains(got.stdout, "commit: abc") {
		t.Errorf("version --profile: %+v", got)
	}
	if got := invokeWith(false, env, "version", "--profile", "nope"); got.code != 2 {
		t.Errorf("version --profile nope: %+v", got)
	}
	wink(t, env, "config", "configurations", "activate", "a")
	if got := stored(t, env).ActiveName(); got != "a" {
		t.Errorf("active = %q", got)
	}
}

// The file already names it as active, so creating it brings it into use, and wink has to say so.
func TestCreatingTheMissingActiveProfileSaysItIsActive(t *testing.T) {
	env := configDir(t, "active_profile: gone\n")
	got := wink(t, env, "config", "configurations", "create", "gone")
	if !strings.Contains(got.stderr, "active_profile already named it") || strings.Contains(got.stderr, "configurations activate") {
		t.Errorf("%q", got.stderr)
	}
	if got := wink(t, env, "config", "configurations", "create", "other"); !strings.Contains(got.stderr, "configurations activate other") {
		t.Errorf("%q", got.stderr)
	}
}

func TestCreatingTheMissingActiveProfileWarnsAboutWinkProfile(t *testing.T) {
	env := configDir(t, "active_profile: gone\nprofiles:\n  a:\n")
	got := wink(t, plus(env, "WINK_PROFILE", "a"), "config", "configurations", "create", "gone")
	if !strings.Contains(got.stderr, "Warning: WINK_PROFILE") {
		t.Errorf("%q", got.stderr)
	}
}
