package cmd

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

const (
	ofAccount = "/api/managing-entity/{managingEntityIdentifier}"
	inAccount = "/api/managing-entity/" + hotelID
)

var (
	widgetParam = operation.Param{Name: "widgetIdentifier", Label: "widget"}
	partParam   = operation.Param{Name: "partIdentifier", Label: "part"}
)

// widgetTable is a made-up table, under a group wink does not have.
func widgetTable() []operation.Operation {
	op := func(resource, verb, method, path string) operation.Operation {
		o := operation.Operation{Group: "widgets", Resource: resource, Verb: verb, Method: method, Path: path,
			Short: "Does " + verb, Long: "Does " + verb + " at length.", Host: operation.API}
		if strings.HasPrefix(path, ofAccount+"/") {
			o.Account = "managingEntityIdentifier"
		}
		return o
	}
	list := op("widget", "list", "GET", ofAccount+"/widget/list")
	show := op("widget", "show", "GET", ofAccount+"/widget/{widgetIdentifier}")
	remove := op("widget", "remove", "DELETE", ofAccount+"/widget/{widgetIdentifier}")
	show.Positional, remove.Positional, remove.Destructive = widgetParam, widgetParam, true
	part := op("widget-part", "show", "GET", ofAccount+"/widget/{widgetIdentifier}/part/{partIdentifier}")
	part.Positional, part.Flags = partParam, []operation.Param{widgetParam}
	destroy := op("account", "destroy", "DELETE", ofAccount)
	destroy.Positional = operation.Param{Name: "managingEntityIdentifier", Label: "account-id"}
	destroy.PositionalIsAccount = true
	sync := op("", "sync", "GET", "/api/channel-manager/sync")
	sync.Host = operation.Integrations
	create := op("widget", "create", "POST", ofAccount+"/widget")
	create.Body = operation.RequiredBody
	upload := op("widget", "upload", "PUT", ofAccount+"/widget/{widgetIdentifier}/image")
	upload.Positional, upload.Upload, upload.Part = widgetParam, true, "file"
	search := op("widget", "search", "GET", "/api/widget/search")
	search.Query = []operation.Query{
		{Name: "q", Label: "q", Kind: operation.Text, Required: true},
		{Name: "size", Label: "size", Kind: operation.Integer},
	}
	replace := op("widget-part", "replace", "POST", ofAccount+"/widget/{widgetIdentifier}/part/{partIdentifier}")
	replace.Positional, replace.Flags = partParam, []operation.Param{widgetParam}
	replace.Body = operation.RequiredBody
	replace.Query = []operation.Query{{Name: "mode", Label: "mode", Kind: operation.Text, Required: true}}
	purge := op("account", "purge", "GET", ofAccount)
	purge.Positional, purge.PositionalIsAccount, purge.Body = destroy.Positional, true, operation.RequiredBody
	cancel := op("widget", "cancel", "PATCH", ofAccount+"/widget/{widgetIdentifier}/cancel")
	cancel.Positional, cancel.Destructive = widgetParam, true
	update := op("widget", "update", "PATCH", ofAccount+"/widget/{widgetIdentifier}")
	update.Positional = widgetParam
	find := op("widget", "find", "POST", ofAccount+"/widget/find")
	find.Body = operation.OptionalBody
	replaceAll := op("widget", "replace-all", "PUT", ofAccount+"/widget/set")
	replaceAll.Body, replaceAll.Destructive = operation.RequiredBody, true
	ship := op("widget", "ship", "POST", "/api/widget/ship")
	ship.Upload, ship.Part, ship.Parts = true, "files", true
	ship.Query = []operation.Query{{Name: "kind", Label: "kind", Kind: operation.Text, Required: true}}
	echoBody := op("", "echo", "POST", "/api/echo")
	echoBody.Body = operation.RequiredBody
	maybe := op("", "maybe", "POST", "/api/maybe")
	maybe.Body = operation.OptionalBody
	options := op("", "options", "GET", "/api/options")
	options.Query = []operation.Query{
		{Name: "q", Label: "q", Kind: operation.Text},
		{Name: "size", Label: "size", Kind: operation.Integer},
		{Name: "active", Label: "active", Kind: operation.Boolean},
		{Name: "tags", Label: "tags", Kind: operation.List},
		{Name: "from", Label: "from", Kind: operation.Date},
		{Name: "until", Label: "until", Kind: operation.DateTime},
		{Name: "state", Label: "state", Kind: operation.Text, Values: []string{"OPEN", "CLOSED"}},
	}
	needs := op("", "needs", "GET", "/api/needs")
	needs.Query = []operation.Query{
		{Name: "q", Label: "q", Kind: operation.Text, Required: true},
		{Name: "must", Label: "must", Kind: operation.Boolean, Required: true},
		{Name: "items", Label: "items", Kind: operation.List, Required: true},
	}
	return []operation.Operation{destroy, op("", "ping", "GET", "/api/ping"), sync, list, remove, show, part,
		create, upload, search, replace, purge, ship, options, needs, echoBody, maybe, cancel, update, find, replaceAll}
}

