package cmd

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLogoutInterruptedAtTheKeychainPrompt(t *testing.T) {
	server, env := signedIn(t, replying(http.StatusOK))
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	testKeyring.onGet = func() {
		stop()
		testKeyring.fail = context.Canceled
	}
	got := authRun(ctx, false, env, "logout")
	testKeyring.onGet, testKeyring.fail = nil, nil
	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "cancelled") || !storeOf(env).Stored(idA) ||
		len(testKeyring.items) != 1 || len(server.asked()) != 0 {
		t.Errorf("%+v %v", got, server.asked())
	}
}

// An interrupt that arrives after the platform answered is still an interrupt.
func TestStatusInterruptedAfterTheCheck(t *testing.T) {
	_, env := holding(t, time.Hour, platformSaying(http.StatusOK))
	ctx, stop := context.WithCancel(ctxb)
	defer stop()
	reads := 0
	testKeyring.onGet = func() {
		// The third read is the one after the request.
		if reads++; reads == 3 {
			stop()
		}
	}
	got := authRun(ctx, false, env, "status")
	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "cancelled") {
		t.Errorf("%+v", got)
	}
}

func TestTokenReadsTheLoginOnce(t *testing.T) {
	_, env := holding(t, time.Hour, issuing)
	reads := 0
	testKeyring.onGet = func() {
		if reads++; reads > 1 {
			testKeyring.fail = os.ErrDeadlineExceeded
		}
	}
	if got := token(env); got.code != 0 || got.stdout != fakeJWT("u-1", "Alice")+"\n" {
		t.Errorf("%+v", got)
	}
}

// A result that cannot be printed does not take the failures of the logout with it.
func TestLogoutKeepsItsFailuresWhenTheResultCannotBePrinted(t *testing.T) {
	_, env := signedIn(t, replying(http.StatusOK))
	testKeyring.onGet = func() { testKeyring.fail = nil }
	testKeyring.onDelete = func() { testKeyring.fail = os.ErrPermission }
	got := logout(env, "--all", "--jq", ".[] | .error | ascii_upcase | length | error")
	if got.code != 1 || !strings.Contains(got.stderr, "Logout failed") || !strings.Contains(got.stderr, "keychain") ||
		!strings.Contains(got.stderr, "could not be printed") {
		t.Errorf("%+v", got)
	}
}

const stagingProfile = "profiles:\n  default:\n  ci:\n    id: " + idA + "\n"

// advised fails unless what is said names the profile the login belongs to.
func advised(t *testing.T, name string, got outcome, code int, parts ...string) {
	t.Helper()
	said := strings.ReplaceAll(got.stdout+got.stderr, `\"`, `"`)
	for _, part := range parts {
		if !strings.Contains(said, part) {
			t.Errorf("%s: %q lacks %q", name, said, part)
		}
	}
	if got.code != code || strings.Contains(said, `"wink auth login"`) {
		t.Errorf("%s: %+v", name, got)
	}
}

func TestAdviceForALoginThatHasEnded(t *testing.T) {
	ended := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
	}
	for name, args := range map[string][]string{
		"status": {"status", "--profile", "ci"}, "status all": {"status", "--all"}, "token": {"token", "--profile", "ci"},
	} {
		server := newRecording(t, ended)
		env := authEnv(t, server.URL, stagingProfile)
		login := aLogin(server.URL)
		login.Expiry = time.Now().Add(-time.Minute)
		keep(t, env, idA, login)
		got := authRun(ctxb, false, env, args...)
		advised(t, name, got, 3, "the login has ended", `run "wink auth login --profile ci"`)
	}
}

// "auth login" does not replace a login for other servers, so that is not what to advise.
func TestAdviceForALoginForOtherServers(t *testing.T) {
	for _, command := range []string{"status", "token"} {
		server := newRecording(t, replying(http.StatusOK))
		env := authEnv(t, server.URL, stagingProfile)
		keep(t, env, idA, aLogin(server.URL))
		got := authRun(ctxb, false, plus(env, "WINK_API_HOST", "http://127.0.0.1:1"), command, "--profile", "ci")
		advised(t, command, got, 3, "other servers", `"wink auth logout --profile ci"`)
		if strings.Contains(got.stderr+got.stdout, "log in again") {
			t.Errorf("%s: %+v", command, got)
		}
	}
}

func TestAdviceOfTokenNamesTheProfile(t *testing.T) {
	env := authEnv(t, "http://127.0.0.1:1", stagingProfile)
	advised(t, "signed out", token(env, "--profile", "ci"), 3, "not signed in", `run "wink auth login --profile ci"`)
	advised(t, "another environment", token(env, "--profile", "ci", "--env", "staging"), 3, `profile "ci" is for prod`)
}

// What could not be removed of an ended login is still said, and the advice still names the profile.
func TestAdviceKeepsWhatIsLeftOfAnEndedLogin(t *testing.T) {
	for name, args := range map[string][]string{
		"status": {"status", "--profile", "ci"}, "status all": {"status", "--all"}, "token": {"token", "--profile", "ci"},
	} {
		server := newRecording(t, func(w http.ResponseWriter, _ *http.Request) {
			testKeyring.onDelete = func() { testKeyring.fail = os.ErrPermission }
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
		})
		env := authEnv(t, server.URL, stagingProfile)
		login := aLogin(server.URL)
		login.Expiry = time.Now().Add(-time.Minute)
		keep(t, env, idA, login)
		got := authRun(ctxb, false, env, args...)
		advised(t, name, got, 3, "the login has ended", `run "wink auth login --profile ci"`, "still in the keychain", "by hand", idA)
	}
}

// --all looks past WINK_ENV, which "auth login" does not.
func TestAdviceOverridesAnotherWinkEnv(t *testing.T) {
	server := newRecording(t, replying(http.StatusUnauthorized))
	env := authEnv(t, server.URL, stagingProfile)
	login := aLogin(server.URL)
	login.RefreshToken = ""
	keep(t, env, idA, login)
	got := authRun(ctxb, false, plus(env, "WINK_ENV", "staging"), "status", "--all")
	advised(t, "status all", got, 3, `run "wink auth login --profile ci --env prod"`)
	got = authRun(ctxb, false, plus(env, "WINK_ENV", "staging"), "status", "--profile", "ci", "--env", "prod")
	advised(t, "--env", got, 3, `run "wink auth login --profile ci --env prod"`)
}

func TestAdviceWhenNobodyIsSignedIn(t *testing.T) {
	env := authEnv(t, "http://127.0.0.1:1", "")
	got := statusOf(plus(env, "WINK_ENV", "staging"), "--all")
	advised(t, "status all", got, 3, "no profile is signed in", `run "wink auth login --profile default --env prod"`)
}

// An active_profile that names no profile would fail the login too, so the default is named.
func TestAdviceWithABrokenActiveProfile(t *testing.T) {
	env := authEnv(t, "http://127.0.0.1:1", "active_profile: gone\n")
	advised(t, "status all", statusOf(env, "--all"), 3, `run "wink auth login --profile default"`)
}
