package cmd

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/credential"
)

func statusOf(env map[string]string, args ...string) outcome {
	return authRun(ctxb, false, env, append([]string{"status"}, args...)...)
}

// platformSaying answers /api/profile with code, and the token endpoint with a new login.
func platformSaying(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			issuing(w, r)
			return
		}
		w.WriteHeader(code)
		_, _ = io.WriteString(w, "{}")
	}
}

func TestStatus(t *testing.T) {
	for _, code := range []int{http.StatusOK, http.StatusNotFound} {
		server, env := holding(t, time.Hour, platformSaying(code))
		got := statusOf(env, "--debug")
		result := decode[authStatus](t, got)
		if got.code != 0 || result.State != "ok" || result.Profile != "default" || result.Env != "prod" || result.Issuer != server.URL ||
			result.UserID != "u-1" || result.Username != "Alice@example.test" || result.Name != "Alice" || result.Type != "device" ||
			!slices.Equal(result.Scopes, []string{"account.read"}) || result.Storage != "keychain" || result.Error != "" {
			t.Errorf("%d: %+v", code, got)
		}
		if expires, err := time.Parse(time.RFC3339, result.ExpiresAt); err != nil || time.Until(expires) < 59*time.Minute {
			t.Errorf("%d: expiresAt %q", code, result.ExpiresAt)
		}
		if !slices.Equal(server.asked(), []string{"GET /api/profile"}) {
			t.Errorf("%v", server.asked())
		}
		hidden(t, got)
	}
}

func TestStatusFails(t *testing.T) {
	tests := map[string]struct {
		answer, code int
		state        string
	}{
		"rejected":     {http.StatusUnauthorized, 3, "rejected"},
		"forbidden":    {http.StatusForbidden, 4, "unchecked"},
		"rate limited": {http.StatusTooManyRequests, 6, "unchecked"},
		"server error": {http.StatusInternalServerError, 7, "unchecked"},
		"gone":         {0, 1, "unchecked"},
	}
	for name, tt := range tests {
		server := newRecording(t, nil)
		server.answer = func(w http.ResponseWriter, r *http.Request) {
			// A rejected token cannot be replaced either.
			if r.URL.Path == "/oauth2/token" {
				issuing(w, r)
				return
			}
			w.WriteHeader(tt.answer)
		}
		env := authEnv(t, server.URL, oneProfile)
		keep(t, env, idA, aLogin(server.URL))
		if tt.answer == 0 {
			server.Close()
		}
		got := statusOf(env, "--timeout", "1s")
		result := decode[authStatus](t, got)
		if got.code != tt.code || result.State != tt.state || result.Type != "device" || result.Error == "" || !strings.Contains(got.stderr, "error") {
			t.Errorf("%s: %+v", name, got)
		}
		if tt.code == 3 && !strings.Contains(got.stderr, "wink auth login") {
			t.Errorf("%s: no advice: %q", name, got.stderr)
		}
	}
}

func TestStatusRefreshes(t *testing.T) {
	server, env := holding(t, 30*time.Second, platformSaying(http.StatusOK))
	got := statusOf(env)
	result := decode[authStatus](t, got)
	expires, err := time.Parse(time.RFC3339, result.ExpiresAt)
	if got.code != 0 || err != nil || time.Until(expires) < 59*time.Minute || len(server.asked()) != 2 {
		t.Errorf("%+v %v", got, server.asked())
	}
}

func TestStatusALoginThatHasEnded(t *testing.T) {
	_, env := holding(t, 30*time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
	})
	got := statusOf(env)
	result := decode[authStatus](t, got)
	if got.code != 3 || result.State != "rejected" || result.Name != "Alice" || result.Storage != "keychain" || storeOf(env).Stored(idA) {
		t.Errorf("%+v", got)
	}
}

