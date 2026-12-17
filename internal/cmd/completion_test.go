package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/operation"
)

// completion asks for completions the way the shell scripts do, and returns the offered lines.
func completion(t *testing.T, env map[string]string, args ...string) []string {
	t.Helper()
	got := invokeWith(false, env, append([]string{"__complete"}, args...)...)
	if got.code != 0 {
		t.Fatalf("%v: %+v", args, got)
	}
	// cobra says on stderr how it ended, which every script discards; nothing else may be there.
	if want := "Completion ended with directive: ShellCompDirectiveNoFileComp\n"; got.stderr != want {
		t.Errorf("%v: stderr = %q", args, got.stderr)
	}
	lines := strings.Split(strings.TrimSuffix(got.stdout, "\n"), "\n")
	if last := lines[len(lines)-1]; last != ":4" {
		t.Errorf("%v: directive = %q, want no file names", args, last)
	}
	return lines[:len(lines)-1]
}

var everyAccount = []string{"fake-one\tFake Hotel One", "fake-agency\tFake Twin", "fake-twin\tFake Twin"}

func TestAccountsComplete(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	for _, args := range [][]string{
		{"--account", ""}, {"account", "select", ""}, {"account", "get", ""}, {"account", "current", "--account", ""},
	} {
		if got := completion(t, env, args...); !slices.Equal(got, everyAccount) {
			t.Errorf("%v = %q", args, got)
		}
	}
	// The list was asked for once, and kept.
	if want := []string{"/api/managing-entity/list"}; !slices.Equal(a.requests, want) {
		t.Errorf("asked %v", a.requests)
	}
	if got := completion(t, env, "account", "select", "fake-one", ""); len(got) != 0 {
		t.Errorf("a second argument = %q", got)
	}
}