// runTable runs wink with the made-up table in place of the platform's.
func runTable(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.Getenv = func(name string) string { return env[name] }
	root := newRootCommand(testInfo, streams, widgetTable())
	code := execute(context.Background(), root, args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func ran(t *testing.T, env map[string]string, args ...string) echoed {
	t.Helper()
	got := runTable(env, args...)
	if got.code != 0 {
		t.Fatalf("%v: %+v", args, got)
	}
	return decode[echoed](t, got)
}

// refusedUnsent runs a command that must be a usage mistake with nothing sent.
func refusedUnsent(t *testing.T, e *echo, env map[string]string, mention string, args ...string) {
	t.Helper()
	got := runTable(env, args...)
	if got.code != clierr.Usage || got.stdout != "" || !strings.Contains(got.stderr, mention) || len(e.seen) != 0 {
		t.Errorf("%q: %+v, %d sent; want exit 2 mentioning %q", args, got, len(e.seen), mention)
	}
}

func TestOperationSendsLikeAPI(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	got := ran(t, env, "widgets", "widget", "show", "w1")
	if want := sent(t, env, ofAccount+"/widget/w1"); got != want || got.Path != inAccount+"/widget/w1" {
		t.Errorf("%+v, wink api sends %+v", got, want)
	}
	if got := ran(t, env, "widgets", "widget-part", "show", "p1", "--widget", "w1"); got.Path != inAccount+"/widget/w1/part/p1" {
		t.Errorf("%+v", got)
	}
}

func TestOperationAccount(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	want := inAccount + "/widget/list"
	if got := ran(t, env, "widgets", "widget", "list", "--account", "fake-one"); got.Path != want {
		t.Errorf("by name: %+v", got)
	}
	env["WINK_ACCOUNT"] = hotelID
	if got := ran(t, env, "widgets", "widget", "list"); got.Path != want {
		t.Errorf("WINK_ACCOUNT: %+v", got)
	}
	if got := ran(t, e.loggedIn(t, "    account: fake-one\n"), "widgets", "widget", "list"); got.Path != want {
		t.Errorf("profile: %+v", got)
	}
	e.seen = nil
	none := e.loggedIn(t, "")
	refusedUnsent(t, e, none, "account", "widgets", "widget", "list")
	refusedUnsent(t, e, none, "takes no account", "widgets", "ping", "--account", hotelID)
}

func TestOperationValues(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	for _, value := range []string{"a b", "a?b", "a#b", "50%", "a%2Fb", "a;b", "é", "a@b.example", "{account}", "{managingEntityIdentifier}", "-x", "..."} {
		got := ran(t, env, "widgets", "widget", "show", "--", value)
		if want := inAccount + "/widget/" + url.PathEscape(value); got.Path != want || got.Query != "" {
			t.Errorf("%q: %+v, want %s", value, got, want)
		}
	}
	e.seen = nil
	for _, value := range []string{"", ".", "..", "a/b", `a\b`} {
		refusedUnsent(t, e, env, "<widget>", "widgets", "widget", "show", "--", value)
		refusedUnsent(t, e, env, "--widget", "widgets", "widget-part", "show", "p1", "--widget="+value)
	}
}

func TestOperationAccountArgument(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	refusedUnsent(t, e, env, "arg", "widgets", "account", "destroy")
	refusedUnsent(t, e, env, "id of an account", "widgets", "account", "destroy", "fake-one")
	refusedUnsent(t, e, env, "as the argument", "widgets", "account", "destroy", hotelID, "--account", hotelID)
	other := "22222222-2222-4222-8222-222222222222"
	if got := ran(t, env, "widgets", "account", "destroy", other); got.Path != "/api/managing-entity/"+other || got.Method != "DELETE" {
		t.Errorf("%+v", got)
	}
}

func TestOperationAccountArgumentIgnoresTheVariable(t *testing.T) {
	e := newEcho(t)
	env := plus(e.loggedIn(t, ""), "WINK_ACCOUNT", "   ")
	if got := ran(t, env, "widgets", "account", "destroy", hotelID, "--yes"); got.Path != "/api/managing-entity/"+hotelID {
		t.Errorf("%+v", got)
	}
}

func TestOperationFlags(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	refusedUnsent(t, e, env, "widget", "widgets", "widget-part", "show", "p1")
	refusedUnsent(t, e, env, "argument", "widgets", "widget", "list", "extra")
	refusedUnsent(t, e, env, "unknown", "widgets", "widget", "nonsense")
	refusedUnsent(t, e, env, "--jq", "widgets", "ping", "--jq", "(")
}

func TestOperationHost(t *testing.T) {
	e, other := newEcho(t), newEcho(t)
	env := e.loggedInWith(t, other.URL, "")
	if got := ran(t, env, "widgets", "sync"); got.Path != "/api/channel-manager/sync" || len(other.seen) != 1 || len(e.seen) != 0 {
		t.Errorf("%+v: %d to integrations, %d to api", got, len(other.seen), len(e.seen))
	}
}

func TestOperationAnswers(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	e.answers(http.StatusNotFound, "application/problem+json", `{"title":"Nothing there"}`)
	if got := runTable(env, "widgets", "widget", "show", "w1"); got.code != clierr.NotFound {
		t.Errorf("%+v", got)
	}
	// A write that got no answer may have been carried out.
	e.answer = func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	got := runTable(env, "widgets", "widget", "remove", "w1", "--yes")
	if got.code == 0 || !strings.Contains(got.stderr, "may have reached the platform") {
		t.Errorf("%+v", got)
	}
}

func TestOperationHelp(t *testing.T) {
	env := configDir(t, "")
	for args, parts := range map[string][]string{
		"widgets --help":                  {"Widgets operations", "widget-part", "ping"},
		"widgets widget-part show --help": {"Does show at length.", "GET " + ofAccount + "/widget/{widgetIdentifier}/part/{partIdentifier}", "wink widgets widget-part show <part> --widget <widget>", "widget of the path"},
		"widgets widget":                  {"Widget operations", "list"},
		"widgets account destroy --help":  {"destroy <account-id>"},
	} {
		got := runTable(env, strings.Fields(args)...)
		for _, part := range parts {
			if got.code != 0 || !strings.Contains(got.stdout, part) {
				t.Errorf("%s: %+v does not show %q", args, got, part)
			}
		}
	}
}
