package api

import (
	"bytes"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// cutOff answers with a status and then drops the connection part way through the body.
func cutOff(code int) func(http.ResponseWriter, *http.Request, int) {
	return func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(code)
		_, _ = w.Write([]byte(`{"title":"par`))
		w.(http.Flusher).Flush()
		drop(w, false)
	}
}

func TestACutOffResponseKeepsItsStatus(t *testing.T) {
	tests := []struct {
		method string
		status int
		hits   int
		code   int
		part   string
	}{
		{"GET", 404, 1, clierr.NotFound, "Not Found"},
		{"GET", 403, 1, clierr.Forbidden, "Forbidden"},
		{"GET", 503, 4, clierr.ServerError, "Service Unavailable"},
		{"PUT", 429, 4, clierr.RateLimited, "Too Many Requests"},
		{"PUT", 503, 1, clierr.ServerError, "Service Unavailable"},
		{"POST", 400, 1, clierr.Usage, "Bad Request"},
		{"GET", 200, 4, clierr.General, "200 OK"},
		{"POST", 201, 1, clierr.General, "201 Created"},
		{"DELETE", 200, 1, clierr.General, "200 OK"},
	}
	for _, tt := range tests {
		server := serve(t, cutOff(tt.status))
		client := clientFor(server, NoToken{})
		waits(client)
		got, err := do(client, Request{Method: tt.method, Path: "/x"})
		if got == nil {
			t.Errorf("%s %d: no response, %v", tt.method, tt.status, err)
			continue
		}
		e := failure(t, err)
		if got.Status != tt.status || len(got.Body) != 0 || e.Code != tt.code || server.hits() != tt.hits || !strings.Contains(e.Detail, tt.part) {
			t.Errorf("%s %d: %d hits, status %d, %+v", tt.method, tt.status, server.hits(), got.Status, e)
		}
	}
}

func TestARejectedTokenIsRefreshedThoughTheBodyWasCutOff(t *testing.T) {
	server := serve(t, func(w http.ResponseWriter, r *http.Request, hit int) {
		if hit == 1 {
			cutOff(401)(w, r, hit)
		}
	})
	if got, err := do(clientFor(server, &fakeTokens{current: fakeToken, next: newToken}), Request{Path: "/x"}); err != nil || got.Status != 200 {
		t.Errorf("%v %v", got, err)
	}
}

// A path is sent exactly as written, or not at all.
func TestAPathThatWouldBeRewrittenIsRefused(t *testing.T) {
	for _, path := range []string{"/api/x/a%3Bb/café", "/api/x/a%2Cb/{id}", "/a|b", "/a\"b", "/<x>"} {
		got, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err == nil || clierr.CodeOf(err) != clierr.Usage || !strings.Contains(err.Error(), "%XX") {
			t.Errorf("%q: sent as %v (%v)", path, got, err)
		}
	}
	for _, path := range []string{"/api/x/a%3Bb/caf%C3%A9", "/a%2Cb/%7Bid%7D", "/a;b,c:d@e!$&'()*+=-._~[1]"} {
		got, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err != nil || got.EscapedPath() != path {
			t.Errorf("%q: %v, %v", path, got, err)
		}
	}
}

func TestARefusedPathDoesNotRepeatItsSecrets(t *testing.T) {
	for _, path := range []string{"/x?access_token=abc123secret", "/x#abc123secret", "https://u:abc123secret@evil.test/x"} {
		_, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err == nil || strings.Contains(err.Error(), "abc123secret") {
			t.Errorf("%q: %v", path, err)
		}
	}
}

func TestSecretsFromQueriesAndCookiesStayHidden(t *testing.T) {
	const query, cookie, jar, redirected = "query-secret-123", "cookie-secret-456", "server-cookie-789", "redirect-secret-000"
	server := serve(t, func(w http.ResponseWriter, r *http.Request, hit int) {
		if hit == 1 {
			redirectTo(302, "/next?signature="+redirected)(w, r, hit)
			return
		}
		w.Header().Set("Set-Cookie", "s="+jar+"; Path=/")
		echo := query + " " + cookie + " " + jar + " " + redirected + " name"
		w.Header().Set("X-Echo", echo)
		problem(400, "application/problem+json", `{"title":"T","detail":"unknown `+echo+`"}`)(w, r, hit)
	})
	var trace bytes.Buffer
	client := New(Options{Hosts: config.Hosts{API: server.URL}, Debug: &trace, Timeout: time.Minute})
	_, err := do(client, Request{
		Path:   "/x",
		Query:  url.Values{"code": {query}, "sortKey": {"name"}},
		Header: http.Header{"Cookie": {"a=1; session=" + cookie}},
	})
	shown := trace.String() + failure(t, err).Detail
	for _, secret := range []string{query, cookie, jar, redirected} {
		if strings.Contains(shown, secret) {
			t.Errorf("%s shown in:\n%s", secret, shown)
		}
	}
	// A short value under a secret-sounding name is an ordinary word, and stays readable elsewhere.
	if !strings.Contains(failure(t, err).Detail, " name") {
		t.Errorf("%q", failure(t, err).Detail)
	}
}

// Only the whole value of a query parameter or cookie is a secret, and only when it is long.
func TestAmbientValuesDoNotBlankOrdinaryWords(t *testing.T) {
	r := &redactor{}
	r.query("sortKey=lastName+desc&searchKey=hotel+with+pool&otherKey=name++++")
	r.cookies(http.Header{"Cookie": {`c="sort name"`}})
	const text = "The description of the name, with pool and sort"
	if got := r.text(text); got != text {
		t.Errorf("%q", got)
	}
	if got := r.text("lastName desc / hotel with pool / sort name"); got != "[redacted] / [redacted] / [redacted]" {
		t.Errorf("%q", got)
	}
}

// url.ParseQuery drops a pair holding ";", but it is sent as written.
func TestAQuerySecretHoldingASemicolonIsRemembered(t *testing.T) {
	r := &redactor{}
	r.query("signature=redirsecret123;v=1&flag&api%5Fkey=escaped%20secret&token=%zzbroken-secret")
	for _, secret := range []string{"redirsecret123;v=1", "escaped secret", "escaped%20secret", "%zzbroken-secret"} {
		if got := r.text("bad " + secret); got != "bad [redacted]" {
			t.Errorf("%q: %q", secret, got)
		}
	}
}

func TestARefusedAddressDoesNotRepeatUserInformation(t *testing.T) {
	// Where a password can sit is not worth guessing: a refused path with an @ is not repeated.
	for _, path := range []string{
		"//u:hunter2secret@evil.test/x", "u:hunter2secret@evil.test/x", "https:/u:hunter2secret@evil.test/x",
		"https://u:hunter2secret#x@evil.test/", "https://u:hunter2secret?x@evil.test/",
		"/https://u:hunter2secret@evil.test/a b", "/ https://u:hunter2secret@evil.test", "/u:hunter2secret@evil.test/é",
		"/x?to=https://u:hunter2secret@evil.test", "https%3A%2F%2Fu%3Ahunter2secret%40evil.test", "/hunter2secret%40evil.test/a b",
	} {
		_, _, err := resolveURL(testHosts, AutoHost, path, nil)
		if err == nil || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%q: %v", path, err)
		}
	}
	if _, _, err := resolveURL(testHosts, AutoHost, "/users/a b", nil); err == nil || !strings.Contains(err.Error(), "/users/a b") {
		t.Errorf("an ordinary path should be shown: %v", err)
	}
}