func TestTheAccountCacheHoldsOnlyWhatCompletionNeeds(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	completion(t, env, "--account", "")
	path := account.CachePath(env["WINK_CONFIG_DIR"], "default")
	content, err := os.ReadFile(path) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{accessToken, "FAKE-IBAN", "bankAccounts", "ACTIVE"} {
		if strings.Contains(string(content), leak) {
			t.Errorf("the cache holds %q: %s", leak, content)
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", info.Mode())
	}
}

func TestAnAccountCacheThatWillNotDoIsFilledAgain(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	path := account.CachePath(env["WINK_CONFIG_DIR"], "default")
	hosts := stored(t, env).Profiles["default"]
	kept := account.NewCache(loginID, config.Hosts{}, time.Now(), []account.Account{{ID: strangerID, UniqueID: "stale"}})
	kept.Hosts.API, kept.Hosts.Integrations, kept.Hosts.IAM = hosts.APIHost, hosts.IntegrationsHost, hosts.IAMHost
	old, future, other, elsewhere := kept, kept, kept, kept
	old.Fetched = time.Now().Add(-account.CacheLife)
	future.Fetched = time.Now().Add(time.Hour)
	other.LoginID = strings.Repeat("f", 32)
	elsewhere.Hosts.API = "https://elsewhere.invalid"
	for name, c := range map[string]account.Cache{"old": old, "future": future, "another login": other, "other hosts": elsewhere} {
		if err := c.Write(path); err != nil {
			t.Fatal(err)
		}
		if got := completion(t, env, "--account", ""); !slices.Equal(got, everyAccount) {
			t.Errorf("%s: %q", name, got)
		}
	}
	if err := os.WriteFile(path, []byte("not JSON"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := completion(t, env, "--account", ""); !slices.Equal(got, everyAccount) {
		t.Errorf("broken: %q", got)
	}
}

func TestAFailedFetchIsNotRepeatedByEveryCompletion(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	path := account.CachePath(env["WINK_CONFIG_DIR"], "default")
	hosts := stored(t, env).Profiles["default"]
	backoff := account.NewBackoff(loginID, config.Hosts{API: hosts.APIHost, Integrations: hosts.IntegrationsHost, IAM: hosts.IAMHost}, time.Now())
	if err := backoff.Write(path); err != nil {
		t.Fatal(err)
	}
	if got := completion(t, env, "--account", ""); len(got) != 0 || len(a.requests) != 0 {
		t.Errorf("offered %q after asking %v", got, a.requests)
	}
	backoff.Fetched = time.Now().Add(-account.CacheLife - time.Second)
	if err := backoff.Write(path); err != nil {
		t.Fatal(err)
	}
	if got := completion(t, env, "--account", ""); !slices.Equal(got, everyAccount) {
		t.Errorf("after the backoff: %q", got)
	}
}

func TestAccountsAreOfferedByWhatAShellTakes(t *testing.T) {
	a := newAccounts(t)
	a.byID = map[string]string{
		hotelID:    accountJSON(hotelID, `Fake: the\tHotel`, "$(touch x)"),
		agencyID:   accountJSON(agencyID, "Fake Agency", "shared"),
		twinID:     accountJSON(twinID, "Fake Twin", "Shared"),
		strangerID: accountJSON(strangerID, "Fake Stranger", "fake-stranger"),
		"odd":      accountJSON("not-an-id", "Unusable", "unusable"),
	}
	env := a.loggedIn(t, "")
	got := completion(t, env, "--account", "")
	want := []string{
		hotelID + "\tFake  the Hotel", twinID + "\tFake Twin", agencyID + "\tFake Agency", "fake-stranger\tFake Stranger",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("offered %q, want %q", got, want)
	}
	// Someone typing an id gets the id.
	if got := completion(t, env, "--account", "9999"); !slices.Contains(got, strangerID+"\tFake Stranger") {
		t.Errorf("offered %q", got)
	}
}

func TestAccountCompletionIsSilentWhenThereIsNoLogin(t *testing.T) {
	a := newAccounts(t)
	cases := map[string]func() (map[string]string, []string){
		"logged out": func() (map[string]string, []string) { return a.loggedOut(t, ""), nil },
		"signed out after a completion": func() (map[string]string, []string) {
			env := a.loggedIn(t, "")
			completion(t, env, "--account", "")
			wink(t, env, "auth", "logout")
			if _, err := os.Stat(account.CachePath(env["WINK_CONFIG_DIR"], "default")); !os.IsNotExist(err) {
				t.Errorf("the cache is still there: %v", err)
			}
			return env, nil
		},
		"another environment": func() (map[string]string, []string) { return a.loggedIn(t, ""), []string{"--env", "staging"} },
		"an unknown profile":  func() (map[string]string, []string) { return a.loggedIn(t, ""), []string{"--profile", "nobody"} },
		"a token of the environment": func() (map[string]string, []string) {
			env := a.loggedIn(t, "")
			env["WINK_TOKEN"] = accessToken
			return env, nil
		},
		"a broken config": func() (map[string]string, []string) { return configDir(t, "nonsense: true\n"), nil },
	}
	for name, setUp := range cases {
		env, flags := setUp()
		before := len(a.requests)
		if got := completion(t, env, append(flags, "--account", "")...); len(got) != 0 {
			t.Errorf("%s: offered %q", name, got)
		}
		if len(a.requests) != before {
			t.Errorf("%s: asked %v", name, a.requests[before:])
		}
	}
}

// An expired token is left alone: renewing it is for a command, not for a completion.
func TestAccountCompletionDoesNotRefresh(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	store := credential.NewStore(credential.Options{Dir: filepath.Join(env["WINK_CONFIG_DIR"], "credentials"), Keyring: testKeyring})
	hosts := stored(t, env).Profiles["default"]
	login := credential.Login{Kind: credential.Device, AccessToken: accessToken, RefreshToken: "fake-refresh", Expiry: time.Now().Add(-time.Minute)}
	login.Hosts.API, login.Hosts.Integrations, login.Hosts.IAM = hosts.APIHost, hosts.IntegrationsHost, hosts.IAMHost
	if err := store.Save(ctxb, loginID, login); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, env)
	if got := completion(t, env, "--account", ""); len(got) != 0 {
		t.Errorf("offered %q", got)
	}
	if len(a.requests) != 0 || snapshot(t, env) != before {
		t.Errorf("asked %v, or the files changed", a.requests)
	}
}

func TestASlowServerDoesNotHoldCompletion(t *testing.T) {
	release := make(chan struct{})
	var asked atomic.Bool
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Store(true)
		select {
		case <-release:
		case <-r.Context().Done():
		}
		_, _ = io.WriteString(w, "[]")
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })
	a := newAccounts(t)
	// The fake login is made against the slow server.
	a.URL = slow.URL
	env := a.loggedIn(t, "")
	started := time.Now()
	if got := completion(t, env, "--account", ""); len(got) != 0 {
		t.Errorf("offered %q", got)
	}
	if took := time.Since(started); took > completionLimit+time.Second {
		t.Errorf("took %s", took)
	}
	if !asked.Load() {
		t.Error("the server was not asked")
	}
}

