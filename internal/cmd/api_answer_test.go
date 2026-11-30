package cmd

import (
	"net/http"
	"strings"
	"testing"
)

func TestAPIInclude(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	e.answer = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Add("Set-Cookie", "s=fake-cookie-secret")
		w.Header().Set("X-Odd", "a\u202eb")
		if r.URL.Path == "/api/no" {
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}
	got := wink(t, env, "api", "/api/yes", "-i")
	head, body, found := strings.Cut(got.stdout, "\n\n")
	if !found || !strings.HasPrefix(head, "HTTP 200 OK\n") || !strings.Contains(head, "Set-Cookie: [redacted]") ||
		!strings.Contains(head, "X-Odd: ab") || strings.Contains(got.stdout, "fake-cookie-secret") || !strings.Contains(body, `"ok": true`) {
		t.Errorf("%q", got.stdout)
	}
	failed := callAPI(env, "/api/no", "--include")
	if failed.code != 5 || !strings.HasPrefix(failed.stdout, "HTTP 404 Not Found\n") || strings.Contains(failed.stdout, `"ok"`) {
		t.Errorf("%+v", failed)
	}
}

func TestAPIStatuses(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for status, code := range map[int]int{400: 2, 422: 2, 401: 3, 403: 4, 404: 5, 409: 1, 429: 6, 500: 7, 502: 7} {
		e.answers(status, "application/problem+json", `{"title":"Fake problem","detail":"it failed"}`)
		failsWith(t, callAPI(env, "/api/x", "-X", "POST", "-H", ownAuth), code, "it failed")
	}
}

func TestAPIOtherAnswers(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	const csv, binary = "a,b\n1,\x1b[31m2\n", "%PDF\x00\xff\x01"
	for _, content := range []string{csv, binary, "{not json"} {
		kind := "application/octet-stream"
		if content == "{not json" {
			kind = "application/json"
		}
		e.answers(200, kind, content)
		if got := wink(t, env, "api", "/api/x"); got.stdout != content {
			t.Errorf("piped: %q", got.stdout)
		}
	}
	e.answers(200, "text/csv", csv)
	if got := invokeWith(true, env, "api", "/api/x"); got.code != 0 || got.stdout != "a,b\n1,[31m2\n" {
		t.Errorf("terminal: %+v", got)
	}
	e.answers(200, "application/pdf", binary)
	failsWith(t, invokeWith(true, env, "api", "/api/x"), 1, "redirect")
	e.answers(204, "application/json", "")
	if got := wink(t, env, "api", "/api/x", "--jq", ".a"); got.stdout != "" {
		t.Errorf("%q", got.stdout)
	}
	for _, kind := range []string{"application/problem+json", "application/vnd.x+json; charset=UTF-8"} {
		e.answers(200, kind, `{"a":"found"}`)
		if got := wink(t, env, "api", "/api/x", "--jq", ".a"); got.stdout != "found\n" {
			t.Errorf("%s: %q", kind, got.stdout)
		}
	}
}

func TestAPIAnswerThatCannotBeShown(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, tt := range []struct {
		kind, body string
		args       []string
	}{
		{"application/json", `{"a":"text"}`, []string{"--jq", ".a.b"}},
		{"application/json", `[{"a":1}]`, []string{"--columns", "bogus"}},
		{"application/json", `{"a":1}`, []string{"--template", "{{.nope}}"}},
		{"text/csv", "a,b\n", []string{"--jq", "."}},
		{"text/csv", "a,b\n", []string{"-o", "json"}},
	} {
		e.answers(201, tt.kind, tt.body)
		before := len(e.seen)
		failsWith(t, callAPI(env, append([]string{"/api/x", "-X", "POST"}, tt.args...)...), 1, "sent", "201")
		if len(e.seen) != before+1 {
			t.Errorf("%v: %d requests", tt.args, len(e.seen)-before)
		}
	}
}

func TestAPIOutputFormats(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	const huge = "12345678901234567890"
	e.answers(200, "application/json", `{"big":`+huge+`,"name":"<x>"}`)
	for _, got := range []outcome{
		wink(t, env, "api", "/api/x"),
		wink(t, env, "api", "/api/x", "--jq", ".big"),
		wink(t, env, "api", "/api/x", "-o", "yaml"),
		wink(t, plus(env, "WINK_OUTPUT", "yaml"), "api", "/api/x"),
	} {
		if !strings.Contains(got.stdout, huge) {
			t.Errorf("%q", got.stdout)
		}
	}
	if got := wink(t, plus(env, "WINK_OUTPUT", "yaml"), "api", "/api/x"); !strings.HasPrefix(got.stdout, "big:") {
		t.Errorf("%q", got.stdout)
	}
	e.answers(200, "text/csv", "a,b\n")
	if got := wink(t, plus(env, "WINK_OUTPUT", "yaml"), "api", "/api/x"); got.stdout != "a,b\n" {
		t.Errorf("%q", got.stdout)
	}
}
