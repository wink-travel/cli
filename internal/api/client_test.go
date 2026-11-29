package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

const fakeToken, newToken = "fake-token-123456", "fake-token-654321"

// recorder is a server that remembers what it was asked.
type recorder struct {
	*httptest.Server
	mu    sync.Mutex
	seen  []*http.Request
	bodys []string
}

func serve(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, hit int)) *recorder {
	t.Helper()
	rec := &recorder{}
	rec.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec.mu.Lock()
		rec.seen = append(rec.seen, r.Clone(context.Background()))
		rec.bodys = append(rec.bodys, string(body))
		hit := len(rec.seen)
		rec.mu.Unlock()
		if handler != nil {
			handler(w, r, hit)
		}
	}))
	t.Cleanup(rec.Close)
	return rec
}

func (r *recorder) hits() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.seen)
}

type fakeTokens struct {
	current, next string
	err           error
	refreshes     []string
	asked         int
}

func (f *fakeTokens) Token(context.Context) (string, error) {
	f.asked++
	return f.current, f.err
}

func (f *fakeTokens) Refresh(_ context.Context, rejected string) (string, error) {
	f.refreshes = append(f.refreshes, rejected)
	return f.next, f.err
}

func clientFor(server *recorder, tokens TokenSource) *Client {
	return New(Options{Hosts: config.Hosts{API: server.URL, Integrations: server.URL, IAM: server.URL}, Version: "1.2.3", Tokens: tokens})
}

func do(c *Client, r Request) (*Response, error) { return c.Do(context.Background(), r) }

func failure(t *testing.T, err error) *clierr.Error {
	t.Helper()
	var e *clierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want a typed error", err)
	}
	return e
}

