package cmd

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	clientID     = "app-1"
	clientSecret = "very-secret/value+1"
	staticToken  = "pre-issued-token-abc123"
)

// machineLog notes what the fake platform was asked.
type machineLog struct {
	mu      sync.Mutex
	mints   int
	bearers []string
}

func (l *machineLog) minted() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.mints
}

func (l *machineLog) seen() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string{}, l.bearers...)
}

// machineAccess is the access token of the nth mint: it reads as the user who made the client.
func machineAccess(n int) string { return fakeJWT("u-robot", "Robot") + strings.Repeat("x", n) }

// machinePlatform is a sign-in server for machine clients and an API that takes the tokens it minted
// and the pre-issued one.
func machinePlatform(t *testing.T) (*recording, *machineLog) {
	t.Helper()
	log := &machineLog{}
	server := newRecording(t, func(w http.ResponseWriter, r *http.Request) {
		log.mu.Lock()
		defer log.mu.Unlock()
		switch r.URL.Path {
		case "/oauth2/token":
			id, secret, ok := r.BasicAuth()
			id, _ = url.QueryUnescape(id)
			secret, _ = url.QueryUnescape(secret)
			if !ok || id != clientID || secret != clientSecret || r.PostForm.Get("grant_type") != "client_credentials" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"invalid_client"}`)
				return
			}
			log.mints++
			_, _ = io.WriteString(w, `{"access_token":"`+machineAccess(log.mints)+`","token_type":"Bearer","expires_in":28800,"scope":"booking.read"}`)
		case "/api/profile":
			log.bearers = append(log.bearers, r.Header.Get("Authorization"))
			if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer fakehead.") && got != "Bearer "+staticToken {
				w.WriteHeader(http.StatusUnauthorized)
			}
			_, _ = io.WriteString(w, "{}")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	return server, log
}

// winkRun runs wink with the standard input given.
func winkRun(env map[string]string, stdin string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.Getenv = func(name string) string { return env[name] }
	streams.In = strings.NewReader(stdin)
	code := ExecuteContext(ctxb, testInfo, args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

// customEnv is authEnv for hosts that are not Wink's own, which credentials of the environment need to be
// told are meant.
func customEnv(t *testing.T, server, profiles string) map[string]string {
	t.Helper()
	return plus(authEnv(t, server, profiles), "WINK_ALLOW_CUSTOM_HOSTS", "true")
}

func withClient(env map[string]string) map[string]string {
	return plus(plus(env, "WINK_CLIENT_ID", clientID), "WINK_CLIENT_SECRET", clientSecret)
}

func TestWinkTokenIsUsedAsGivenAndTouchesNothing(t *testing.T) {
	server, log := machinePlatform(t)
	env := plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", " "+staticToken+"\n")
	got := winkRun(env, "", "api", "/api/profile")
	if got.code != 0 || len(log.seen()) != 1 || log.seen()[0] != "Bearer "+staticToken {
		t.Fatalf("%+v %v", got, log.seen())
	}
	if log.minted() != 0 || len(server.asked()) != 1 {
		t.Errorf("only the call was to be made: %v", server.asked())
	}
	if _, err := os.Stat(filepath.Join(env["WINK_CONFIG_DIR"], "credentials")); err == nil {
		t.Error("a token that was given is stored")
	}
	if printed := winkRun(env, "", "auth", "token"); printed.code != 0 || printed.stdout != staticToken+"\n" {
		t.Errorf("auth token: %+v", printed)
	}
}

func TestWinkTokenComesBeforeAClientAndAStoredLogin(t *testing.T) {
	server, log := machinePlatform(t)
	env := plus(withClient(customEnv(t, server.URL, oneProfile)), "WINK_TOKEN", staticToken)
	keep(t, env, idA, aLogin(server.URL))
	if got := winkRun(env, "", "api", "/api/profile"); got.code != 0 || log.seen()[0] != "Bearer "+staticToken || log.minted() != 0 {
		t.Errorf("%+v %v", got, log.seen())
	}
}

func TestClientFromTheEnvironmentComesBeforeAStoredLogin(t *testing.T) {
	server, log := machinePlatform(t)
	env := withClient(customEnv(t, server.URL, oneProfile))
	keep(t, env, idA, aLogin(server.URL))
	if got := winkRun(env, "", "api", "/api/profile"); got.code != 0 || log.seen()[0] != "Bearer "+machineAccess(1) {
		t.Errorf("%+v %v", got, log.seen())
	}
}

func TestClientFromTheEnvironmentMintsOnceAndCaches(t *testing.T) {
	server, log := machinePlatform(t)
	env := withClient(customEnv(t, server.URL, oneProfile))
	for range 3 {
		if got := winkRun(env, "", "api", "/api/profile"); got.code != 0 {
			t.Fatalf("%+v", got)
		}
	}
	if log.minted() != 1 {
		t.Errorf("minted %d tokens for three runs", log.minted())
	}
	if printed := winkRun(env, "", "auth", "token"); printed.code != 0 || printed.stdout != machineAccess(1)+"\n" || log.minted() != 1 {
		t.Errorf("auth token: %+v", printed)
	}
}

// The secret must not reach the debug output, the config file, or the cache.
func TestClientSecretIsNeverShownOrKept(t *testing.T) {
	server, _ := machinePlatform(t)
	env := withClient(customEnv(t, server.URL, oneProfile))
	header := base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(clientID) + ":" + url.QueryEscape(clientSecret)))
	got := winkRun(env, "", "--debug", "api", "/api/profile")
	// The trace has to be there for its being free of the secret to mean anything.
	if got.code != 0 || !strings.Contains(got.stderr, "/oauth2/token") {
		t.Fatalf("%+v", got)
	}
	for name, text := range map[string]string{"stdout": got.stdout, "stderr": got.stderr} {
		for _, secret := range []string{clientSecret, url.QueryEscape(clientSecret), header} {
			if strings.Contains(text, secret) {
				t.Errorf("%s shows %q:\n%s", name, secret, text)
			}
		}
	}
	// Nor is it in anything on disk, the config file and the cache of the token alike.
	err := filepath.WalkDir(env["WINK_CONFIG_DIR"], func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, readErr := os.ReadFile(path) //nolint:gosec // a file of the test's own temporary directory
		if readErr == nil && (strings.Contains(string(data), clientSecret) || strings.Contains(string(data), url.QueryEscape(clientSecret))) {
			t.Errorf("%s holds the client secret", path)
		}
		return readErr
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAClientGivenByOneVariableAloneIsRefused(t *testing.T) {
	server, log := machinePlatform(t)
	for _, name := range []string{"WINK_CLIENT_ID", "WINK_CLIENT_SECRET"} {
		env := plus(customEnv(t, server.URL, oneProfile), name, "x")
		keep(t, env, idA, aLogin(server.URL))
		got := winkRun(env, "", "api", "/api/profile")
		if got.code != clierr.Usage || !strings.Contains(got.stderr, "WINK_CLIENT_ID and WINK_CLIENT_SECRET must be set together") {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if len(log.seen()) != 0 {
		t.Errorf("a stored login was used instead: %v", log.seen())
	}
}

func TestATokenWithWhiteSpaceInsideIsRefusedWithoutShowingIt(t *testing.T) {
	server, _ := machinePlatform(t)
	env := plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", "abc def-secret")
	got := winkRun(env, "", "api", "/api/profile")
	if got.code != clierr.Usage || strings.Contains(got.stdout+got.stderr, "def-secret") {
		t.Errorf("%+v", got)
	}
}

func TestCredentialsOfTheEnvironmentAreNotSentToHostsThatAreNotWinks(t *testing.T) {
	server, log := machinePlatform(t)
	for name, env := range map[string]map[string]string{
		"token":  plus(authEnv(t, server.URL, oneProfile), "WINK_TOKEN", staticToken),
		"client": withClient(authEnv(t, server.URL, oneProfile)),
	} {
		got := winkRun(env, "", "api", "/api/profile")
		if got.code != clierr.Usage || !strings.Contains(got.stderr, "WINK_ALLOW_CUSTOM_HOSTS") {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if len(server.asked()) != 0 || log.minted() != 0 {
		t.Errorf("something was sent: %v", server.asked())
	}
	// Wink's own hosts need no say-so.
	if err := checkEnvHosts(config.Preset("staging"), func(string) string { return "" }); err != nil {
		t.Errorf("staging: %v", err)
	}
}

func TestWhiteSpaceAroundTheClientVariablesIsIgnored(t *testing.T) {
	server, log := machinePlatform(t)
	env := plus(plus(customEnv(t, server.URL, oneProfile), "WINK_CLIENT_ID", " "+clientID+"\n"), "WINK_CLIENT_SECRET", clientSecret+"\n")
	if got := winkRun(env, "", "api", "/api/profile"); got.code != 0 || log.minted() != 1 {
		t.Errorf("%+v", got)
	}
	blank := plus(customEnv(t, server.URL, oneProfile), "WINK_CLIENT_ID", "  ")
	keep(t, blank, idA, aLogin(server.URL))
	if got := winkRun(blank, "", "api", "/api/profile"); got.code != 0 || log.minted() != 1 {
		t.Errorf("a blank id is not set, so the stored login is used: %+v", got)
	}
}

func TestEmptyStandardInputLeavesTheSecretOfTheEnvironment(t *testing.T) {
	server, log := machinePlatform(t)
	env := withClient(customEnv(t, server.URL, ""))
	if got := loginAsClient(env, "", "--client-secret-stdin"); got.code != 0 || log.minted() != 1 {
		t.Errorf("%+v", got)
	}
}

func TestAnEmptyWinkTokenIsNotSet(t *testing.T) {
	server, log := machinePlatform(t)
	env := withClient(plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", ""))
	if got := winkRun(env, "", "api", "/api/profile"); got.code != 0 || log.minted() != 1 {
		t.Errorf("%+v", got)
	}
}

func TestARefusedClientFailsWithoutAdviceToLogIn(t *testing.T) {
	server, _ := machinePlatform(t)
	env := plus(withClient(customEnv(t, server.URL, oneProfile)), "WINK_CLIENT_SECRET", "wrong-secret-9")
	got := winkRun(env, "", "api", "/api/profile")
	if got.code != int(clierr.AuthRequired) || strings.Contains(got.stderr, "wrong-secret-9") || strings.Contains(got.stderr, "wink auth login") ||
		!strings.Contains(got.stderr, "client id and secret") {
		t.Errorf("%+v", got)
	}
}

func TestStatusSaysWhichCredentialIsInUse(t *testing.T) {
	server, _ := machinePlatform(t)
	base := customEnv(t, server.URL, oneProfile)
	keep(t, base, idA, aLogin(server.URL))
	tests := map[string]struct {
		env    map[string]string
		source string
		typ    string
	}{
		"token":   {plus(base, "WINK_TOKEN", staticToken), "WINK_TOKEN", "token"},
		"client":  {withClient(base), "WINK_CLIENT_ID", "client_credentials"},
		"profile": {base, "profile", "device"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := winkRun(tt.env, "", "auth", "status")
			status := decode[authStatus](t, got)
			if got.code != 0 || status.Source != tt.source || status.Type != tt.typ || status.State != stateOK {
				t.Errorf("%+v %+v", got, status)
			}
			if tt.source != "profile" && status.Profile != "" {
				t.Errorf("a profile is named for a credential of the environment: %q", status.Profile)
			}
		})
	}
}

func TestStatusOfAMachineClientShowsWhoItActsAs(t *testing.T) {
	server, _ := machinePlatform(t)
	got := winkRun(withClient(customEnv(t, server.URL, oneProfile)), "", "auth", "status")
	status := decode[authStatus](t, got)
	if status.UserID != "u-robot" || status.ExpiresAt == "" || len(status.Scopes) != 1 {
		t.Errorf("%+v", status)
	}
}

func TestStatusOfARejectedTokenBlamesTheTokenNotTheProfile(t *testing.T) {
	server, _ := machinePlatform(t)
	env := plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", "not-accepted-token")
	got := winkRun(env, "", "auth", "status")
	status := decode[authStatus](t, got)
	if got.code != int(clierr.AuthRequired) || status.State != stateRejected || !strings.Contains(status.Error, "WINK_TOKEN") ||
		strings.Contains(status.Error, "wink auth login") || strings.Contains(got.stdout+got.stderr, "not-accepted-token") {
		t.Errorf("%+v %+v", got, status)
	}
}

func TestStatusAllWarnsThatTheEnvironmentReplacesTheProfiles(t *testing.T) {
	server, _ := machinePlatform(t)
	env := plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", staticToken)
	keep(t, env, idA, aLogin(server.URL))
	got := winkRun(env, "", "auth", "status", "--all")
	if got.code != 0 || !strings.Contains(got.stderr, "WINK_TOKEN is set") {
		t.Errorf("%+v", got)
	}
}

func loginAsClient(env map[string]string, secret string, args ...string) outcome {
	return winkRun(env, secret, append([]string{"auth", "login", "--client-credentials"}, args...)...)
}

func TestLoginAsAMachineClientStoresTheClientAndMintsAgain(t *testing.T) {
	server, log := machinePlatform(t)
	env := customEnv(t, server.URL, "")
	got := loginAsClient(env, clientSecret+"\n", "--client-id", clientID, "--client-secret-stdin", "--debug")
	if got.code != 0 || log.minted() != 1 {
		t.Fatalf("%+v", got)
	}
	for _, secret := range []string{clientSecret, url.QueryEscape(clientSecret)} {
		if strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("the secret is shown: %s", got.stderr)
		}
	}
	// Whose accounts it reaches is said plainly.
	if !strings.Contains(got.stderr, "acts as Robot") {
		t.Errorf("stderr = %q", got.stderr)
	}
	saved, found := storedLogin(t, env, "default")
	if !found || saved.Kind != credential.ClientCredentials || saved.ClientID != clientID || saved.ClientSecret.Reveal() != clientSecret ||
		saved.RefreshToken != "" {
		t.Fatalf("stored login = %+v", saved)
	}
	// With nothing in the environment the stored login is used, and mints again when its token has ended.
	saved.Expiry = saved.Expiry.Add(-9 * 3600e9)
	profile, _ := stored(t, env).Get("default")
	keep(t, env, profile.ID, saved)
	if call := winkRun(env, "", "api", "/api/profile"); call.code != 0 || log.minted() != 2 || log.seen()[len(log.seen())-1] != "Bearer "+machineAccess(2) {
		t.Errorf("%+v %v", call, log.seen())
	}
	if data, err := os.ReadFile(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")); err != nil || strings.Contains(string(data), clientSecret) {
		t.Errorf("config file: %v %s", err, data)
	}
}

func TestLoginAsAMachineClientTakesTheClientFromTheEnvironment(t *testing.T) {
	server, log := machinePlatform(t)
	env := withClient(customEnv(t, server.URL, ""))
	got := loginAsClient(env, "")
	if got.code != 0 || log.minted() != 1 || !strings.Contains(got.stderr, "WINK_CLIENT_ID is set, so it is used instead") {
		t.Errorf("%+v", got)
	}
}

func TestLoginAsAMachineClientRefusesWhatCannotWork(t *testing.T) {
	server, log := machinePlatform(t)
	env := customEnv(t, server.URL, "")
	tests := map[string][]string{
		"no id":                  {"--client-secret-stdin"},
		"no secret":              {"--client-id", clientID},
		"scopes":                 {"--client-id", clientID, "--client-secret-stdin", "--scopes", "booking.read"},
		"no browser":             {"--client-id", clientID, "--client-secret-stdin", "--no-browser"},
		"client flags on device": nil,
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			var got outcome
			if args == nil {
				got = winkRun(env, clientSecret, "auth", "login", "--client-id", clientID)
			} else {
				got = loginAsClient(env, clientSecret, args...)
			}
			if got.code != clierr.Usage {
				t.Errorf("%+v", got)
			}
		})
	}
	if log.minted() != 0 || len(server.asked()) != 0 {
		t.Errorf("something was sent: %v", server.asked())
	}
}

func TestLoginAsAMachineClientTakesNoSecretFlag(t *testing.T) {
	server, _ := machinePlatform(t)
	got := loginAsClient(customEnv(t, server.URL, ""), "", "--client-id", clientID, "--client-secret", clientSecret)
	if got.code != clierr.Usage || strings.Contains(got.stderr, clientSecret) {
		t.Errorf("%+v", got)
	}
}

func TestLoginAsARefusedClientStoresNothing(t *testing.T) {
	server, _ := machinePlatform(t)
	env := customEnv(t, server.URL, "")
	got := loginAsClient(env, "wrong-secret-77", "--client-id", clientID, "--client-secret-stdin")
	if got.code != int(clierr.AuthRequired) || strings.Contains(got.stdout+got.stderr, "wrong-secret-77") {
		t.Errorf("%+v", got)
	}
	if _, found := storedLogin(t, env, "default"); found {
		t.Error("a login was stored")
	}
}

func TestLogoutWarnsThatTheEnvironmentStays(t *testing.T) {
	server, _ := machinePlatform(t)
	env := plus(customEnv(t, server.URL, oneProfile), "WINK_TOKEN", staticToken)
	keep(t, env, idA, aLogin(server.URL))
	if got := logout(env); got.code != 0 || !strings.Contains(got.stderr, "WINK_TOKEN is set, and signing out does not end it") {
		t.Errorf("%+v", got)
	}
}
