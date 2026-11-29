package api

import (
	"bytes"
	"net/url"
	"strings"
	"testing"
)

func TestRedactor(t *testing.T) {
	r := &redactor{}
	r.secret("Bearer fake-token-123")
	r.secret("other-secret")
	r.secret("")
	r.secret("abc")
	got := r.text("sent fake-token-123, Bearer fake-token-123 and other-secret; abc stays")
	if got != "sent [redacted], [redacted] and [redacted]; abc stays" {
		t.Errorf("text = %q", got)
	}
	u, err := url.Parse("https://user:pw@api.test/p/fake-token-123?access_token=1&code=2&apiKey=3&Signature=4&sessionId=5&page=6&q=other-secret#frag-secret")
	if err != nil {
		t.Fatal(err)
	}
	shown := r.url(u)
	for _, leak := range []string{"pw", "user", "fake-token", "other-secret", "frag", "=1", "=2", "=3", "=4", "=5"} {
		if strings.Contains(shown, leak) {
			t.Errorf("%q in %q", leak, shown)
		}
	}
	if !strings.Contains(shown, "page=6") || !strings.HasPrefix(shown, "https://api.test/p/%5Bredacted%5D?") {
		t.Errorf("url = %q", shown)
	}
	if u.User == nil || u.Fragment == "" {
		t.Error("url changed its argument")
	}
}

func TestRedactedHeaders(t *testing.T) {
	r := &redactor{}
	r.secret("fake-token-123")
	for _, name := range []string{
		"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Auth-Token", "Client-Secret",
		"X-Session-Id", "X-Signature", "X-Password", "WWW-Authenticate",
	} {
		if got := r.header(name, []string{"v1", "v2"}); got != "[redacted]" {
			t.Errorf("%s = %q", name, got)
		}
	}
	if got := r.header("Accept", []string{"application/json", "x fake-token-123"}); got != "application/json, x [redacted]" {
		t.Errorf("Accept = %q", got)
	}
	got := r.header("Location", []string{"https://u:p@evil.test/cb?code=abcdef#t"})
	if got != "https://evil.test/cb?code=%5Bredacted%5D" {
		t.Errorf("Location = %q", got)
	}
	if got := r.header("Location", []string{"/relative?token=abcdef"}); strings.Contains(got, "abcdef") {
		t.Errorf("relative Location = %q", got)
	}
	if got := r.header("Location", []string{"https://%zz?token=abcdef"}); got != "[redacted]" {
		t.Errorf("unreadable Location = %q", got)
	}
}

func TestTraceLinesAreSafe(t *testing.T) {
	var out bytes.Buffer
	r := &redactor{}
	r.secret("fake-token-123")
	trace := tracer{w: &out, r: r}
	trace.line("> ", "GET %s", "a\nb\x1b[2J fake-token-123")
	if out.String() != "> GET a b[2J [redacted]\n" {
		t.Errorf("%q", out.String())
	}
	tracer{r: r}.line("* ", "silent")
}
