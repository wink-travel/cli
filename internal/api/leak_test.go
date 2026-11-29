package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
)

const mixedToken = "eyFake.ToKen-AbCdEf" //nolint:gosec // an obvious fake

// shownBy runs one request against handler and returns everything a person would see.
func shownBy(t *testing.T, handler func(http.ResponseWriter, *http.Request, int)) string {
	t.Helper()
	server := serve(t, handler)
	var trace bytes.Buffer
	client := New(Options{Hosts: config.Hosts{API: server.URL}, Tokens: &fakeTokens{current: mixedToken}, Debug: &trace})
	_, err := do(client, Request{Path: "/x"})
	if err == nil {
		return trace.String()
	}
	e := failure(t, err)
	shown := fmt.Sprint(e.Title, "\n", e.Detail, "\n", e.Reason, "\n", e.RequestID, "\n")
	for name, message := range e.Fields {
		shown += name + ": " + message + "\n"
	}
	// As a text error shows it, and as written.
	return trace.String() + shown + output.Sanitize(shown)
}

func assertHidden(t *testing.T, name, shown string) {
	t.Helper()
	if strings.Contains(strings.ToLower(shown), strings.ToLower(mixedToken)) {
		t.Errorf("%s: the token is shown:\n%s", name, shown)
	}
}

// A control character inside an echo is removed on the way to the screen, putting the token back.
func TestATokenSplitByHiddenCharactersStaysHidden(t *testing.T) {
	for _, split := range []string{"\x01", "\u202e", "\u009b", "\x7f"} {
		echo := mixedToken[:6] + split + mixedToken[6:]
		body, err := json.Marshal(map[string]string{"title": echo, "detail": "d " + echo, "requestId": echo, "code": echo, echo: echo})
		if err != nil {
			t.Fatal(err)
		}
		shown := shownBy(t, problem(400, "application/problem+json", string(body)))
		assertHidden(t, fmt.Sprintf("%q", split), shown)
		if !strings.Contains(shown, "[redacted]") {
			t.Errorf("%q: nothing was blanked:\n%s", split, shown)
		}
	}
}

// Text that holds no secret keeps every character for the output layer to deal with.
func TestHiddenCharactersAreLeftWhereThereIsNoSecret(t *testing.T) {
	r := &redactor{}
	r.secret(mixedToken)
	if got := r.text("a\x01b\nc"); got != "a\x01b\nc" {
		t.Errorf("%q", got)
	}
}

// net/http changes the case of header names.
func TestATokenInAHeaderNameStaysHidden(t *testing.T) {
	shown := shownBy(t, func(w http.ResponseWriter, _ *http.Request, _ int) {
		w.Header().Set("x-"+mixedToken, "1")
		w.Header().Set("X-Echo", strings.ToUpper(mixedToken))
	})
	assertHidden(t, "header name", shown)
}

func encodeEveryByte(s string) string {
	var encoded strings.Builder
	for _, b := range []byte(s) {
		fmt.Fprintf(&encoded, "%%%02X", b)
	}
	return encoded.String()
}

func TestAnEncodedTokenInALocationStaysHidden(t *testing.T) {
	hidden := encodeEveryByte(mixedToken)
	for name, location := range map[string]string{
		"path":        "/n/" + hidden,
		"query value": "/n?q=" + hidden,
		"query name":  "/n?" + hidden + "=1",
		"opaque":      "mailto:" + hidden,
		"elsewhere":   "http://evil.test/" + hidden,
	} {
		shown := shownBy(t, func(w http.ResponseWriter, r *http.Request, hit int) {
			if hit == 1 {
				redirectTo(302, location)(w, r, hit)
			}
		})
		decoded, err := url.PathUnescape(shown)
		if err != nil {
			decoded = shown
		}
		assertHidden(t, name, decoded)
		if strings.Contains(shown, hidden) {
			t.Errorf("%s: shown encoded:\n%s", name, shown)
		}
	}
}

// Characters that take no room on screen would let a token be read, and copied, through the blanking.
func TestATokenSplitByInvisibleCharactersStaysHidden(t *testing.T) {
	for _, split := range []string{"\u200b", "\u200e", "\u061c", "\u00ad", "\u2060", "\ufeff", "\ufe0f", "\u034f", "\u115f"} {
		r := &redactor{}
		r.secret(mixedToken)
		got := r.text("got " + mixedToken[:6] + split + mixedToken[6:] + " back")
		if got != "got [redacted] back" {
			t.Errorf("%q: %q", split, got)
		}
	}
	r := &redactor{}
	r.secret(mixedToken)
	if kept := "family \U0001F468\u200d\U0001F469"; r.text(kept) != kept {
		t.Errorf("text without a secret changed: %q", r.text(kept))
	}
}

func TestASplitSecretHoldingAShorterOneIsBlankedWhole(t *testing.T) {
	r := &redactor{}
	r.secret("abcdef-123456-uvwxyz")
	r.secret("123456")
	if got := r.text("abcdef-\x01123456-uvwxyz"); got != "[redacted]" {
		t.Errorf("%q", got)
	}
}

func TestACredentialAfterATabIsRemembered(t *testing.T) {
	for _, value := range []string{"Bearer\tcaller-secret-1", "Bearer  \t caller-secret-1"} {
		r := &redactor{}
		r.secret(value)
		if got := r.text("echo caller-secret-1"); got != "echo [redacted]" {
			t.Errorf("%q: %q", value, got)
		}
	}
}
