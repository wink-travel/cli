package cmd

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/credential"
)

func loginFiles(t *testing.T, env map[string]string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(env["WINK_CONFIG_DIR"], "credentials", "*"))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, m := range matches {
		if !strings.HasSuffix(m, ".lock") {
			files = append(files, m)
		}
	}
	return files
}

func TestAFailedLoginKeepsTheOldOne(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "profiles:\n  work:\n")
	if got := login(ctxb, false, env, "--profile", "work"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	old, _ := storedLogin(t, env, "work")
	file := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
	// The profile is given another host while the person approves the second login.
	p.approving = func() {
		content, err := os.ReadFile(file) //nolint:gosec // test file
		if err != nil {
			t.Error(err)
		}
		changed := strings.Replace(string(content), "work:\n", "work:\n    api_host: https://elsewhere.test\n", 1)
		if err := os.WriteFile(file, []byte(changed), 0o600); err != nil { //nolint:gosec // test file
			t.Error(err)
		}
	}
	p.access = fakeJWT("u-2", "Bob")
	if got := login(ctxb, false, env, "--profile", "work"); got.code == 0 {
		t.Fatalf("%+v", got)
	}
	now, found := storedLogin(t, env, "work")
	if !found || now.AccessToken.Reveal() != old.AccessToken.Reveal() {
		t.Errorf("the old login was lost: %v", found)
	}
	if len(loginFiles(t, env)) != 1 || len(testKeyring.items) != 1 {
		t.Errorf("%v, %d keys", loginFiles(t, env), len(testKeyring.items))
	}
}

func TestANewLoginRemovesTheOneItReplaces(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	for range 3 {
		if got := login(ctxb, false, env); got.code != 0 {
			t.Fatalf("%+v", got)
		}
	}
	if len(loginFiles(t, env)) != 1 || len(testKeyring.items) != 1 {
		t.Errorf("%v, %d keys", loginFiles(t, env), len(testKeyring.items))
	}
	if _, found := storedLogin(t, env, "default"); !found {
		t.Error("no login")
	}
}

// A setting that has no bearing on the login does not throw an approval away.
func TestAnUnrelatedChangeMeanwhileIsAccepted(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "profiles:\n  work:\n")
	file := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
	p.approving = func() {
		if err := os.WriteFile(file, []byte("profiles:\n  work:\n    account: acc\n    output: yaml\n    env: prod\n"), 0o600); err != nil {
			t.Error(err)
		}
	}
	got := login(ctxb, false, env, "--profile", "work")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if prof, _ := stored(t, env).Get("work"); prof.Account != "acc" || prof.ID == "" {
		t.Errorf("%+v", prof)
	}
}

func TestWhoSignedInIsSaidEvenWhenTheCheckFails(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	p.access, p.profileStatus = fakeJWT("u-2", "Bob"), http.StatusInternalServerError
	got := login(ctxb, false, env)
	for _, part := range []string{"Signed in as Bob", "Warning: this profile was logged in as Alice"} {
		if !strings.Contains(got.stderr, part) {
			t.Errorf("%q lacks %q", got.stderr, part)
		}
	}
}

func TestAProtectedLoginWithoutAKeychainSaysWhatToDo(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	file := loginFiles(t, env)[0]
	before := snapshot(t, env)
	testKeyring.fail = credential.ErrNoKeychain
	for _, args := range [][]string{nil, {"--insecure-storage"}} {
		got := login(ctxb, false, env, args...)
		if got.code != 1 || snapshot(t, env) != before {
			t.Errorf("%v: %+v", args, got)
		}
		detail := parseError(t, got.stderr).Error.Detail
		for _, part := range []string{"not available", "another profile", file} {
			if !strings.Contains(detail, part) {
				t.Errorf("%v: %q lacks %q", args, detail, part)
			}
		}
	}
}

// A server, or something in between, can repeat in a header what it was sent or is about to send.
func TestEchoedHeadersDoNotReachTheTrace(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	inner := p.Config.Handler
	p.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Echo", "grant="+deviceCode+" a="+p.access+" r="+refreshToken)
		w.Header().Set("X-"+deviceCode, "1")
		inner.ServeHTTP(w, r)
	})
	for _, tokenError := range []string{"", "access_denied"} {
		p.tokenError = tokenError
		noSecrets(t, p, login(ctxb, false, p.env(t, ""), "--debug"))
	}
}

func TestARedirectWhilePollingStopsAtOnce(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	polls := 0
	inner := p.Config.Handler
	p.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			polls++
			w.Header().Set("Location", "/login")
			w.WriteHeader(http.StatusFound)
			return
		}
		inner.ServeHTTP(w, r)
	})
	got := login(ctxb, false, p.env(t, ""))
	if got.code != 1 || polls != 1 || !strings.Contains(got.stderr, "redirect") {
		t.Errorf("%d polls: %+v", polls, got)
	}
}

// A config write gives every profile an id, also the one being logged in to.
func TestAnIdGivenMeanwhileIsAccepted(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	p.approving = func() {
		if got := invokeWith(false, env, "config", "set", "output", "json"); got.code != 0 {
			t.Errorf("%+v", got)
		}
	}
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if _, found := storedLogin(t, env, "default"); !found {
		t.Error("no login")
	}
}

// Of two logins at once to a fresh profile, the second must not replace the first unseen.
func TestALoginThatFinishedMeanwhileIsNotReplaced(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "profiles:\n  work:\n")
	nested := false
	p.approving = func() {
		if !nested {
			nested = true
			if got := login(ctxb, false, env, "--profile", "work"); got.code != 0 {
				t.Errorf("the other login: %+v", got)
			}
		}
	}
	got := login(ctxb, false, env, "--profile", "work")
	if got.code == 0 || !strings.Contains(got.stderr, "changed") {
		t.Errorf("%+v", got)
	}
	if _, found := storedLogin(t, env, "work"); !found || len(loginFiles(t, env)) != 1 {
		t.Errorf("%v %v", found, loginFiles(t, env))
	}
}

func TestAClaimOverAnUnreadableLoginSaysWhatToDo(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	testKeyring.fail = credential.ErrNoKeychain
	got := login(ctxb, false, env, "--env", "staging")
	detail := parseError(t, got.stderr).Error.Detail
	for _, part := range []string{"another profile", loginFiles(t, env)[0]} {
		if got.code != 1 || !strings.Contains(detail, part) {
			t.Errorf("%q lacks %q (%d)", detail, part, got.code)
		}
	}
}