func TestStatusUnusable(t *testing.T) {
	server, env := holding(t, time.Hour, platformSaying(http.StatusOK))
	other := newRecording(t, platformSaying(http.StatusOK))
	moved := plus(env, "WINK_API_HOST", other.URL)
	got := statusOf(moved)
	if result := decode[authStatus](t, got); got.code != 3 || result.State != "rejected" || !strings.Contains(result.Error, "other servers") {
		t.Errorf("other servers: %+v", got)
	}
	testKeyring.fail = errors.New("locked")
	got = statusOf(env)
	if result := decode[authStatus](t, got); got.code != 1 || result.State != "unchecked" || result.Name != "" {
		t.Errorf("keychain: %+v", got)
	}
	testKeyring.fail = nil
	if err := os.WriteFile(filepath.Join(env["WINK_CONFIG_DIR"], "credentials", idA), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	got = statusOf(env)
	if result := decode[authStatus](t, got); got.code != 3 || result.State != "rejected" {
		t.Errorf("damaged: %+v", got)
	}
	if len(server.asked())+len(other.asked()) != 0 {
		t.Errorf("%v %v", server.asked(), other.asked())
	}
}

func TestStatusSignedOut(t *testing.T) {
	server := newRecording(t, platformSaying(http.StatusOK))
	env := authEnv(t, server.URL, "profiles:\n  ci:\n")
	for args, advice := range map[string]string{
		"":              `run "wink auth login"`,
		"--profile=ci":  `run "wink auth login --profile ci"`,
		"--env=staging": `profile "default" is for prod: use a profile for staging`,
	} {
		got := statusOf(env, strings.Fields(args)...)
		if got.code != 3 || got.stdout != "" || !strings.Contains(parseError(t, got.stderr).Error.Detail, advice) {
			t.Errorf("%q: %+v", args, got)
		}
	}
	if len(server.asked()) != 0 {
		t.Errorf("%v", server.asked())
	}
}

func TestStatusClientCredentials(t *testing.T) {
	server := newRecording(t, platformSaying(http.StatusOK))
	env := authEnv(t, server.URL, oneProfile)
	login := aLogin(server.URL)
	login.Kind, login.RefreshToken = credential.ClientCredentials, ""
	keep(t, env, idA, login)
	got := statusOf(env)
	if result := decode[authStatus](t, got); got.code != 0 || result.State != "ok" || result.Type != "client_credentials" {
		t.Errorf("%+v", got)
	}
}

func TestStatusInterrupted(t *testing.T) {
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	_, env := holding(t, time.Hour, interrupting(stop))
	got := authRun(ctx, false, env, "status")
	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "cancelled") {
		t.Errorf("%+v", got)
	}
}

// states runs "status --all" over profiles a, b, c and the empty default.
func states(t *testing.T, env map[string]string) (outcome, []string) {
	t.Helper()
	got := statusOf(env, "--all")
	var found []string
	for _, row := range decode[[]authStatus](t, got) {
		found = append(found, row.Profile+" "+row.State)
	}
	return got, found
}

func TestStatusAll(t *testing.T) {
	answers := map[string]int{"fake-a": 200, "fake-b": 200, "fake-c": 200}
	server := newRecording(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(answers[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")])
		_, _ = io.WriteString(w, "{}")
	})
	env := authEnv(t, server.URL, threeProfiles)
	for id, access := range map[string]credential.Secret{idA: "fake-a", idB: "fake-b", idC: "fake-c"} {
		login := aLogin(server.URL)
		login.AccessToken, login.RefreshToken = access, ""
		keep(t, env, id, login)
	}
	all := []string{"a ok", "b ok", "c ok", "default signed_out"}
	// Neither variable narrows or moves what --all looks at.
	got, found := states(t, plus(plus(env, "WINK_ENV", "staging"), "WINK_PROFILE", "nobody"))
	if got.code != 0 || !slices.Equal(found, all) {
		t.Errorf("%+v %v", got, found)
	}
	answers["fake-b"] = 500
	got, found = states(t, env)
	if got.code != 7 || found[1] != "b unchecked" || !strings.Contains(got.stderr, `\"b\"`) {
		t.Errorf("%+v", got)
	}
	answers["fake-a"] = 403
	if got, _ = states(t, env); got.code != 4 {
		t.Errorf("the first failure by name: %+v", got)
	}
	answers["fake-c"] = 401
	got, found = states(t, env)
	if got.code != 3 || found[2] != "c rejected" || !strings.Contains(got.stderr, `\"c\"`) {
		t.Errorf("a rejected login first: %+v", got)
	}
	if rows := decode[[]authStatus](t, got); !strings.Contains(rows[2].Error, "wink auth login --profile c") {
		t.Errorf("%+v", rows[2])
	}
}

func TestStatusAllWithNobodySignedIn(t *testing.T) {
	env := authEnv(t, "http://127.0.0.1:1", "")
	got, found := states(t, env)
	if got.code != 3 || !slices.Equal(found, []string{"default signed_out"}) {
		t.Errorf("%+v %v", got, found)
	}
}

func TestStatusRefuses(t *testing.T) {
	server, env := holding(t, time.Hour, platformSaying(http.StatusOK))
	for _, args := range [][]string{{"--account", "x"}, {"--all", "--profile", "default"}, {"--all", "--env", "prod"}, {"--profile", "nobody"}, {"extra"}} {
		if got := statusOf(env, args...); got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if len(server.asked()) != 0 {
		t.Errorf("%v", server.asked())
	}
}
