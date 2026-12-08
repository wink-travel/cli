package cmd

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const ownAuth = "Authorization: Bearer fake-own-token-7777"

// echo is a fake platform that answers with what it was sent.
type echo struct {
	accounts
	mu sync.Mutex
	// total counts every request, the list of accounts included.
	total int
	seen  []*http.Request
	body  []string
	// answer, when set, answers instead.
	answer func(http.ResponseWriter, *http.Request)
}

type echoed struct {
	Method, Path, Query, Auth, Accept, Type, Body string
}

func newEcho(t *testing.T) *echo {
	t.Helper()
	e := &echo{}
	e.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		e.mu.Lock()
		e.total++
		e.mu.Unlock()
		if r.URL.Path == "/api/managing-entity/list" {
			_, _ = io.WriteString(w, "["+accountJSON(hotelID, "Fake Hotel One", "fake-one")+"]")
			return
		}
		e.mu.Lock()
		e.seen, e.body = append(e.seen, r), append(e.body, string(content))
		e.mu.Unlock()
		if e.answer != nil {
			e.answer(w, r)
			return
		}
		writeEcho(w, echoed{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Get("Authorization"),
			r.Header.Get("Accept"), r.Header.Get("Content-Type"), string(content)})
	}))
	t.Cleanup(e.Close)
	return e
}

