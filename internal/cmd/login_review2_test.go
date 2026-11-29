package cmd

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAServerThatCannotCheckIsNotSaidToRefuse(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	p.profileStatus = http.StatusServiceUnavailable
	got := login(ctxb, false, p.env(t, ""), "--timeout", "3s")
	if got.code != 7 || !strings.Contains(got.stderr, "could not check") || strings.Contains(got.stderr, "did not accept") {
		t.Errorf("503: %+v", got)
	}
	env := p.env(t, "")
	env["WINK_API_HOST"], env["WINK_INTEGRATIONS_HOST"] = "http://127.0.0.1:1", "http://127.0.0.1:1"
	got = login(ctxb, false, env, "--timeout", "2s")
	if got.code != 1 || !strings.Contains(got.stderr, "could not check") || strings.Contains(got.stderr, "did not accept") {
		t.Errorf("unreachable: %+v", got)
	}
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		p.profileStatus = status
		if got := login(ctxb, false, p.env(t, "")); !strings.Contains(got.stderr, "did not accept") {
			t.Errorf("%d: %+v", status, got)
		}
	}
}

func TestAnUnwritableConfigStopsBeforeAnyoneApproves(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("directory permissions do not stop writing here")
	}
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	managed := t.TempDir()
	target := filepath.Join(managed, "config.yaml")
	if err := os.WriteFile(target, []byte("profiles:\n  default:\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(managed, 0o500); err != nil { //nolint:gosec // loosened again below
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(managed, 0o700) }() //nolint:gosec // so that it can be removed
	got := login(ctxb, false, env)
	if got.code != 1 || len(p.requests) != 0 || !strings.Contains(got.stderr, "cannot be written") {
		t.Errorf("%+v, %v", got, p.requests)
	}
}

func TestAskedScopesAreRecordedWhenTheAnswerNamesNone(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	inner := p.Config.Handler
	p.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			_, _ = io.WriteString(w, `{"access_token":"`+p.access+`","expires_in":3600}`)
			return
		}
		inner.ServeHTTP(w, r)
	})
	env := p.env(t, "")
	got := login(ctxb, false, env, "--scopes", "booking.read,inventory.read")
	saved, _ := storedLogin(t, env, "default")
	if got.code != 0 || strings.Join(saved.Scopes, " ") != "booking.read inventory.read" || !strings.Contains(got.stdout, "booking.read") {
		t.Errorf("%+v %v", got, saved.Scopes)
	}
}

func TestNoEmptyBracketsWithoutAUsername(t *testing.T) {
	for claims, want := range map[string]string{
		"opaque":         "Logged in as an unknown user on prod.",
		fakeJWT("u", ""): "Logged in as an unknown user on prod.",
	} {
		p := newPlatform(t)
		newSeams(t)
		p.access = claims
		if claims != "opaque" {
			p.access = "h." + "eyJ1c2VyX2lkIjoidSJ9" + ".s"
		}
		got := login(ctxb, true, p.env(t, ""), "--no-browser")
		if got.stdout != want+"\n" || strings.Contains(got.stderr, "()") || !strings.Contains(got.stderr, "Signed in as an unknown user.") {
			t.Errorf("%q: %q %q", claims, got.stdout, got.stderr)
		}
	}
}
