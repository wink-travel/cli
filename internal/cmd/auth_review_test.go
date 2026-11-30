package cmd

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/fsutil"
)

// A 404 of the sign-in server is not the platform accepting the login.
func TestStatusARefreshAnsweredNotFound(t *testing.T) {
	answer := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}
	for name, left := range map[string]time.Duration{"expired": -time.Minute, "rejected": time.Hour} {
		_, env := holding(t, left, answer)
		got := statusOf(env)
		if result := decode[authStatus](t, got); got.code != 1 || result.State != "unchecked" {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestStatusARefusalOfTheSignInServerIsNotThePlatforms(t *testing.T) {
	_, env := holding(t, -time.Minute, replying(http.StatusUnauthorized))
	got := statusOf(env)
	if result := decode[authStatus](t, got); got.code != 1 || result.State != "unchecked" || strings.Contains(result.Error, "does not accept") {
		t.Errorf("%+v", got)
	}
}

// pointAt gives the profile of oneProfile another login id, as a finishing "auth login" does.
func pointAt(t *testing.T, env map[string]string, id string) {
	writeConfig(t, env, strings.ReplaceAll(oneProfile, idA, id))
}

// relogged signs out while a new login arrives that then cannot be removed. arrange says why.
func relogged(ctx context.Context, t *testing.T, terminal bool, arrange func(path string)) (outcome, map[string]string) {
	t.Helper()
	server := newRecording(t, nil)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	server.answer = func(_ http.ResponseWriter, _ *http.Request) {
		if len(server.asked()) > 1 {
			return
		}
		keep(t, env, idB, aLogin(server.URL))
		arrange(filepath.Join(env["WINK_CONFIG_DIR"], "credentials", idB))
		pointAt(t, env, idB)
	}
	return authRun(ctx, terminal, env, "logout"), env
}

func unlockable(t *testing.T) func(string) {
	return func(path string) {
		if err := os.Remove(path + ".lock"); err != nil {
			t.Error(err)
		}
		// A link into nowhere: the lock file can be neither opened nor made.
		if err := os.Symlink(filepath.Join(path, "no", "such"), path+".lock"); err != nil {
			t.Error(err)
		}
	}
}

func TestLogoutANewerLoginThatStays(t *testing.T) {
	got, env := relogged(ctxb, t, false, unlockable(t))
	result := decode[logoutResult](t, got)
	if got.code != 1 || result.SignedOut || result.Revoked || result.Error == "" || !storeOf(env).Stored(idB) {
		t.Errorf("%+v", got)
	}
	got, _ = relogged(ctxb, t, true, unlockable(t))
	if got.code != 1 || strings.Contains(got.stdout, "Signed out") || !strings.Contains(got.stdout, "Could not sign out") {
		t.Errorf("%+v", got)
	}
}

func TestLogoutInterruptedBeforeANewerLogin(t *testing.T) {
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	var unlock func()
	got, env := relogged(ctx, t, false, func(path string) {
		var err error
		if unlock, err = fsutil.Lock(ctxb, path+".lock", time.Second); err != nil {
			t.Error(err)
		}
		time.AfterFunc(300*time.Millisecond, stop)
	})
	defer unlock()
	if got.code != 1 || got.stdout == "" {
		t.Fatalf("%+v", got)
	}
	result := decode[logoutResult](t, got)
	if result.SignedOut || result.Revoked || !strings.Contains(result.Error, "newer login") || !storeOf(env).Stored(idB) || storeOf(env).Stored(idA) {
		t.Errorf("%+v", got)
	}
}

func TestLogoutSaysWhenSomethingIsLeft(t *testing.T) {
	_, env := signedIn(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "") })
	testKeyring.fail = os.ErrPermission
	got := authRun(ctxb, true, env, "logout")
	if got.code != 1 || strings.Contains(got.stdout, "Signed out") || !strings.Contains(got.stdout, "not everything") ||
		strings.Contains(got.stdout, "revoked") {
		t.Errorf("%+v", got)
	}
}

// A newer login is looked for also when removing the old one failed.
func TestLogoutANewerLoginAfterAFailedRemoval(t *testing.T) {
	server := newRecording(t, nil)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	server.answer = func(_ http.ResponseWriter, _ *http.Request) {
		keep(t, env, idB, aLogin(server.URL))
		pointAt(t, env, idB)
		testKeyring.fail = os.ErrPermission
	}
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 1 || result.SignedOut || result.Revoked || !strings.Contains(result.Error, "newer login") ||
		!strings.Contains(result.Error, "keychain") {
		t.Errorf("%+v", got)
	}
}

// A config file that cannot be read afterwards is no sign of a newer login.
func TestLogoutWhenTheConfigCannotBeReadAfterwards(t *testing.T) {
	server := newRecording(t, nil)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	server.answer = func(_ http.ResponseWriter, _ *http.Request) { writeConfig(t, env, "nonsense: [") }
	got := logout(env)
	result := decode[logoutResult](t, got)
	if got.code != 1 || !result.SignedOut || !result.Revoked || !strings.Contains(result.Error, "could not check") ||
		strings.Contains(result.Error, "remains") {
		t.Errorf("%+v", got)
	}
}

func TestLogoutStillSaysThatTheTokenWasRevoked(t *testing.T) {
	// The keychain works until the login has been read.
	_, env := signedIn(t, func(_ http.ResponseWriter, _ *http.Request) { testKeyring.fail = os.ErrPermission })
	got := authRun(ctxb, true, env, "logout")
	if got.code != 1 || !strings.Contains(got.stdout, "Its token was revoked.") {
		t.Errorf("%+v", got)
	}
}