// answers makes the fake answer every request the same way.
func (e *echo) answers(status int, contentType, body string) {
	e.answer = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func writeEcho(w io.Writer, got echoed) {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(got)
}

func sent(t *testing.T, env map[string]string, args ...string) echoed {
	t.Helper()
	return decode[echoed](t, wink(t, env, append([]string{"api"}, args...)...))
}

func callAPI(env map[string]string, args ...string) outcome {
	return invokeWith(false, env, append([]string{"api"}, args...)...)
}

func apiWithInput(env map[string]string, input string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader(input)
	streams.Getenv = func(name string) string { return env[name] }
	code := ExecuteContext(context.Background(), testInfo, append([]string{"api"}, args...), streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func fileOf(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAPIGet(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	got := sent(t, env, "/api/things")
	want := echoed{Method: "GET", Path: "/api/things", Auth: "Bearer " + accessToken, Accept: "application/json, */*;q=0.8"}
	if got != want {
		t.Errorf("%+v", got)
	}
	onTerminal := invokeWith(true, env, "api", "/api/things")
	if onTerminal.code != 0 || !strings.HasPrefix(onTerminal.stdout, "{") {
		t.Errorf("a terminal gets JSON too: %+v", onTerminal)
	}
}

func TestAPIMethodAndBody(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	file := fileOf(t, "{ \"as\" : \"given\" }\n")
	for _, tt := range []struct {
		args                      []string
		method, query, body, kind string
	}{
		{[]string{"-f", "name=x", "-F", "n=2"}, "POST", "", `{"n":2,"name":"x"}`, "application/json"},
		{[]string{"--input", file}, "POST", "", "{ \"as\" : \"given\" }\n", "application/json"},
		{[]string{"-X", "get", "-f", "a=1"}, "GET", "a=1", "", ""},
		{[]string{"-X", "patch"}, "PATCH", "", "", ""},
		{[]string{"-X", "DELETE", "-f", "a=1"}, "DELETE", "", `{"a":"1"}`, "application/json"},
		{[]string{"--input", file, "-F", "dry=true"}, "POST", "dry=true", "{ \"as\" : \"given\" }\n", "application/json"},
		{[]string{"-F", "note=@" + file}, "POST", "", `{"note":"{ \"as\" : \"given\" }\n"}`, "application/json"},
	} {
		got := sent(t, env, append([]string{"/api/things"}, tt.args...)...)
		if got.Method != tt.method || got.Query != tt.query || got.Body != tt.body || got.Type != tt.kind {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
	got := apiWithInput(env, "from stdin", "/api/things", "--input", "-")
	if got.code != 0 || decode[echoed](t, got).Body != "from stdin" {
		t.Errorf("%+v", got)
	}
}

func TestAPIQueryInThePath(t *testing.T) {
	e := newEcho(t)
	sent(t, e.loggedIn(t, ""), "/api/x?a=1+2&a=%20&b={r}&c=%26", "-X", "GET", "-f", "d=4")
	want := url.Values{"a": {"1 2", " "}, "b": {"{r}"}, "c": {"&"}, "d": {"4"}}
	got := e.seen[0].URL.Query()
	for name, values := range want {
		if !slices.Equal(got[name], values) {
			t.Errorf("%s = %q", name, got[name])
		}
	}
}

func TestAPIPlaceholders(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+agencyID+"\n")
	for _, tt := range []struct {
		env  map[string]string
		args []string
		path string
	}{
		{env, []string{"/api/{account}/x"}, "/api/" + agencyID + "/x"},
		{env, []string{"/api/{managingEntityIdentifier}"}, "/api/" + agencyID},
		{plus(env, "WINK_ACCOUNT", twinID), []string{"/api/{account}"}, "/api/" + twinID},
		{env, []string{"/api/{account}", "--account", "Fake Hotel One"}, "/api/" + hotelID},
	} {
		if got := sent(t, tt.env, tt.args...); got.Path != tt.path {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
	if got := sent(t, env, "/api/x?of={account}"); got.Query != "of="+agencyID {
		t.Errorf("%+v", got)
	}
	// A name is only looked up when there is somewhere to put it.
	sent(t, plus(env, "WINK_ACCOUNT", "no such account"), "/api/things")
	before := len(e.seen)
	failsWith(t, callAPI(e.loggedIn(t, ""), "/api/{account}"), 2, "wink account select")
	failsWith(t, callAPI(env, "/api/things", "--account", hotelID), 2, "--account")
	if len(e.seen) != before {
		t.Error("something was sent")
	}
}

func TestAPIHeaders(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	if got := sent(t, env, "/api/x", "-H", "Accept: text/csv"); got.Accept != "text/csv" {
		t.Errorf("%+v", got)
	}
	newSeams(t)
	bare := configDir(t, "profiles:\n  default:\n    api_host: "+e.URL+"\n    account: fake-one\n")
	if got := sent(t, bare, "/api/x", "-H", ownAuth); got.Auth != "Bearer fake-own-token-7777" {
		t.Errorf("%+v", got)
	}
	before := len(e.seen)
	// A name would be looked up with another credential than the request carries.
	failsWith(t, callAPI(bare, "/api/{account}", "-H", ownAuth), 2, "id")
	if len(e.seen) != before {
		t.Error("something was sent")
	}
	if got := sent(t, bare, "/api/{account}", "-H", ownAuth, "--account", hotelID); got.Path != "/api/"+hotelID {
		t.Errorf("%+v", got)
	}
}

func TestAPIHost(t *testing.T) {
	e, other := newEcho(t), newEcho(t)
	env := plus(e.loggedIn(t, ""), "WINK_INTEGRATIONS_HOST", other.URL)
	wink(t, env, "api", "/api/x", "-H", ownAuth, "--host", "integrations")
	wink(t, env, "api", "/api/channel-manager/x", "-H", ownAuth)
	wink(t, env, "api", "/api/channel-manager/x", "-H", ownAuth, "--host", "api")
	if len(other.seen) != 2 || len(e.seen) != 1 {
		t.Errorf("%d and %d", len(e.seen), len(other.seen))
	}
	for _, bad := range []string{"iam", "x", ""} {
		failsWith(t, callAPI(env, "/api/x", "--host", bad), 2, "--host")
	}
}

func TestAPINeedsALogin(t *testing.T) {
	e := newEcho(t)
	newSeams(t)
	failsWith(t, callAPI(configDir(t, "profiles:\n  default:\n    api_host: "+e.URL+"\n"), "/api/x"), 3, "wink auth login")
	if len(e.seen) != 0 {
		t.Error("something was sent")
	}
}

func TestAPIChecksBeforeSending(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	for _, args := range [][]string{
		{"/api/x", "--jq", ".["},
		{"/api/x", "--template", "{{"},
		{"/api/x", "-f", "x"},
		{"/api/x", "-H", "x"},
		{"/api/x", "-X", ""},
		{"/api/x", "-X", "no method"},
		{"/api/a/.."},
		{"/{acount}"},
		{"api/x"},
		{"/{account}/a b"},
		{"/api/x", "--input", ""},
		{"/api/x", "--input", filepath.Join(t.TempDir(), "missing")},
		{"/api/x", "--input", "-", "-F", "a=@-"},
		{},
		{"/api/x", "/api/y"},
	} {
		if got := apiWithInput(env, "x", args...); got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if len(e.seen) != 0 {
		t.Errorf("sent %d", len(e.seen))
	}
}
