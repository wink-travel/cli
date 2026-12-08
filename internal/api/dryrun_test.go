package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/config"
)

// refusingTokens fails the test when the login is asked for a token.
type refusingTokens struct{ t *testing.T }

func (r refusingTokens) Token(context.Context) (string, error) {
	r.t.Helper()
	r.t.Error("a dry run asked the login for a token")
	return "", nil
}

func (r refusingTokens) Refresh(context.Context, string) (string, error) {
	r.t.Error("a dry run refreshed the login")
	return "", nil
}

// dryClient is a client in a dry run, against a server that fails the test on any request.
func dryClient(t *testing.T) (*Client, *recorder) {
	t.Helper()
	rec := serve(t, func(http.ResponseWriter, *http.Request, int) { t.Error("a dry run sent a request") })
	hosts := config.Hosts{API: rec.URL, Integrations: rec.URL, IAM: rec.URL}
	return New(Options{Hosts: hosts, Version: "0.0.0-test", Tokens: refusingTokens{t}, DryRun: true}), rec
}

func wouldSend(t *testing.T, c *Client, r Request) *WouldSend {
	t.Helper()
	response, err := c.Do(context.Background(), r)
	var would *WouldSend
	if response != nil || !errors.As(err, &would) {
		t.Fatalf("%+v, %v: want the request that would be sent", response, err)
	}
	return would
}

func TestDryRunSendsNothing(t *testing.T) {
	c, rec := dryClient(t)
	for method, body := range map[string]string{"GET": "", "POST": `{"a":1}`, "PUT": `{"a":2}`, "PATCH": `{"a":3}`, "DELETE": ""} {
		would := wouldSend(t, c, Request{Method: method, Path: "/api/things/x", Query: map[string][]string{"size": {"3"}}, Body: []byte(body)})
		if would.Method != method || !strings.HasSuffix(would.URL, "/api/things/x?size=3") || string(would.Body) != body {
			t.Errorf("%s: %+v", method, would)
		}
	}
	if rec.hits() != 0 {
		t.Errorf("%d requests", rec.hits())
	}
	if !strings.Contains((&WouldSend{}).Error(), "nothing was sent") {
		t.Error("the error does not say so")
	}
}

func TestDryRunHeaders(t *testing.T) {
	c, _ := dryClient(t)
	got := wouldSend(t, c, Request{Method: "POST", Path: "/api/things", Body: []byte("{}")})
	want := map[string]string{
		"Accept": "application/json", "Wink-Version": "2.0", "Content-Type": "application/json", "Authorization": "Bearer [redacted]",
	}
	for name, value := range want {
		if got.Header.Get(name) != value {
			t.Errorf("%s: %q, want %q", name, got.Header.Get(name), value)
		}
	}
	if !strings.HasPrefix(got.Header.Get("User-Agent"), "wink-cli/0.0.0-test") {
		t.Errorf("User-Agent: %q", got.Header.Get("User-Agent"))
	}
	if without := wouldSend(t, c, Request{Path: "/api/things"}); without.Header.Get("Content-Type") != "" {
		t.Errorf("a content type without a body: %v", without.Header)
	}
	if iam := wouldSend(t, c, Request{Host: IAMHost, Path: "/realms/x/token"}); iam.Header.Get("Authorization") != "" {
		t.Errorf("the sign-in server is never sent the login: %v", iam.Header)
	}
}

func TestDryRunBlanksSecrets(t *testing.T) {
	c, _ := dryClient(t)
	header := http.Header{}
	header.Set("Authorization", "Bearer fake-own-token-7777")
	header.Set("Cookie", "s=fake-cookie-value")
	header.Set("X-Api-Key", "fake-api-key-value")
	header.Set("X-Note", "plain note")
	would := wouldSend(t, c, Request{Path: "/api/things", Header: header, Query: map[string][]string{"token": {"fake-query-secret"}, "size": {"3"}}})
	shown := would.URL + would.Error()
	for name, values := range would.Header {
		shown += name + strings.Join(values, ",")
	}
	for _, secret := range []string{"fake-own-token-7777", "fake-cookie-value", "fake-api-key-value", "fake-query-secret"} {
		if strings.Contains(shown, secret) {
			t.Errorf("%q is shown: %s", secret, shown)
		}
	}
	if would.Header.Get("X-Note") != "plain note" || !strings.Contains(would.URL, "size=3") {
		t.Errorf("what is not secret was blanked: %+v", would)
	}
}

// A credential that the caller put in the path is blanked too.
func TestDryRunBlanksTheCredentialInThePath(t *testing.T) {
	c, _ := dryClient(t)
	header := http.Header{"Authorization": {"Bearer fake-own-token-7777"}}
	would := wouldSend(t, c, Request{Path: "/api/x/fake-own-token-7777/y", Header: header})
	if strings.Contains(would.URL, "fake-own-token-7777") || !strings.Contains(would.URL, "/api/x/") {
		t.Errorf("%s", would.URL)
	}
}

// What is blanked in the path is a credential, and never the host or a word that only looks like one:
// a dry run is there to check the URL.
func TestDryRunKeepsTheHostAndThePath(t *testing.T) {
	c, rec := dryClient(t)
	header := http.Header{"Authorization": {"Bearer 127.0.0"}}
	would := wouldSend(t, c, Request{Path: "/api/extranet-things/x", Header: header, Query: map[string][]string{"keyword": {"extranet-things"}}})
	if !strings.HasPrefix(would.URL, rec.URL+"/api/extranet-things/x") {
		t.Errorf("the host or the path was blanked: %s", would.URL)
	}
	if strings.Contains(would.URL, "=extranet-things") {
		t.Errorf("the value of a secret parameter is shown: %s", would.URL)
	}
}

// A cookie's value on its own, as it may be put in the path, is a credential too.
func TestDryRunBlanksACookieValueInThePath(t *testing.T) {
	c, _ := dryClient(t)
	header := http.Header{"Cookie": {"session=fake-cookie-value-9999"}}
	would := wouldSend(t, c, Request{Path: "/api/x/fake-cookie-value-9999/y", Header: header})
	if strings.Contains(would.URL, "fake-cookie-value-9999") || !strings.Contains(would.URL, "/api/x/") {
		t.Errorf("%s", would.URL)
	}
}

func TestDryRunStillRefuses(t *testing.T) {
	c, _ := dryClient(t)
	for name, r := range map[string]Request{
		"method":  {Method: "BAD METHOD", Path: "/api/x"},
		"dots":    {Path: "/api/../x"},
		"control": {Path: "/api/x", Header: http.Header{"X-A": {"a\nb"}}},
	} {
		_, err := c.Do(context.Background(), r)
		var would *WouldSend
		if err == nil || errors.As(err, &would) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestNotADryRun(t *testing.T) {
	rec := serve(t, func(w http.ResponseWriter, _ *http.Request, _ int) { w.WriteHeader(http.StatusNoContent) })
	c := New(Options{Hosts: config.Hosts{API: rec.URL}, Tokens: &fakeTokens{current: fakeToken}})
	if _, err := c.Do(context.Background(), Request{Method: "DELETE", Path: "/api/x"}); err != nil || rec.hits() != 1 {
		t.Errorf("%v, %d", err, rec.hits())
	}
}