func TestDefaultHeaders(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("X-Answer", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	got, err := do(clientFor(server, &fakeTokens{current: fakeToken}), Request{Path: "/api/x", Query: url.Values{"a": {"1"}}})
	if err != nil || got.Status != 201 || string(got.Body) != `{"ok":true}` || got.Header.Get("X-Answer") != "yes" {
		t.Fatalf("%+v, %v", got, err)
	}
	asked := server.seen[0]
	want := map[string]string{
		"Accept":        "application/json",
		"Wink-Version":  "2.0",
		"User-Agent":    "wink-cli/1.2.3 (" + runtime.GOOS + "/" + runtime.GOARCH + ")",
		"Authorization": "Bearer " + fakeToken,
		"Content-Type":  "",
		"Cookie":        "",
	}
	for name, value := range want {
		if asked.Header.Get(name) != value {
			t.Errorf("%s = %q, want %q", name, asked.Header.Get(name), value)
		}
	}
	if asked.Method != http.MethodGet || asked.URL.RequestURI() != "/api/x?a=1" {
		t.Errorf("%s %s", asked.Method, asked.URL)
	}
}

func TestCallerHeaders(t *testing.T) {
	server := serve(t, nil)
	tokens := &fakeTokens{current: fakeToken}
	header := http.Header{"accept": {"text/csv"}, "Authorization": {"Basic abcdef"}, "X-Extra": {"1"}}
	if _, err := do(clientFor(server, tokens), Request{Method: "POST", Path: "/x", Header: header, Body: []byte("a,b")}); err != nil {
		t.Fatal(err)
	}
	asked := server.seen[0]
	if asked.Header.Get("Accept") != "text/csv" || asked.Header.Get("Authorization") != "Basic abcdef" || tokens.asked != 0 ||
		asked.Header.Get("Content-Type") != "application/json" || asked.Header.Get("X-Extra") != "1" || server.bodys[0] != "a,b" {
		t.Errorf("%v, asked %d", asked.Header, tokens.asked)
	}
	if len(header) != 3 {
		t.Error("Do changed the caller's headers")
	}
	for _, bad := range []Request{
		{Path: "/x", Header: http.Header{"host": {"evil.test"}}},
		{Path: "/x", Header: http.Header{"X A": {"1"}}},
		{Path: "/x", Header: http.Header{"X-A": {"1\r\nX-B: 2"}}},
		{Path: "/x", Method: "GE T"},
		{Path: "//evil.test"},
	} {
		got, err := do(clientFor(server, NoToken{}), bad)
		if got != nil || failure(t, err).Code != clierr.Usage {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if server.hits() != 1 {
		t.Errorf("%d requests", server.hits())
	}
}

func TestTokenGoesOnlyToPlatformHosts(t *testing.T) {
	apiServer, integrations, iam := serve(t, nil), serve(t, nil), serve(t, nil)
	tokens := &fakeTokens{current: fakeToken}
	client := New(Options{Hosts: config.Hosts{API: apiServer.URL, Integrations: integrations.URL, IAM: iam.URL}, Tokens: tokens})
	for _, r := range []Request{{Path: "/api/x"}, {Path: "/api/channel-manager/ping"}, {Path: "/oauth2/token", Host: IAMHost}} {
		if _, err := do(client, r); err != nil {
			t.Fatal(err)
		}
	}
	if apiServer.seen[0].Header.Get("Authorization") == "" || integrations.seen[0].Header.Get("Authorization") == "" {
		t.Error("a platform host got no token")
	}
	if got := iam.seen[0].Header.Get("Authorization"); got != "" || tokens.asked != 2 {
		t.Errorf("iam got %q, source asked %d times", got, tokens.asked)
	}
}

func TestNoTokenAndTokenFailures(t *testing.T) {
	server := serve(t, nil)
	if _, err := do(clientFor(server, nil), Request{Path: "/x"}); err != nil || server.seen[0].Header.Get("Authorization") != "" {
		t.Errorf("%v %v", err, server.seen[0].Header)
	}
	broken := &clierr.Error{Code: clierr.AuthRequired, Title: "Log in", Detail: "run wink auth login"}
	if _, err := do(clientFor(server, &fakeTokens{err: broken}), Request{Path: "/x"}); !errors.Is(err, broken) {
		t.Errorf("err = %v", err)
	}
	_, err := do(clientFor(server, &fakeTokens{current: "bad\nfake-token"}), Request{Path: "/x"})
	if err == nil || strings.Contains(err.Error(), "fake-token") || server.hits() != 1 {
		t.Errorf("err = %v, %d requests", err, server.hits())
	}
}

func TestUnauthorizedRefreshesOnce(t *testing.T) {
	always := func(w http.ResponseWriter, _ *http.Request, _ int) { w.WriteHeader(http.StatusUnauthorized) }
	once := func(w http.ResponseWriter, _ *http.Request, hit int) {
		if hit == 1 {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}
	for _, method := range []string{"GET", "POST"} {
		server, tokens := serve(t, once), &fakeTokens{current: fakeToken, next: newToken}
		got, err := do(clientFor(server, tokens), Request{Method: method, Path: "/x", Body: []byte("payload")})
		if err != nil || got.Status != 200 || server.hits() != 2 || server.bodys[1] != "payload" ||
			server.seen[1].Header.Get("Authorization") != "Bearer "+newToken || len(tokens.refreshes) != 1 || tokens.refreshes[0] != fakeToken {
			t.Errorf("%s: %v, %d hits, %v", method, err, server.hits(), tokens.refreshes)
		}
	}
	tests := []struct {
		name      string
		next      string
		request   Request
		hits      int
		refreshes int
	}{
		{"still rejected", newToken, Request{Path: "/x"}, 2, 1},
		{"no new token", "", Request{Path: "/x"}, 1, 1},
		{"the same token", fakeToken, Request{Path: "/x"}, 1, 1},
		{"the caller's own credential", newToken, Request{Path: "/x", Header: http.Header{"Authorization": {"Bearer mine-1234"}}}, 1, 0},
		{"iam", newToken, Request{Path: "/x", Host: IAMHost}, 1, 0},
	}
	for _, tt := range tests {
		server, tokens := serve(t, always), &fakeTokens{current: fakeToken, next: tt.next}
		got, err := do(clientFor(server, tokens), tt.request)
		if got == nil || got.Status != 401 || failure(t, err).Code != clierr.AuthRequired || server.hits() != tt.hits || len(tokens.refreshes) != tt.refreshes {
			t.Errorf("%s: %v, %d hits, %v", tt.name, err, server.hits(), tokens.refreshes)
		}
	}
}

func redirectTo(status int, location string) func(http.ResponseWriter, *http.Request, int) {
	return func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("Location", location)
		w.WriteHeader(status)
	}
}

func TestRedirects(t *testing.T) {
	followed := serve(t, func(w http.ResponseWriter, r *http.Request, _ int) {
		if r.URL.Path == "/a" {
			redirectTo(302, "/b?x=1")(w, r, 0)
		}
	})
	got, err := do(clientFor(followed, &fakeTokens{current: fakeToken}), Request{Path: "/a"})
	if err != nil || got.Status != 200 || followed.hits() != 2 || followed.seen[1].URL.RequestURI() != "/b?x=1" ||
		followed.seen[1].Header.Get("Authorization") == "" {
		t.Fatalf("%v, %d hits", err, followed.hits())
	}

	other := serve(t, nil)
	otherURL, _ := url.Parse(other.URL)
	for name, location := range map[string]string{
		"another port":      other.URL + "/b",
		"another name":      "http://localhost:" + otherURL.Port() + "/b",
		"another scheme":    "https://" + otherURL.Host + "/b",
		"protocol relative": "//" + otherURL.Host + "/b",
		"unreadable":        "http://%zz?token=abcdef",
		"not a web address": "ftp://example.test/",
	} {
		server := serve(t, redirectTo(302, location))
		got, err := do(clientFor(server, &fakeTokens{current: fakeToken}), Request{Path: "/a"})
		if got == nil || got.Status != 302 || failure(t, err).Code != clierr.General || server.hits() != 1 || strings.Contains(err.Error(), "abcdef") {
			t.Errorf("%s: %v, %d hits", name, err, server.hits())
		}
	}
	userInfo := serve(t, nil)
	userInfo.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectTo(307, "http://u:p@"+r.Host+"/b")(w, r, 0)
	})
	if _, err := do(clientFor(userInfo, NoToken{}), Request{Path: "/a"}); err == nil || strings.Contains(err.Error(), "u:p") {
		t.Errorf("user info: %v", err)
	}
	for _, method := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		server := serve(t, redirectTo(307, "/b"))
		if _, err := do(clientFor(server, NoToken{}), Request{Method: method, Path: "/a"}); err == nil || server.hits() != 1 {
			t.Errorf("%s: %v, %d hits", method, err, server.hits())
		}
	}
	loop := serve(t, redirectTo(302, "/a"))
	if _, err := do(clientFor(loop, NoToken{}), Request{Path: "/a"}); err == nil || loop.hits() != 6 {
		t.Errorf("loop: %v, %d hits", err, loop.hits())
	}
	if other.hits() != 0 {
		t.Errorf("another server was contacted %d times", other.hits())
	}
}

