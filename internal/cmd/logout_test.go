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

func TestLogout(t *testing.T) {
	server, env := signedIn(t, replying(http.StatusOK))
	got := logout(env, "--debug")
	result := decode[logoutResult](t, got)
	if got.code != 0 || result != (logoutResult{Profile: "default", SignedOut: true, Revoked: true}) {
		t.Fatalf("%+v", got)
	}
	if !slices.Equal(server.asked(), []string{"POST /oauth2/revoke"}) || !strings.Contains(server.forms()[0], "token="+refreshToken) {
		t.Errorf("%v %v", server.asked(), server.forms())
	}
	if storeOf(env).Stored(idA) || len(testKeyring.items) != 0 {
		t.Error("the login or its key is still there")
	}
	if text := configText(t, env); text != oneProfile {
		t.Errorf("the config file changed: %q", text)
	}
	if strings.Contains(got.stderr, "Warning") {
		t.Errorf("%q", got.stderr)
	}
	hidden(t, got)
	if again := logout(env); again.code != 0 || decode[logoutResult](t, again).SignedOut {
		t.Errorf("%+v", again)
	}
}

func TestLogoutInWords(t *testing.T) {
	_, env := signedIn(t, replying(http.StatusOK))
	if got := authRun(ctxb, true, env, "logout"); got.stdout != "Signed out of profile \"default\" and revoked its token.\n" {
		t.Errorf("%+v", got)
	}
	if got := authRun(ctxb, true, env, "logout"); got.stdout != "Profile \"default\" was not signed in.\n" {
		t.Errorf("%+v", got)
	}
}

