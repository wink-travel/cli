package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

type reply struct {
	status int
	body   string
}

// server is a fake authorization server that answers from a list, repeating the last answer.
type server struct {
	*httptest.Server
	forms   []map[string]string
	paths   []string
	headers []http.Header
}

func fake(t *testing.T, replies ...reply) (*server, *api.Client) {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		form := map[string]string{}
		for name := range r.PostForm {
			form[name] = r.PostForm.Get(name)
		}
		s.forms = append(s.forms, form)
		s.paths = append(s.paths, r.Method+" "+r.URL.Path)
		s.headers = append(s.headers, r.Header.Clone())
		answer := replies[min(len(s.forms), len(replies))-1]
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(answer.status)
		_, _ = io.WriteString(w, strings.ReplaceAll(answer.body, "$ISSUER", s.URL))
	}))
	t.Cleanup(s.Close)
	return s, api.New(api.Options{Hosts: config.Hosts{API: s.URL, Integrations: s.URL, IAM: s.URL}})
}

const goodCode = `{"device_code":"fake-device-code-123","user_code":"BCDF-GHJK","verification_uri":"$ISSUER/activate",
"verification_uri_complete":"$ISSUER/activate?user_code=BCDF-GHJK","expires_in":300,"interval":7}`

func TestDefaultScopes(t *testing.T) {
	scopes := DefaultScopes()
	if len(scopes) != 27 {
		t.Fatalf("%d scopes", len(scopes))
	}
	for _, want := range []string{"account.read", "inventory.write", "booking.remove", "payment.read", "accounting.remove"} {
		if !slices.Contains(scopes, want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, scope := range scopes {
		if strings.HasPrefix(scope, "mcp.") || strings.HasPrefix(scope, "administrator.") || scope == "openid" {
			t.Errorf("%s must not be asked for", scope)
		}
	}
}

func TestCleanScopes(t *testing.T) {
	got, dropped, err := CleanScopes([]string{" booking.read ", "OpenID", "", "booking.read", "account.write openid"})
	if err != nil || !dropped || !slices.Equal(got, []string{"booking.read", "account.write"}) {
		t.Errorf("%v, %v, %v", got, dropped, err)
	}
	got, dropped, err = CleanScopes([]string{"booking.read"})
	if err != nil || dropped || len(got) != 1 {
		t.Errorf("%v, %v, %v", got, dropped, err)
	}
	for _, empty := range [][]string{{}, {""}, {"openid"}, {" ", "openid"}} {
		if _, _, err := CleanScopes(empty); err == nil || clierr.CodeOf(err) != clierr.Usage {
			t.Errorf("%q: %v", empty, err)
		}
	}
}

func TestRequestCode(t *testing.T) {
	s, client := fake(t, reply{200, goodCode})
	code, err := RequestCode(context.Background(), client, s.URL, []string{"a.read", "b.write"})
	if err != nil {
		t.Fatal(err)
	}
	want := Code{
		DeviceCode: "fake-device-code-123", UserCode: "BCDF-GHJK", VerificationURI: s.URL + "/activate",
		VerificationURIComplete: s.URL + "/activate?user_code=BCDF-GHJK", Interval: 7 * time.Second, ExpiresIn: 300 * time.Second,
	}
	if code != want {
		t.Errorf("%#v", code)
	}
	if s.paths[0] != "POST /oauth2/device_authorization" || s.forms[0]["client_id"] != "wink-cli" || s.forms[0]["scope"] != "a.read b.write" ||
		len(s.forms[0]) != 2 || s.headers[0].Get("Content-Type") != "application/x-www-form-urlencoded" || s.headers[0].Get("Authorization") != "" {
		t.Errorf("%v %v %v", s.paths, s.forms, s.headers)
	}
}

func TestRequestCodeTimes(t *testing.T) {
	for body, want := range map[string][2]time.Duration{
		`"expires_in":600`:                                  {5 * time.Second, 600 * time.Second},
		`"expires_in":600,"interval":0`:                     {5 * time.Second, 600 * time.Second},
		`"expires_in":600,"interval":-3`:                    {5 * time.Second, 600 * time.Second},
		`"expires_in":999999999999,"interval":999999999999`: {time.Minute, 30 * time.Minute},
	} {
		s, client := fake(t, reply{200, `{"device_code":"d","user_code":"u","verification_uri":"$ISSUER/a","verification_uri_complete":"$ISSUER/a?u",` + body + "}"})
		code, err := RequestCode(context.Background(), client, s.URL, []string{"a.read"})
		if err != nil || code.Interval != want[0] || code.ExpiresIn != want[1] {
			t.Errorf("%s: %v, %v, %v", body, code.Interval, code.ExpiresIn, err)
		}
	}
}

func TestRequestCodeRefuses(t *testing.T) {
	answer := func(userCode, address string, rest string) reply {
		return reply{200, `{"device_code":"d","user_code":"` + userCode + `","verification_uri":"` + address + `","verification_uri_complete":"` + address + `","expires_in":300` + rest + "}"}
	}
	good := "$ISSUER/activate"
	tests := map[string]reply{
		"another server":     answer("u", "http://evil.test/activate", ""),
		"another port":       answer("u", "http://127.0.0.1:1/activate", ""),
		"another scheme":     answer("u", "javascript:alert(1)", ""),
		"a file":             answer("u", "file:///etc/passwd", ""),
		"relative":           answer("u", "/activate", ""),
		"user information":   {200, ""},
		"control characters": answer("a\\u001b[2J", good, ""),
		"no user code":       answer("", good, ""),
		"no device code":     {200, `{"user_code":"u","verification_uri":"$ISSUER/a","verification_uri_complete":"$ISSUER/a","expires_in":300}`},
		"no expiry":          {200, `{"device_code":"d","user_code":"u","verification_uri":"$ISSUER/a","verification_uri_complete":"$ISSUER/a"}`},
		"negative expiry":    {200, `{"device_code":"d","user_code":"u","verification_uri":"$ISSUER/a","verification_uri_complete":"$ISSUER/a","expires_in":-1}`},
		"not json":           {200, "<html>"},
		"newline in address": answer("u", good+"\\nx", ""),
	}
	for name, answer := range tests {
		s, client := fake(t, answer)
		if name == "user information" {
			answer.body = strings.Replace(goodCode, "$ISSUER/activate\"", strings.Replace(s.URL, "://", "://u:p@", 1)+"/activate\"", 1)
			s2, client2 := fake(t, answer)
			s, client = s2, client2
		}
		code, err := RequestCode(context.Background(), client, s.URL, []string{"a.read"})
		if err == nil || code != (Code{}) || clierr.CodeOf(err) != clierr.General {
			t.Errorf("%s: %#v, %v", name, code, err)
		}
	}
}

func TestRequestCodeErrors(t *testing.T) {
	s, client := fake(t, reply{400, `{"error":"invalid_scope","error_description":"no such scope\u001b[2J"}`})
	_, err := RequestCode(context.Background(), client, s.URL, []string{"x.y"})
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Code != clierr.General || !strings.Contains(typed.Detail, "invalid_scope") ||
		!strings.Contains(typed.Detail, "no such scope") || strings.Contains(typed.Detail, "\x1b") {
		t.Errorf("%v", err)
	}
	s, client = fake(t, reply{503, ""})
	if _, err := RequestCode(context.Background(), client, s.URL, []string{"x.y"}); clierr.CodeOf(err) != clierr.ServerError {
		t.Errorf("%v", err)
	}
}

// A rate limit or a failure of the server keeps its own exit code, whatever the body says.
func TestRequestCodeKeepsTheCodeOfARateLimitOrAServerFailure(t *testing.T) {
	for status, want := range map[int]int{429: clierr.RateLimited, 500: clierr.ServerError, 502: clierr.ServerError, 503: clierr.ServerError} {
		s, client := fake(t, reply{status, `{"error":"Too Many Requests"}`})
		_, err := RequestCode(context.Background(), client, s.URL, []string{"x.y"})
		if got := clierr.CodeOf(err); got != want {
			t.Errorf("%d: exit %d, want %d (%v)", status, got, want, err)
		}
	}
	// Any other refusal that names an OAuth error is still a general one.
	s, client := fake(t, reply{400, `{"error":"invalid_scope"}`})
	_, err := RequestCode(context.Background(), client, s.URL, []string{"x.y"})
	if clierr.CodeOf(err) != clierr.General || !strings.Contains(err.Error(), "invalid_scope") {
		t.Errorf("%v", err)
	}
}

func jwt(claims string) string {
	return "header." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".signature"
}

func TestIdentityOf(t *testing.T) {
	got := IdentityOf(jwt(`{"user_id":"u-1","username":"a@example.test","full_name":"Alice"}`))
	if got != (Identity{"u-1", "a@example.test", "Alice"}) {
		t.Errorf("%+v", got)
	}
	for _, token := range []string{"", "opaque", "a.b", "a.!!!.c", jwt("[1]"), jwt("x")} {
		if got := IdentityOf(token); got != (Identity{}) {
			t.Errorf("%q: %+v", token, got)
		}
	}
}
