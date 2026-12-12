package cmd

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/credential"
)

const (
	hotelID     = "11111111-1111-4111-8111-111111111111"
	agencyID    = "22222222-2222-4222-8222-222222222222"
	twinID      = "33333333-3333-4333-8333-333333333333"
	strangerID  = "99999999-9999-4999-8999-999999999999"
	accessToken = "fake-access-token-1234"
)

func accountJSON(id, name, uniqueID string) string {
	return `{"id":"` + id + `","name":"` + name + `","uniqueId":"` + uniqueID + `","type":"HOTEL","status":"ACTIVE",` +
		`"bankAccounts":[{"accountNumber":"FAKE-IBAN"}],"version":12345678901234567890}`
}

// accounts is a fake API that knows three accounts, two of them of the same name.
type accounts struct {
	*httptest.Server
	byID map[string]string
	// status, when set, answers every request for one account.
	status   int
	requests []string
	// during runs while one account is asked for.
	during func()
}

func newAccounts(t *testing.T) *accounts {
	t.Helper()
	a := &accounts{byID: map[string]string{
		hotelID:  accountJSON(hotelID, "Fake Hotel One", "fake-one"),
		agencyID: accountJSON(agencyID, "Fake Twin", "fake-agency"),
		twinID:   accountJSON(twinID, "Fake Twin", "fake-twin"),
	}}
	a.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.requests = append(a.requests, strings.TrimSuffix(r.URL.Path+"?"+r.URL.RawQuery, "?"))
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer "+accessToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/api/managing-entity/")
		if id == "list" {
			var all []string
			for _, key := range slices.Sorted(maps.Keys(a.byID)) {
				all = append(all, a.byID[key])
			}
			_, _ = io.WriteString(w, "["+strings.Join(all, ",")+"]")
			return
		}
		if a.during != nil {
			a.during()
		}
		body, known := a.byID[id]
		switch {
		case a.status != 0:
			w.WriteHeader(a.status)
		case !known:
			w.WriteHeader(http.StatusForbidden)
		default:
			_, _ = io.WriteString(w, body)
		}
	}))
	t.Cleanup(a.Close)
	return a
}

// loggedIn is a configuration with a login for the fake API. settings are more lines of the default
// profile.
func (a *accounts) loggedIn(t *testing.T, settings string) map[string]string {
	t.Helper()
	return a.loggedInWith(t, a.URL, settings)
}

// loggedOut is a configuration for the fake API without a login.
func (a *accounts) loggedOut(t *testing.T, settings string) map[string]string {
	t.Helper()
	newSeams(t)
	return configDir(t, "profiles:\n  default:\n    id: "+loginID+"\n    api_host: "+a.URL+
		"\n    integrations_host: "+a.URL+"\n    iam_host: "+a.URL+"\n"+settings)
}

// loggedInWith is loggedIn with another integrations server.
func (a *accounts) loggedInWith(t *testing.T, integrations, settings string) map[string]string {
	t.Helper()
	newSeams(t)
	env := configDir(t, "profiles:\n  default:\n    id: "+loginID+"\n    api_host: "+a.URL+
		"\n    integrations_host: "+integrations+"\n    iam_host: "+a.URL+"\n"+settings)
	hosts := stored(t, env).Profiles["default"]
	store := credential.NewStore(credential.Options{
		Dir: filepath.Join(env["WINK_CONFIG_DIR"], "credentials"), Keyring: testKeyring,
	})
	login := credential.Login{
		Kind: credential.Device, AccessToken: accessToken, Expiry: time.Now().Add(time.Hour),
	}
	login.Hosts.API, login.Hosts.Integrations, login.Hosts.IAM = hosts.APIHost, hosts.IntegrationsHost, hosts.IAMHost
	if err := store.Save(context.Background(), loginID, login); err != nil {
		t.Fatal(err)
	}
	return env
}

