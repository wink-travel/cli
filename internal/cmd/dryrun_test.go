package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/cmd/generated"
)

// shownDry is what --dry-run writes, as a test reads it.
type shownDry struct {
	DryRun      bool                `json:"dryRun"`
	Method      string              `json:"method"`
	URL         string              `json:"url"`
	Headers     map[string][]string `json:"headers"`
	Body        any                 `json:"body"`
	Destructive *bool               `json:"destructive"`
	Account     *struct {
		ID       string `json:"id"`
		Asked    string `json:"asked"`
		LookedUp *bool  `json:"lookedUp"`
	} `json:"account"`
	Note string `json:"note"`
}

func dryRun(t *testing.T, got outcome) shownDry {
	t.Helper()
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	return decode[shownDry](t, got)
}

// Over the platform's whole table: a dry run sends nothing, not a lookup either, logged in or out.
func TestDryRunEveryCommand(t *testing.T) {
	e := newEcho(t)
	in, out := e.loggedIn(t, ""), e.loggedOut(t, "")
	for _, o := range generated.Operations() {
		for name, c := range map[string]struct {
			env     map[string]string
			account string
		}{"logged out, an id": {out, hotelID}, "logged in, a name": {in, "fake-one"}} {
			args := append(commandArgs(o, c.account), "--dry-run")
			got := invokeWith(false, c.env, args...)
			// An upload cannot be built yet: the refusal comes first, and says what to use.
			if o.Upload {
				if got.code != clierr.Usage || e.total != 0 {
					t.Fatalf("%v: %+v", args, got)
				}
				continue
			}
			if got.code != 0 || e.total != 0 || strings.Contains(got.stdout, accessToken) {
				t.Fatalf("%s %v: %+v, %d requests", name, args, got, e.total)
			}
			object := decode[shownDry](t, got)
			before, _, _ := strings.Cut(o.Path, "{")
			if !object.DryRun || object.Method != o.Method || !strings.Contains(object.URL, before) || strings.Contains(object.URL, "{") {
				t.Errorf("%s %v: %+v", name, args, object)
			}
			if object.Destructive == nil || *object.Destructive != o.Destructive {
				t.Errorf("%s: destructive is %v, want %v", o.ID, object.Destructive, o.Destructive)
			}
		}
	}
}

// An account that is the argument is the account of the object, like one that is an option.
func TestDryRunAccountAsArgument(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	got := dryRun(t, runTable(env, "widgets", "account", "destroy", hotelID, "--dry-run"))
	if got.Account == nil || got.Account.ID != hotelID || got.Account.LookedUp != nil {
		t.Errorf("%+v", got)
	}
}

func TestDryRunObject(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	got := dryRun(t, runTable(env, "widgets", "widget", "list", "--dry-run"))
	if got.Method != "GET" || got.URL != e.URL+"/api/managing-entity/"+hotelID+"/widget/list" || got.Body != nil ||
		got.Destructive == nil || *got.Destructive || got.Account == nil || got.Account.ID != hotelID || got.Account.LookedUp != nil {
		t.Errorf("%+v", got)
	}
	for name, want := range map[string]string{"Accept": "application/json, */*;q=0.8", "Authorization": "Bearer [redacted]"} {
		if len(got.Headers[name]) != 1 || got.Headers[name][0] != want {
			t.Errorf("%s: %v", name, got.Headers[name])
		}
	}
	post := dryRun(t, runTable(env, "widgets", "echo", "--data", `{"a":1}`, "--dry-run"))
	if post.Method != "POST" || post.Headers["Content-Type"][0] != "application/json" || post.Account != nil {
		t.Errorf("%+v", post)
	}
	if body, ok := post.Body.(map[string]any); !ok || body["a"] != float64(1) {
		t.Errorf("the body is the JSON value: %#v", post.Body)
	}
	if remove := dryRun(t, runTable(env, "widgets", "widget", "remove", "w1", "--dry-run")); remove.Destructive == nil || !*remove.Destructive {
		t.Errorf("%+v", remove)
	}
	// wink api shows the same object without the mark.
	api := dryRun(t, invokeWith(false, env, "api", "/api/managing-entity/{account}/x", "-X", "DELETE", "--dry-run"))
	if api.Method != "DELETE" || api.Destructive != nil || !strings.HasSuffix(api.URL, "/api/managing-entity/"+hotelID+"/x") {
		t.Errorf("%+v", api)
	}
	if method := runTable(env, "widgets", "widget", "list", "--dry-run", "--jq", ".method"); !strings.Contains(method.stdout, "GET") || len(method.stdout) > 8 {
		t.Errorf("%+v", method)
	}
	if yaml := runTable(env, "widgets", "widget", "list", "--dry-run", "-o", "yaml"); !strings.Contains(yaml.stdout, "dryRun: true") {
		t.Errorf("%+v", yaml)
	}
	if e.total != 0 {
		t.Errorf("%d requests", e.total)
	}
}