func problem(status int, contentType, body string) func(http.ResponseWriter, *http.Request, int) {
	return func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestProblemErrors(t *testing.T) {
	for status, code := range map[int]int{400: 2, 401: 3, 403: 4, 404: 5, 409: 1, 422: 2, 429: 6, 500: 7, 503: 7, 304: 1} {
		server := serve(t, problem(status, "application/problem+json", `{"title":"T","detail":"D","status":999}`))
		got, err := do(clientFor(server, NoToken{}), Request{Method: "POST", Path: "/x"})
		e := failure(t, err)
		if got == nil || got.Status != status || e.Code != code || e.Status != status {
			t.Errorf("%d: %+v", status, e)
		}
		if status != 304 && (e.Title != "T" || e.Detail != "D") {
			t.Errorf("%d: %+v", status, e)
		}
	}

	tests := []struct {
		name, contentType, body string
		status                  int
		want                    clierr.Error
	}{
		{"validation", "application/problem+json",
			`{"type":"t","title":"Bad Request","status":400,"detail":"Validation failed","timestamp":1,"name":"blank","code":"too long","requestId":"r1","n":3}`, 400,
			clierr.Error{Title: "Bad Request", Detail: "Validation failed", RequestID: "r1", Fields: map[string]string{"name": "blank", "code": "too long"}}},
		{"domain code", "application/json; charset=utf-8", `{"title":"T","detail":"No access","code":"channel.denied","arguments":["a"]}`, 403,
			clierr.Error{Title: "T", Detail: "No access", Reason: "channel.denied"}},
		{"code and fields", "application/problem+json", `{"title":"T","detail":"Rate is invalid","code":"rate.invalid","price":"negative"}`, 422,
			clierr.Error{Title: "T", Detail: "Rate is invalid", Reason: "rate.invalid", Fields: map[string]string{"price": "negative"}}},
		{"no fields on other statuses", "application/problem+json", `{"title":"T","detail":"D","extra":"x"}`, 404,
			clierr.Error{Title: "T", Detail: "D"}},
		{"title only", "application/problem+json", `{"title":"Gone away"}`, 404, clierr.Error{Title: "Gone away", Detail: "Gone away"}},
		{"detail only", "application/problem+json", `{"detail":"why"}`, 404, clierr.Error{Title: "Not Found", Detail: "why"}},
		{"html", "text/html", "<html>secret internals</html>", 502, clierr.Error{Title: "Bad Gateway", Detail: "Bad Gateway"}},
		{"broken json", "application/problem+json", `{"title":`, 500, clierr.Error{Title: "Internal Server Error", Detail: "Internal Server Error"}},
		{"other json", "application/json", `{"message":"x"}`, 500, clierr.Error{Title: "Internal Server Error", Detail: "Internal Server Error"}},
		{"unnamed status", "text/plain", "x", 599, clierr.Error{Title: "HTTP 599", Detail: "HTTP 599"}},
	}
	for _, tt := range tests {
		server := serve(t, problem(tt.status, tt.contentType, tt.body))
		_, err := do(clientFor(server, NoToken{}), Request{Method: "POST", Path: "/x"})
		e := failure(t, err)
		if e.Title != tt.want.Title || e.Detail != tt.want.Detail || e.Reason != tt.want.Reason || e.RequestID != tt.want.RequestID ||
			len(e.Fields) != len(tt.want.Fields) {
			t.Errorf("%s: %+v", tt.name, e)
		}
		for name, message := range tt.want.Fields {
			if e.Fields[name] != message {
				t.Errorf("%s: field %s = %q", tt.name, name, e.Fields[name])
			}
		}
	}
}

func TestNoSecretInTraceOrError(t *testing.T) {
	echo := func(w http.ResponseWriter, r *http.Request, hit int) {
		sent := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if hit == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Set-Cookie", "s="+sent)
		w.Header().Set("X-Echo", sent)
		w.Header().Set("Location", "/next?access_token="+sent)
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"title":"` + sent + `","detail":"got ` + fakeToken + ` then ` + sent + `","code":"` + sent + `","requestId":"` + sent + `","` + sent + `":"` + sent + `"}`)) //nolint:gosec // a test server echoing on purpose
	}
	server := serve(t, echo)
	var trace bytes.Buffer
	client := New(Options{Hosts: config.Hosts{API: server.URL}, Tokens: &fakeTokens{current: fakeToken, next: newToken}, Debug: &trace})
	_, err := do(client, Request{Path: "/x/" + fakeToken, Query: url.Values{"q": {fakeToken}, "api_key": {"k-98765"}}})
	e := failure(t, err)
	shown := trace.String() + e.Title + e.Detail + e.Reason + e.RequestID
	for name, message := range e.Fields {
		shown += name + message
	}
	for _, secret := range []string{fakeToken, newToken, "k-98765"} {
		if strings.Contains(shown, secret) {
			t.Errorf("%s shown in:\n%s", secret, shown)
		}
	}
	for _, part := range []string{"> GET " + server.URL, "> Authorization: [redacted]", "< 401", "< 400", "< Set-Cookie: [redacted]", "* "} {
		if !strings.Contains(trace.String(), part) {
			t.Errorf("trace lacks %q:\n%s", part, trace.String())
		}
	}
}

func TestNetworkErrorsNameTheTargetWithoutItsQuery(t *testing.T) {
	server := serve(t, nil)
	server.Close()
	got, err := do(clientFor(server, &fakeTokens{current: fakeToken}), Request{Method: "POST", Path: "/x", Query: url.Values{"q": {"hidden-value"}}})
	e := failure(t, err)
	if got != nil || e.Code != clierr.General || e.Title != "Network error" || !strings.Contains(e.Detail, "POST "+server.URL+"/x: ") ||
		strings.Contains(e.Detail, "hidden-value") {
		t.Errorf("%v, %+v", got, e)
	}
}
