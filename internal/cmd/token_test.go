package cmd

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/credential"
)

func token(env map[string]string, args ...string) outcome {
	return authRun(ctxb, false, env, append([]string{"token"}, args...)...)
}

// issuing is a token endpoint that gives out a new login.
func issuing(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, `{"access_token":"fake-new-access","refresh_token":"fake-new-refresh","expires_in":3600}`)
}

// holding is an environment with one login, which expires after left, against a server that answers.
func holding(t *testing.T, left time.Duration, answer http.HandlerFunc) (*recording, map[string]string) {
	t.Helper()
	server := newRecording(t, answer)
	env := authEnv(t, server.URL, oneProfile)
	login := aLogin(server.URL)
	login.Expiry = time.Now().Add(left)
	keep(t, env, idA, login)
	return server, env
}

func TestToken(t *testing.T) {
	server, env := holding(t, time.Hour, issuing)
	want := fakeJWT("u-1", "Alice") + "\n"
	if got := token(env); got.code != 0 || got.stdout != want || got.stderr != "" {
		t.Errorf("%+v", got)
	}
	// A configured format, as an agent may have set, does not change what is printed.
	if got := token(plus(env, "WINK_OUTPUT", "json")); got.code != 0 || got.stdout != want {
		t.Errorf("%+v", got)
	}
	writeConfig(t, env, oneProfile+"    output: yaml\n")
	if got := token(env); got.code != 0 || got.stdout != want {
		t.Errorf("%+v", got)
	}
	if len(server.asked()) != 0 {
		t.Errorf("%v", server.asked())
	}
}

func TestTokenRefreshes(t *testing.T) {
	server, env := holding(t, 30*time.Second, issuing)
	got := token(env, "--debug")
	if got.code != 0 || got.stdout != "fake-new-access\n" || len(server.asked()) != 1 {
		t.Fatalf("%+v %v", got, server.asked())
	}
	if strings.Contains(got.stderr, "fake-new") || strings.Contains(got.stderr, refreshToken) || strings.Contains(got.stderr, "fakehead") {
		t.Errorf("a token in the trace: %q", got.stderr)
	}
	saved, found := storedLogin(t, env, "default")
	if !found || saved.RefreshToken.Reveal() != "fake-new-refresh" {
		t.Errorf("%v %v", found, saved)
	}
}

func TestTokenRefreshFails(t *testing.T) {
	refused := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
	}
	server, env := holding(t, 30*time.Second, replying(http.StatusInternalServerError))
	got := token(env)
	if got.code != 0 || got.stdout != fakeJWT("u-1", "Alice")+"\n" || !strings.Contains(got.stderr, "Warning: ") {
		t.Errorf("still valid: %+v %v", got, server.asked())
	}
	for name, tt := range map[string]struct {
		answer http.HandlerFunc
		code   int
	}{
		"server error": {replying(http.StatusInternalServerError), 7},
		"rate limited": {replying(http.StatusTooManyRequests), 6},
		"gone":         {nil, 1},
		"ended":        {refused, 3},
	} {
		server, env := holding(t, -time.Minute, tt.answer)
		if tt.answer == nil {
			server.Close()
		}
		if got := token(env); got.code != tt.code || got.stdout != "" {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestTokenExpired(t *testing.T) {
	server := newRecording(t, issuing)
	env := authEnv(t, server.URL, "profiles:\n  ci:\n    id: "+idA+"\n")
	login := aLogin(server.URL)
	login.Kind, login.RefreshToken, login.Expiry = credential.ClientCredentials, "", time.Now().Add(-time.Second)
	keep(t, env, idA, login)
	got := token(env, "--profile", "ci")
	if got.code != 3 || got.stdout != "" || !strings.Contains(got.stderr, "expired") ||
		!strings.Contains(got.stderr, "wink auth login --profile ci") || len(server.asked()) != 0 {
		t.Errorf("%+v", got)
	}
	login.Expiry = time.Now().Add(time.Hour)
	keep(t, env, idA, login)
	if got := token(env, "--profile", "ci"); got.code != 0 || got.stdout == "" {
		t.Errorf("%+v", got)
	}
}

func TestTokenOnATerminal(t *testing.T) {
	server, env := holding(t, 30*time.Second, issuing)
	got := authRun(ctxb, true, env, "token")
	if got.code != 2 || got.stdout != "" || !strings.Contains(got.stderr, "--force") || len(server.asked()) != 0 {
		t.Errorf("%+v %v", got, server.asked())
	}
	if got := authRun(ctxb, true, env, "token", "--force"); got.code != 0 || got.stdout != "fake-new-access\n" {
		t.Errorf("%+v", got)
	}
}

func TestTokenRefuses(t *testing.T) {
	server, env := holding(t, 30*time.Second, issuing)
	for _, args := range [][]string{{"-o", "json"}, {"--jq", "."}, {"--template", "x"}, {"--columns", "a"}, {"--account", "x"}, {"extra"}} {
		if got := token(env, args...); got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if len(server.asked()) != 0 {
		t.Errorf("%v", server.asked())
	}
	if got := token(authEnv(t, server.URL, "")); got.code != 3 || got.stdout != "" || !strings.Contains(got.stderr, "wink auth login") {
		t.Errorf("%+v", got)
	}
}

func TestTokenCannotBeWritten(t *testing.T) {
	_, env := holding(t, time.Hour, issuing)
	streams, _, stderr := testIO(false)
	streams.Out, streams.Getenv = fullDisk{}, func(name string) string { return env[name] }
	if code := ExecuteContext(ctxb, testInfo, []string{"auth", "token"}, streams); code == 0 || !strings.Contains(stderr.String(), "no space") {
		t.Errorf("%d %q", code, stderr)
	}
}