func TestSettingsValuesComplete(t *testing.T) {
	env := configDir(t, "profiles:\n  work:\n    env: staging\n")
	for flag, want := range map[string][]string{
		"--env":     {"prod", "staging", "local"},
		"--output":  {"json", "yaml", "table", "text"},
		"-o":        {"json", "yaml", "table", "text"},
		"--profile": {"default", "work"},
	} {
		if got := completion(t, env, "version", flag, ""); !slices.Equal(got, want) {
			t.Errorf("%s = %q, want %q", flag, got, want)
		}
	}
	for _, c := range []struct {
		args []string
		want []string
	}{
		{[]string{"skills", "install", "--client", ""}, []string{"claude", "codex", "all"}},
		{[]string{"skills", "path", "--scope", ""}, []string{"user", "project"}},
		{[]string{"skills", "update", "--client", ""}, []string{"claude", "codex"}},
		{[]string{"api", "--host", ""}, []string{"api", "integrations"}},
	} {
		if got := completion(t, env, c.args...); !slices.Equal(got, c.want) {
			t.Errorf("%v = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestConfigArgumentsComplete(t *testing.T) {
	env := configDir(t, "profiles:\n  work:\n    env: staging\n")
	profiles := []string{"default", "work"}
	keys := config.Keys()
	for _, c := range []struct {
		args []string
		want []string
	}{
		{[]string{"config", "configurations", "activate", ""}, profiles},
		{[]string{"config", "configurations", "describe", ""}, profiles},
		{[]string{"config", "configurations", "delete", ""}, profiles},
		{[]string{"config", "configurations", "delete", "work", ""}, nil},
		{[]string{"config", "set", ""}, keys},
		{[]string{"config", "get", ""}, keys},
		{[]string{"config", "unset", ""}, keys},
		{[]string{"config", "set", "env", ""}, []string{"prod", "staging", "local"}},
		{[]string{"config", "set", "output", ""}, []string{"json", "yaml", "table", "text"}},
		{[]string{"config", "set", "api_host", ""}, nil},
		{[]string{"config", "get", "env", ""}, nil},
	} {
		if got := completion(t, env, c.args...); !slices.Equal(got, c.want) {
			t.Errorf("%v = %q, want %q", c.args, got, c.want)
		}
	}
}

// A uniqueId that is the name of another account would not say which is meant, and an account
// listed twice is offered once.
func TestAccountsAreOfferedOnceAndUnambiguously(t *testing.T) {
	a := newAccounts(t)
	a.byID = map[string]string{
		hotelID:  accountJSON(hotelID, "Fake Hotel", "grand"),
		agencyID: accountJSON(agencyID, "Grand", "fake-agency"),
		"again":  accountJSON(agencyID, "Grand", "fake-agency"),
	}
	env := a.loggedIn(t, "")
	got := completion(t, env, "--account", "")
	want := []string{hotelID + "\tFake Hotel", "fake-agency\tGrand"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("offered %q, want %q", got, want)
	}
}

// Every option of a generated command that has a list of values completes it.
func TestEveryEnumOptionCompletes(t *testing.T) {
	streams, _, _ := testIO(false)
	root := NewRootCommand(testInfo, streams)
	checked := 0
	check := func(o operation.Operation, label string, values []string) {
		if len(values) == 0 {
			return
		}
		command, _, err := root.Find(strings.Fields(o.Words()))
		if err != nil {
			t.Fatal(err)
		}
		complete, found := command.GetFlagCompletionFunc(label)
		if !found {
			t.Errorf("%s --%s does not complete", o.Words(), label)
			return
		}
		if got, directive := complete(command, nil, ""); !slices.Equal(got, values) || directive != noFiles {
			t.Errorf("%s --%s = %q, %v", o.Words(), label, got, directive)
		}
		checked++
	}
	queries, fields := 0, 0
	for _, o := range generated.Operations() {
		for _, q := range o.Query {
			check(o, q.Label, q.Values)
			queries += len(q.Values)
		}
		for _, f := range o.Fields {
			check(o, f.Label, f.Values)
			fields += len(f.Values)
		}
	}
	if checked == 0 || queries == 0 || fields == 0 {
		t.Errorf("checked %d options, with %d query and %d body values", checked, queries, fields)
	}
}

func TestCompletionScripts(t *testing.T) {
	for shell, marker := range map[string]string{
		"bash": "__start_wink", "zsh": "#compdef wink", "fish": "complete -c wink", "powershell": "Register-ArgumentCompleter",
	} {
		script := wink(t, map[string]string{}, "completion", shell).stdout
		for _, part := range []string{marker, "__complete"} {
			if !strings.Contains(script, part) {
				t.Errorf("%s: no %q", shell, part)
			}
		}
		// The shell reads the script without running it, when it is here to do so.
		path, err := exec.LookPath(shell)
		if err != nil || shell == "powershell" {
			continue
		}
		file := filepath.Join(t.TempDir(), "completion")
		if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.CommandContext(ctxb, path, "-n", file).CombinedOutput(); err != nil { //nolint:gosec // the shell of the test
			t.Errorf("%s does not read the script: %v: %s", shell, err, out)
		}
	}
}