func TestLogoutNotRevoked(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"refused": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"invalid_client","error_description":"`+refreshToken+`"}`)
		},
		"redirected": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login", http.StatusFound)
		},
		"server error": replying(http.StatusInternalServerError),
		"slow":         func(_ http.ResponseWriter, _ *http.Request) { time.Sleep(300 * time.Millisecond) },
		"gone":         nil,
	}
	for name, answer := range tests {
		server, env := signedIn(t, answer)
		if answer == nil {
			server.Close()
		}
		got := logout(env, "--timeout", "100ms", "--debug")
		result := decode[logoutResult](t, got)
		if got.code != 0 || !result.SignedOut || result.Revoked || result.Error != "" {
			t.Errorf("%s: %+v", name, got)
		}
		for _, part := range []string{"Warning: the sign-in server did not revoke", "local only", "stays usable until it expires"} {
			if !strings.Contains(got.stderr, part) {
				t.Errorf("%s: %q lacks %q", name, got.stderr, part)
			}
		}
		if storeOf(env).Stored(idA) || len(server.asked()) > 1 {
			t.Errorf("%s: kept, or asked %v", name, server.asked())
		}
		hidden(t, got)
	}
}

func TestLogoutUsesTheLoginsServer(t *testing.T) {
	own, other := newRecording(t, replying(http.StatusOK)), newRecording(t, replying(http.StatusOK))
	env := authEnv(t, other.URL, oneProfile)
	keep(t, env, idA, aLogin(own.URL))
	got := logout(env)
	if got.code != 0 || len(own.asked()) != 1 || len(other.asked()) != 0 {
		t.Errorf("%+v %v %v", got, own.asked(), other.asked())
	}
}

func TestLogoutNotSignedIn(t *testing.T) {
	server := newRecording(t, replying(http.StatusOK))
	for _, profiles := range []string{"", oneProfile} {
		env := authEnv(t, server.URL, profiles)
		got := logout(env)
		if got.code != 0 || decode[logoutResult](t, got) != (logoutResult{Profile: "default"}) || got.stderr != "" {
			t.Errorf("%q: %+v", profiles, got)
		}
		if len(testKeyring.deleted) != 0 {
			t.Errorf("keychain: %v", testKeyring.deleted)
		}
		if got := logout(env, "--profile", "nobody"); got.code != 2 {
			t.Errorf("%+v", got)
		}
	}
	if len(server.asked()) != 0 {
		t.Errorf("%v", server.asked())
	}
}

func TestLogoutWithoutRefreshToken(t *testing.T) {
	server := newRecording(t, replying(http.StatusOK))
	env := authEnv(t, server.URL, oneProfile)
	login := aLogin(server.URL)
	login.RefreshToken = ""
	keep(t, env, idA, login)
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 0 || !result.SignedOut || result.Revoked || len(server.asked()) != 0 ||
		!strings.Contains(got.stderr, "no refresh token to revoke") || !strings.Contains(got.stderr, "until it expires") {
		t.Errorf("%+v %v", got, server.asked())
	}
}

func TestLogoutOfAMachineClientSaysWhatStaysUsable(t *testing.T) {
	server := newRecording(t, replying(http.StatusOK))
	env := authEnv(t, server.URL, oneProfile)
	login := aLogin(server.URL)
	login.Kind, login.RefreshToken, login.ClientID, login.ClientSecret = credential.ClientCredentials, "", "app", "the-secret"
	keep(t, env, idA, login)
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 0 || !result.SignedOut || result.Revoked || len(server.asked()) != 0 ||
		!strings.Contains(got.stderr, "machine client") || !strings.Contains(got.stderr, "until it expires") ||
		strings.Contains(got.stdout+got.stderr, "the-secret") {
		t.Errorf("%+v %v", got, server.asked())
	}
	if storeOf(env).Stored(idA) {
		t.Error("the login, secret and all, is still stored")
	}
}

func TestLogoutUnreadable(t *testing.T) {
	server, env := signedIn(t, replying(http.StatusOK))
	file := filepath.Join(env["WINK_CONFIG_DIR"], "credentials", idA)
	if err := os.WriteFile(file, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 0 || !result.SignedOut || result.Revoked || len(server.asked()) != 0 ||
		!strings.Contains(got.stderr, "could not be read, so its token was not revoked") {
		t.Errorf("%+v", got)
	}
}

func TestLogoutKeychainFails(t *testing.T) {
	_, env := signedIn(t, replying(http.StatusOK))
	testKeyring.fail = errors.New("locked")
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 1 || !result.SignedOut || result.Revoked || !strings.Contains(result.Error, "keychain") ||
		!strings.Contains(result.Error, idA) || !strings.Contains(got.stderr, "Logout failed") {
		t.Errorf("%+v", got)
	}
	if storeOf(env).Stored(idA) {
		t.Error("the file is still there")
	}
}

const threeProfiles = "profiles:\n  a:\n    id: " + idA + "\n  b:\n    id: " + idB + "\n  c:\n    id: " + idC + "\n"

func TestLogoutAll(t *testing.T) {
	server := newRecording(t, replying(http.StatusOK))
	env := authEnv(t, server.URL, threeProfiles)
	keep(t, env, idA, aLogin(server.URL))
	keep(t, env, idC, aLogin(server.URL))
	got := logout(env, "--all")
	results := decode[[]logoutResult](t, got)
	want := []logoutResult{
		{Profile: "a", SignedOut: true, Revoked: true}, {Profile: "b"},
		{Profile: "c", SignedOut: true, Revoked: true}, {Profile: "default"},
	}
	if got.code != 0 || !slices.Equal(results, want) || len(server.asked()) != 2 {
		t.Errorf("%+v %v", got, server.asked())
	}
}

func TestLogoutAllGoesOnAfterAFailure(t *testing.T) {
	server := newRecording(t, replying(http.StatusOK))
	env := authEnv(t, server.URL, threeProfiles)
	if err := os.MkdirAll(filepath.Join(env["WINK_CONFIG_DIR"], "credentials", idA, "in the way"), 0o700); err != nil {
		t.Fatal(err)
	}
	keep(t, env, idC, aLogin(server.URL))
	got := logout(env, "--all")
	results := decode[[]logoutResult](t, got)
	if got.code != 1 || len(results) != 4 || results[0].SignedOut || results[0].Error == "" || !results[2].SignedOut ||
		!strings.Contains(got.stderr, `\"a\"`) {
		t.Errorf("%+v", got)
	}
}