func TestDryRunAccountByName(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	named := dryRun(t, runTable(env, "widgets", "widget", "list", "--account", "fake-one", "--dry-run"))
	if !strings.Contains(named.URL, "/api/managing-entity/"+dryAccountMarker+"/widget/list") || named.Account == nil ||
		named.Account.Asked != "fake-one" || named.Account.LookedUp == nil || *named.Account.LookedUp {
		t.Errorf("%+v", named)
	}
	byID := dryRun(t, runTable(env, "widgets", "widget", "list", "--account", hotelID, "--dry-run"))
	if !strings.Contains(byID.URL, hotelID) || byID.Account == nil || byID.Account.ID != hotelID {
		t.Errorf("%+v", byID)
	}
	viaAPI := dryRun(t, invokeWith(false, env, "api", "/api/managing-entity/{account}/x", "--account", "fake-one", "--dry-run"))
	if !strings.HasSuffix(viaAPI.URL, "/api/managing-entity/"+dryAccountMarker+"/x") {
		t.Errorf("%+v", viaAPI)
	}
	if got := runTable(env, "widgets", "widget", "list", "--dry-run"); got.code != clierr.Usage {
		t.Errorf("no account at all: %+v", got)
	}
	if e.total != 0 {
		t.Errorf("%d requests", e.total)
	}
}

// A dry run does not even read the key of the login.
func TestDryRunLeavesTheLoginAlone(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	testKeyring.onGet = func() { t.Error("a dry run read the key of the login") }
	t.Cleanup(func() { testKeyring.onGet = nil })
	for _, args := range [][]string{
		{"api", "/api/managing-entity/{account}/x", "--account", "fake-one", "--dry-run"},
		{"api", "/api/things", "--paginate", "--dry-run"},
		{"api", "/api/x", "-X", "DELETE", "--dry-run"},
	} {
		if got := invokeWith(false, env, args...); got.code != 0 || strings.Contains(got.stdout+got.stderr, accessToken) {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if got := runTable(env, "widgets", "widget", "remove", "w1", "--account", "fake-one", "--dry-run"); got.code != 0 {
		t.Errorf("%+v", got)
	}
}

func TestDryRunBlanksSecrets(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	got := invokeWith(false, env, "api", "/api/x?token=fake-query-secret", "-H", "Authorization: Bearer fake-own-token-7777",
		"-H", "Cookie: s=fake-cookie-value", "-H", "X-Note: plain", "--dry-run")
	for _, secret := range []string{"fake-own-token-7777", "fake-cookie-value", "fake-query-secret", accessToken} {
		if got.code != 0 || strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("%q is shown: %+v", secret, got)
		}
	}
	if !strings.Contains(got.stdout, "plain") {
		t.Errorf("what is not secret was blanked: %s", got.stdout)
	}
}

func TestDryRunPaginate(t *testing.T) {
	e := newEcho(t)
	got := dryRun(t, invokeWith(false, e.loggedIn(t, ""), "api", "/api/things", "--paginate", "--dry-run"))
	if got.Note == "" || !strings.Contains(got.Note, "page") || e.total != 0 {
		t.Errorf("%+v, %d requests", got, e.total)
	}
}

func TestDryRunRefusals(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, args := range [][]string{
		{"api", "/api/x", "--include", "--dry-run"},
		{"account", "list", "--dry-run"}, {"auth", "status", "--dry-run"}, {"version", "--dry-run"}, {"config", "list", "--dry-run"},
	} {
		if got := invokeWith(false, env, args...); got.code != clierr.Usage || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if e.total != 0 {
		t.Errorf("%d requests", e.total)
	}
}

// A dry run also finds the mistakes: what is checked before sending is checked.
func TestDryRunChecksFirst(t *testing.T) {
	_, env := dataEnv(t)
	for _, args := range [][]string{
		{"widgets", "echo", "--data", "{", "--dry-run"}, {"widgets", "needs", "--dry-run"}, {"widgets", "options", "--size", "x", "--dry-run"},
	} {
		if got := runTable(env, args...); got.code != clierr.Usage || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
}

// What a dry run shows is what a real run sends.
func TestDryRunMatchesARealRun(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	for _, args := range [][]string{
		{"widgets", "widget", "list"}, {"widgets", "widget", "show", "w1"}, {"widgets", "echo", "--data", `{"a":1}`},
		{"widgets", "options", "--q", "x y", "--size", "3", "--tags", "a", "--tags", "b"},
	} {
		sent := ran(t, env, args...)
		shown := dryRun(t, runTable(env, append(args, "--dry-run")...))
		body, _ := shown.Body.(map[string]any)
		wantURL := e.URL + sent.Path
		if sent.Query != "" {
			wantURL += "?" + sent.Query
		}
		if shown.Method != sent.Method || shown.URL != wantURL || shown.Headers["Accept"][0] != sent.Accept ||
			(sent.Body != "") != (shown.Body != nil) || (sent.Body != "" && body["a"] != float64(1)) ||
			(sent.Type != "") != (len(shown.Headers["Content-Type"]) > 0) {
			t.Errorf("%v: a real run sends %+v, a dry run shows %+v", args, sent, shown)
		}
	}
}