// answering runs wink with a person at the terminal who types input.
func answering(ctx context.Context, env map[string]string, input io.Reader, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In, streams.InTTY, streams.ErrTTY = input, true, true
	streams.Getenv = func(name string) string { return env[name] }
	code := ExecuteContext(ctx, testInfo, args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func failsWith(t *testing.T, got outcome, code int, parts ...string) {
	t.Helper()
	if got.code != code || got.stdout != "" {
		t.Errorf("code = %d, want %d: %+v", got.code, code, got)
	}
	for _, part := range parts {
		if !strings.Contains(got.stderr, part) {
			t.Errorf("%q does not mention %q", got.stderr, part)
		}
	}
}

func TestAccountList(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	rows := decode[[]map[string]any](t, wink(t, env, "account", "list"))
	if len(rows) != 3 || rows[0]["id"] != hotelID {
		t.Fatalf("%+v", rows)
	}
	want := []string{"id", "name", "status", "type", "uniqueId"}
	for _, row := range rows {
		if got := slices.Sorted(maps.Keys(row)); !slices.Equal(got, want) {
			t.Errorf("keys = %v", got)
		}
	}
	wink(t, env, "account", "list", "--type", "hotel")
	if a.requests[len(a.requests)-1] != "/api/managing-entity/list?type=HOTEL" {
		t.Errorf("asked %v", a.requests)
	}
	a.byID = nil
	if got := wink(t, env, "account", "list"); strings.TrimSpace(got.stdout) != "[]" {
		t.Errorf("%+v", got)
	}
}

func TestAccountListRefuses(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	failsWith(t, invokeWith(false, env, "account", "list", "--type", ""), 2, "--type")
	failsWith(t, invokeWith(false, env, "account", "list", "--type", "  "), 2, "--type")
	failsWith(t, invokeWith(false, env, "account", "list", "--account", hotelID), 2, "--account")
	failsWith(t, invokeWith(false, env, "account", "list", "extra"), 2)
	if len(a.requests) != 0 {
		t.Errorf("asked %v", a.requests)
	}
}

func TestAccountCommandsNeedALogin(t *testing.T) {
	a := newAccounts(t)
	newSeams(t)
	env := configDir(t, "profiles:\n  default:\n    api_host: "+a.URL+"\n    account: "+hotelID+"\n")
	for _, args := range [][]string{{"account", "list"}, {"account", "current"}, {"account", "get"}, {"account", "get", "fake-one"}} {
		failsWith(t, invokeWith(false, env, args...), 3, "wink auth login")
	}
	if len(a.requests) != 0 {
		t.Errorf("asked %v", a.requests)
	}
}

type currentRow struct {
	ID, Name, UniqueID, Type, Status, Source string
}

func TestAccountCurrentSaysWhereTheAccountCameFrom(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	variable := plus(env, "WINK_ACCOUNT", "fake-agency")
	for _, tt := range []struct {
		env        map[string]string
		args       []string
		id, source string
	}{
		{env, nil, hotelID, "profile"},
		{variable, nil, agencyID, "environment"},
		{variable, []string{"--account", "fake-twin"}, twinID, "flag"},
		{env, []string{"--account", "Fake Hotel One"}, hotelID, "flag"},
	} {
		got := decode[currentRow](t, wink(t, tt.env, append([]string{"account", "current"}, tt.args...)...))
		if got.ID != tt.id || got.Source != tt.source || got.Status != "ACTIVE" || got.UniqueID == "" {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
	if got := wink(t, env, "account", "current"); strings.Contains(got.stdout, "FAKE-IBAN") {
		t.Errorf("current shows too much: %q", got.stdout)
	}
}

func TestAccountCurrentWithNoneSelected(t *testing.T) {
	a := newAccounts(t)
	failsWith(t, invokeWith(false, a.loggedIn(t, ""), "account", "current"), 5, "wink account select")
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	// The account of the profile belongs to its environment.
	failsWith(t, invokeWith(false, env, "account", "current", "--env", "staging"), 5, "use a profile for staging")
}

func TestARefusedAccount(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+strangerID+"\n")
	failsWith(t, invokeWith(false, env, "account", "current"), 4, "wink account select")
	failsWith(t, invokeWith(false, env, "account", "get"), 4)
	a.status = http.StatusNotFound
	failsWith(t, invokeWith(false, env, "account", "current"), 5)
}

func TestAccountGet(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	for _, tt := range []struct {
		env  map[string]string
		args []string
		id   string
	}{
		{env, nil, hotelID},
		{env, []string{"fake-agency"}, agencyID},
		{plus(env, "WINK_ACCOUNT", "fake-one"), []string{twinID}, twinID},
		{env, []string{"--account", "fake-twin"}, twinID},
	} {
		got := wink(t, tt.env, append([]string{"account", "get"}, tt.args...)...)
		if body := decode[map[string]any](t, got); body["id"] != tt.id || body["bankAccounts"] == nil ||
			!strings.Contains(got.stdout, "12345678901234567890") {
			t.Errorf("%v: %q", tt.args, got.stdout)
		}
	}
}

func TestAccountGetRefuses(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	failsWith(t, invokeWith(false, env, "account", "get"), 2, "wink account select")
	withAccount := a.loggedIn(t, "    account: "+hotelID+"\n")
	failsWith(t, invokeWith(false, withAccount, "account", "get", "fake-one", "--account", hotelID), 2, "--account")
	failsWith(t, invokeWith(false, withAccount, "account", "get", ""), 2)
	failsWith(t, invokeWith(false, withAccount, "account", "get", "  "), 2)
	failsWith(t, invokeWith(false, withAccount, "account", "get", "--account", "  "), 2)
	failsWith(t, invokeWith(false, withAccount, "account", "get", "a", "b"), 2)
	if len(a.requests) != 0 {
		t.Errorf("asked %v", a.requests)
	}
}

// An argument names the account, so the variable is not read, however unusable it is.
func TestAnAccountArgumentIgnoresTheVariable(t *testing.T) {
	for _, value := range []string{"   ", "a\x01b"} {
		a := newAccounts(t)
		env := plus(a.loggedIn(t, ""), "WINK_ACCOUNT", value)
		got := wink(t, env, "account", "get", "fake-agency")
		if decode[map[string]any](t, got)["id"] != agencyID {
			t.Errorf("%q: get: %q", value, got.stdout)
		}
		selected := wink(t, env, "account", "select", "fake-one")
		// Commands that read the variable will still refuse it, so select says so.
		if value == "   " && !strings.Contains(selected.stderr, "WINK_ACCOUNT is blank") {
			t.Errorf("%q: no warning: %q", value, selected.stderr)
		}
		if account := stored(t, env).Profiles["default"].Account; account != hotelID {
			t.Errorf("%q: select stored %q", value, account)
		}
		// Picking from the list never reads the variable either.
		picked := answering(context.Background(), env, strings.NewReader("2\n"), "account", "select")
		if picked.code != 0 || stored(t, env).Profiles["default"].Account != agencyID {
			t.Errorf("%q: pick: %+v", value, picked)
		}
	}
}

// Commands that take their account from the variable keep refusing a blank one.
func TestABlankAccountVariableIsRefused(t *testing.T) {
	a := newAccounts(t)
	env := plus(a.loggedIn(t, "    account: "+hotelID+"\n"), "WINK_ACCOUNT", "   ")
	for _, args := range [][]string{{"account", "get"}, {"account", "current"}, {"api", "/api/{account}"}} {
		failsWith(t, invokeWith(false, env, args...), 2, "WINK_ACCOUNT", "blank")
	}
	// The flag is still checked beside an argument.
	failsWith(t, invokeWith(false, env, "account", "get", "fake-one", "--account", "  "), 2, "--account", "blank")
	if len(a.requests) != 0 {
		t.Errorf("asked %v", a.requests)
	}
}

func TestAnAmbiguousAccountFlag(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	failsWith(t, invokeWith(false, env, "account", "get", "--account", "fake twin"), 2, agencyID, twinID)
	got := answering(context.Background(), env, strings.NewReader("2\n"), "account", "get", "--account", "fake twin")
	if got.code != 0 || decode[map[string]any](t, got)["id"] != twinID || !strings.Contains(got.stderr, "fake-agency") {
		t.Errorf("%+v", got)
	}
}