func TestLogoutRefuses(t *testing.T) {
	server, env := signedIn(t, replying(http.StatusOK))
	for _, args := range [][]string{
		{"--all", "--profile", "default"}, {"--env", "prod"}, {"--account", "x"}, {"--jq", "["}, {"--template", "{{"}, {"extra"},
	} {
		if got := logout(env, args...); got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
	if !storeOf(env).Stored(idA) || len(server.asked()) != 0 {
		t.Errorf("signed out, or asked %v", server.asked())
	}
}

// interrupting cancels the command while the server is being asked.
func interrupting(stop context.CancelFunc) http.HandlerFunc {
	return func(_ http.ResponseWriter, _ *http.Request) {
		stop()
		time.Sleep(200 * time.Millisecond)
	}
}

func TestLogoutInterrupted(t *testing.T) {
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	_, env := signedIn(t, interrupting(stop))
	got := authRun(ctx, false, env, "logout")
	result := decode[logoutResult](t, got)
	if got.code != 0 || !result.SignedOut || result.Revoked || storeOf(env).Stored(idA) {
		t.Errorf("%+v", got)
	}
}

func TestLogoutAllInterrupted(t *testing.T) {
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	server := newRecording(t, interrupting(stop))
	env := authEnv(t, server.URL, threeProfiles)
	for _, id := range []string{idA, idB, idC} {
		keep(t, env, id, aLogin(server.URL))
	}
	got := authRun(ctx, false, env, "logout", "--all")
	results := decode[[]logoutResult](t, got)
	if got.code != 1 || len(results) != 1 || !results[0].SignedOut || !strings.Contains(got.stderr, "cancelled") {
		t.Errorf("%+v", got)
	}
	if storeOf(env).Stored(idA) || !storeOf(env).Stored(idB) || !storeOf(env).Stored(idC) {
		t.Error("the wrong logins are left")
	}
}

// An "auth login" that finishes while the old login is being revoked points the profile at a new one.
func TestLogoutAfterANewLogin(t *testing.T) {
	server := newRecording(t, nil)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	server.answer = func(_ http.ResponseWriter, _ *http.Request) {
		if len(server.asked()) > 1 {
			return
		}
		keep(t, env, idB, aLogin(server.URL))
		path := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
		if err := os.WriteFile(path, []byte(strings.ReplaceAll(oneProfile, idA, idB)), 0o600); err != nil {
			t.Error(err)
		}
	}
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 0 || !result.SignedOut || !result.Revoked || len(server.asked()) != 2 || storeOf(env).Stored(idA) || storeOf(env).Stored(idB) {
		t.Errorf("%+v %v", got, server.asked())
	}
}

// A profile that is given a new login every time is not reported as signed out.
func TestLogoutGivesUp(t *testing.T) {
	server := newRecording(t, nil)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	ids := []string{idB, idC, strings.Repeat("d", 32), strings.Repeat("e", 32)}
	server.answer = func(_ http.ResponseWriter, _ *http.Request) {
		id := ids[len(server.asked())-1]
		keep(t, env, id, aLogin(server.URL))
		path := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
		if err := os.WriteFile(path, []byte(strings.ReplaceAll(oneProfile, idA, id)), 0o600); err != nil {
			t.Error(err)
		}
	}
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 1 || len(server.asked()) != 3 || result.SignedOut || result.Revoked || !strings.Contains(result.Error, "newer login") {
		t.Errorf("%+v %v", got, server.asked())
	}
}

// The token revoked is the one a refresh that was under way brought.
func TestLogoutDuringARefresh(t *testing.T) {
	server, env := signedIn(t, replying(http.StatusOK))
	locked, release, refreshed := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := storeOf(env).Update(ctxb, idA, hostsOf(server.URL), func(l credential.Login) (credential.Login, error) {
			close(locked)
			<-release
			next := l
			next.RefreshToken = "fake-rotated-token"
			return next, nil
		})
		refreshed <- err
	}()
	<-locked
	time.AfterFunc(300*time.Millisecond, func() { close(release) })
	got := logout(env)
	if err := <-refreshed; err != nil {
		t.Fatal(err)
	}
	if got.code != 0 || len(server.forms()) != 1 || !strings.Contains(server.forms()[0], "token=fake-rotated-token") || storeOf(env).Stored(idA) {
		t.Errorf("%+v %v", got, server.forms())
	}
}
