package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

func fakeJWT(userID, name string) string {
	claims := `{"user_id":"` + userID + `","username":"` + name + `@example.test","full_name":"` + name + `"}`
	return "fakehead." + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".fakesig"
}

const deviceCode, refreshToken = "fake-device-code-9876", "fake-refresh-token-5555"

// platform is a fake sign-in server and API in one.
type platform struct {
	*httptest.Server
	access        string
	tokenError    string
	profileStatus int
	requests      []string
	scopes        string
	// approving runs while the person is approving.
	approving func()
}

func newPlatform(t *testing.T) *platform {
	t.Helper()
	p := &platform{access: fakeJWT("u-1", "Alice"), profileStatus: http.StatusOK}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		p.requests = append(p.requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oauth2/device_authorization":
			p.scopes = r.PostForm.Get("scope")
			_, _ = io.WriteString(w, `{"device_code":"`+deviceCode+`","user_code":"BCDF-GHJK","verification_uri":"`+p.URL+
				`/activate","verification_uri_complete":"`+p.URL+`/activate?user_code=BCDF-GHJK","expires_in":300,"interval":1}`)
		case "/oauth2/token":
			if p.approving != nil {
				p.approving()
			}
			if p.tokenError != "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"`+p.tokenError+`","error_description":"`+deviceCode+`"}`)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"`+p.access+`","refresh_token":"`+refreshToken+`","expires_in":3600,"scope":"account.read"}`)
		case "/api/profile":
			w.Header().Set("X-Echo", r.Header.Get("Authorization"))
			w.WriteHeader(p.profileStatus)
			_, _ = io.WriteString(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(p.Close)
	return p
}

// env is a fresh configuration whose hosts are the fake platform.
func (p *platform) env(t *testing.T, content string) map[string]string {
	t.Helper()
	env := configDir(t, content)
	env["WINK_API_HOST"], env["WINK_INTEGRATIONS_HOST"], env["WINK_IAM_HOST"] = p.URL, p.URL, p.URL
	return env
}

// seams replaces time, the browser and BROWSER for one test.
type seams struct {
	opened []string
	vars   map[string]string
}

func newSeams(t *testing.T) *seams {
	t.Helper()
	s := &seams{vars: map[string]string{}}
	clock, opener, lookup, keyring := loginClock, openBrowser, lookupEnv, testKeyring
	t.Cleanup(func() { loginClock, openBrowser, lookupEnv, testKeyring = clock, opener, lookup, keyring })
	testKeyring = &fakeKeyring{items: map[string]string{}}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	loginClock = auth.Clock{
		Now:   func() time.Time { return now },
		Sleep: func(ctx context.Context, d time.Duration) error { now = now.Add(d); return ctx.Err() },
	}
	openBrowser = func(_ string, args ...string) error {
		s.opened = append(s.opened, args[len(args)-1])
		return nil
	}
	lookupEnv = func(name string) (string, bool) {
		value, ok := s.vars[name]
		return value, ok
	}
	return s
}

// login runs wink with a terminal, or not, on both streams.
func login(ctx context.Context, terminal bool, env map[string]string, args ...string) outcome {
	io, stdout, stderr := testIO(terminal)
	io.ErrTTY = terminal
	io.Getenv = func(name string) string { return env[name] }
	code := ExecuteContext(ctx, testInfo, append([]string{"auth", "login"}, args...), io)
	return outcome{code, stdout.String(), stderr.String()}
}

var ctxb = context.Background()

func storedLogin(t *testing.T, env map[string]string, profile string) (credential.Login, bool) {
	t.Helper()
	p, ok := stored(t, env).Get(profile)
	if !ok || p.ID == "" {
		return credential.Login{}, false
	}
	store := credential.NewStore(credential.Options{Dir: filepath.Join(env["WINK_CONFIG_DIR"], "credentials"), Keyring: testKeyring})
	got, found, err := store.Inspect(ctxb, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	return got, found
}

// untouched is everything in the configuration directory.
func snapshot(t *testing.T, env map[string]string) string {
	t.Helper()
	var all strings.Builder
	err := filepath.Walk(env["WINK_CONFIG_DIR"], func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || strings.HasSuffix(path, ".lock") {
			return err
		}
		content, err := os.ReadFile(path) //nolint:gosec // test files
		all.WriteString(path + "=" + string(content) + ";")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all.String()
}

func noSecrets(t *testing.T, p *platform, got outcome) {
	t.Helper()
	for _, secret := range []string{p.access, "fakehead", refreshToken, deviceCode} {
		if strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("%q is shown:\n%s\n%s", secret, got.stdout, got.stderr)
		}
	}
}

func TestLoginOnATerminal(t *testing.T) {
	p, s := newPlatform(t), newSeams(t)
	env := p.env(t, "")
	got := login(ctxb, true, env, "--debug")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.stderr, p.URL+"/activate") || !strings.Contains(got.stderr, "BCDF-GHJK") || !strings.Contains(got.stderr, "Signed in as Alice") {
		t.Errorf("stderr = %q", got.stderr)
	}
	if got.stdout != "Logged in as Alice (Alice@example.test) on prod.\n" {
		t.Errorf("stdout = %q", got.stdout)
	}
	if !slices.Equal(s.opened, []string{p.URL + "/activate?user_code=BCDF-GHJK"}) {
		t.Errorf("opened %v", s.opened)
	}
	if !slices.Equal(p.requests, []string{"POST /oauth2/device_authorization", "POST /oauth2/token", "GET /api/profile"}) {
		t.Errorf("%v", p.requests)
	}
	if strings.Contains(p.scopes, "openid") || len(strings.Fields(p.scopes)) != 27 {
		t.Errorf("scopes = %q", p.scopes)
	}
	saved, found := storedLogin(t, env, "default")
	if !found || saved.AccessToken.Reveal() != p.access || saved.RefreshToken.Reveal() != refreshToken || saved.Kind != credential.Device ||
		saved.Hosts != (config.Hosts{API: p.URL, Integrations: p.URL, IAM: p.URL}) {
		t.Errorf("%+v, %v", saved, found)
	}
	if prof, _ := stored(t, env).Get("default"); prof.Env != "" || prof.APIHost != "" {
		t.Errorf("profile = %+v", prof)
	}
	if !strings.Contains(got.stderr, "not saved in the profile") {
		t.Errorf("hosts from variables were not mentioned: %q", got.stderr)
	}
	noSecrets(t, p, got)
}

func TestLoginWithoutATerminal(t *testing.T) {
	p, s := newPlatform(t), newSeams(t)
	got := login(ctxb, false, p.env(t, ""))
	if got.code != 0 || len(s.opened) != 0 {
		t.Fatalf("%+v, opened %v", got, s.opened)
	}
	var relay struct {
		UserCode string `json:"user_code"`
		URI      string `json:"verification_uri"`
		Complete string `json:"verification_uri_complete"`
		Expires  int    `json:"expires_in"`
	}
	line := ""
	for _, l := range strings.Split(got.stderr, "\n") {
		if strings.HasPrefix(l, "{") {
			line = l
		}
	}
	if err := json.Unmarshal([]byte(line), &relay); err != nil || relay.UserCode != "BCDF-GHJK" || relay.URI != p.URL+"/activate" || relay.Expires != 300 {
		t.Errorf("%v: %q", err, got.stderr)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(got.stdout), &result); err != nil {
		t.Fatalf("%v: %q", err, got.stdout)
	}
	if result["userId"] != "u-1" || result["username"] != "Alice@example.test" || result["name"] != "Alice" || result["profile"] != "default" ||
		result["env"] != "prod" || result["storage"] != "keychain" || result["expiresAt"] != "2026-01-01T01:00:01Z" {
		t.Errorf("%v", result)
	}
	noSecrets(t, p, got)
}

func TestTheBrowserIsOpenedOnlyWhenWanted(t *testing.T) {
	p, s := newPlatform(t), newSeams(t)
	if got := login(ctxb, true, p.env(t, ""), "--no-browser"); got.code != 0 || len(s.opened) != 0 {
		t.Errorf("--no-browser: %+v %v", got, s.opened)
	}
	s.vars["BROWSER"] = ""
	if got := login(ctxb, true, p.env(t, "")); got.code != 0 || len(s.opened) != 0 {
		t.Errorf("empty BROWSER: %+v %v", got, s.opened)
	}
	delete(s.vars, "BROWSER")
	openBrowser = func(string, ...string) error { return errors.New("no display") }
	if got := login(ctxb, true, p.env(t, "")); got.code != 0 || !strings.Contains(got.stderr, "Could not open a browser") {
		t.Errorf("broken browser: %+v", got)
	}
}

func TestScopesCanBeNarrowed(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	got := login(ctxb, false, p.env(t, ""), "--scopes", "account.read,openid,booking.read")
	if got.code != 0 || p.scopes != "account.read booking.read" || !strings.Contains(got.stderr, "openid") {
		t.Errorf("%+v %q", got, p.scopes)
	}
	if got := login(ctxb, false, p.env(t, ""), "--scopes", "openid"); got.code != 2 {
		t.Errorf("%+v", got)
	}
}

func TestInsecureStorage(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	testKeyring.fail = errors.New("locked")
	env := p.env(t, "")
	got := login(ctxb, false, env)
	if got.code != 1 || len(p.requests) != 0 || !strings.Contains(got.stderr, "WINK_INSECURE_STORAGE") {
		t.Fatalf("a failing keychain must stop before a code is asked for: %+v %v", got, p.requests)
	}
	got = login(ctxb, false, env, "--insecure-storage")
	if got.code != 0 || !strings.Contains(got.stdout, `"storage": "file"`) {
		t.Errorf("%+v", got)
	}
}

func TestClaimingAnUnusedProfile(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	got := login(ctxb, false, env, "--env", "staging")
	if got.code != 0 || !strings.Contains(got.stdout, `"env": "staging"`) {
		t.Fatalf("%+v", got)
	}
	if prof, _ := stored(t, env).Get("default"); prof.Env != "staging" || prof.ID == "" {
		t.Errorf("%+v", prof)
	}
	if _, found := storedLogin(t, env, "default"); !found {
		t.Error("no login")
	}
}

func TestLoginRefusals(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	const other = "profiles:\n  default:\n    env: staging\n"
	tests := []struct {
		name    string
		content string
		vars    map[string]string
		args    []string
		parts   []string
	}{
		{"another environment", other, nil, []string{"--env", "local"}, []string{"staging", "wink config configurations create local --env local", "--profile local"}},
		{"back to the default", other, nil, []string{"--env", "prod"}, []string{"staging"}},
		{"a profile with an account", "profiles:\n  default:\n    account: a\n", nil, []string{"--env", "staging"}, []string{"prod"}},
		{"a profile with a host", "profiles:\n  default:\n    api_host: https://example.test\n", nil, []string{"--env", "staging"}, []string{"prod"}},
		{"only a variable says another", "", map[string]string{"WINK_ENV": "staging"}, nil, []string{"WINK_ENV", "--env staging"}},
		{"unknown profile", "", nil, []string{"--profile", "nope"}, []string{"nope"}},
		{"an account flag", "", nil, []string{"--account", "x"}, []string{"--account"}},
		{"a bad insecure value", "", map[string]string{"WINK_INSECURE_STORAGE": "maybe"}, nil, []string{"WINK_INSECURE_STORAGE"}},
		{"custom api host", "", map[string]string{"WINK_IAM_HOST": "https://iam.wink.travel"}, nil, []string{"--allow-custom-hosts", "iam.wink.travel", p.URL}},
		{"custom host on staging", "profiles:\n  default:\n    env: staging\n", map[string]string{"WINK_IAM_HOST": "https://staging-iam.wink.travel", "WINK_API_HOST": "https://staging-api.wink.travel"}, nil, []string{"--allow-custom-hosts"}},
	}
	for _, tt := range tests {
		env := p.env(t, tt.content)
		for name, value := range tt.vars {
			env[name] = value
		}
		before := snapshot(t, env)
		got := login(ctxb, false, env, tt.args...)
		if got.code != 2 || got.stdout != "" {
			t.Errorf("%s: %+v", tt.name, got)
			continue
		}
		detail := parseError(t, got.stderr).Error.Detail
		for _, part := range tt.parts {
			if !strings.Contains(detail, part) {
				t.Errorf("%s: %q lacks %q", tt.name, detail, part)
			}
		}
		if snapshot(t, env) != before {
			t.Errorf("%s changed the configuration", tt.name)
		}
	}
	if len(p.requests) != 0 {
		t.Errorf("a code was asked for: %v", p.requests)
	}
}

func TestCustomHostsCanBeAllowed(t *testing.T) {
	err := checkCustomHosts(config.Hosts{API: "https://api.wink.travel", Integrations: "https://example.test", IAM: "https://iam.wink.travel"})
	if err == nil {
		t.Fatal("not noticed")
	}
	for _, env := range []string{"prod", "staging", "local"} {
		if err := checkCustomHosts(config.Preset(env)); err != nil {
			t.Errorf("%s: %v", env, err)
		}
	}
	// Wink's own hosts in each other's places are not as Wink set them either.
	own := config.Preset("prod")
	err = checkCustomHosts(config.Hosts{API: own.Integrations, Integrations: own.API, IAM: own.IAM})
	if err == nil || !strings.Contains(err.Error(), own.Integrations+" and "+own.API) {
		t.Errorf("swapped: %v", err)
	}
	// A sign-in server of one's own may go with any hosts.
	if err := checkCustomHosts(config.Hosts{API: "https://a.test", Integrations: "https://b.test", IAM: "https://c.test"}); err != nil {
		t.Error(err)
	}
}

func TestALoginForOtherServersIsNotReplaced(t *testing.T) {
	p, q := newPlatform(t), newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	before := snapshot(t, env)
	env["WINK_API_HOST"], env["WINK_INTEGRATIONS_HOST"], env["WINK_IAM_HOST"] = q.URL, q.URL, q.URL
	got := login(ctxb, false, env)
	if got.code != 2 || !strings.Contains(got.stderr, "other servers") || len(q.requests) != 0 || snapshot(t, env) != before {
		t.Errorf("%+v %v", got, q.requests)
	}
}

func TestAFailedLoginLeavesEverythingAsItWas(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	for _, tokenError := range []string{"access_denied", "expired_token", "invalid_client"} {
		p.tokenError = ""
		env := p.env(t, "")
		if got := login(ctxb, false, env); got.code != 0 {
			t.Fatalf("%+v", got)
		}
		before := snapshot(t, env)
		p.tokenError = tokenError
		got := login(ctxb, false, env, "--debug")
		if got.code == 0 || got.stdout != "" || snapshot(t, env) != before {
			t.Errorf("%s: %+v", tokenError, got)
		}
		noSecrets(t, p, got)
	}
	p.tokenError = "access_denied"
	env := p.env(t, "")
	if got := login(ctxb, false, env, "--env", "staging"); got.code != 3 || snapshot(t, env) != "" {
		t.Errorf("a refused claim: %+v %q", got, snapshot(t, env))
	}
	if len(testKeyring.items) > 3 {
		t.Errorf("keys left behind: %d", len(testKeyring.items))
	}
}

func TestInterruptingALoginLeavesEverythingAsItWas(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	ctx, cancel := context.WithCancel(ctxb)
	p.tokenError = "authorization_pending"
	p.approving = cancel
	got := login(ctx, false, env)
	if got.code != 1 || !strings.Contains(got.stderr, "login cancelled") || snapshot(t, env) != "" {
		t.Errorf("%+v %q", got, snapshot(t, env))
	}
}

// Once the platform has given out tokens, the first interrupt must not lose them.
func TestInterruptingAfterApprovalStillSaves(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	ctx, cancel := context.WithCancel(ctxb)
	defer cancel()
	// The interrupt arrives while the login is being saved.
	p.approving = func() { testKeyring.onSet = cancel }
	got := login(ctx, false, env)
	if _, found := storedLogin(t, env, "default"); !found {
		t.Errorf("the login was lost: %+v", got)
	}
	if got.code != 1 || !strings.Contains(got.stderr, "the login was saved") {
		t.Errorf("%+v", got)
	}
}

func TestAProfileChangedMeanwhile(t *testing.T) {
	changes := map[string]string{
		"deleted":             "profiles:\n  other:\n",
		"re-created":          "profiles:\n  work:\n    id: ffffffffffffffffffffffffffffffff\n  other:\n",
		"another environment": "profiles:\n  work:\n    env: local\n  other:\n",
		"given a host":        "profiles:\n  work:\n    iam_host: https://x.test\n  other:\n",
	}
	for name, content := range changes {
		p := newPlatform(t)
		newSeams(t)
		env := p.env(t, "profiles:\n  work:\n    id: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n  other:\n")
		file := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
		p.approving = func() {
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Error(err)
			}
		}
		got := login(ctxb, false, env, "--profile", "work")
		if got.code == 0 || !strings.Contains(got.stderr, "changed") {
			t.Errorf("%s: %+v", name, got)
		}
		if after, _ := os.ReadFile(file); string(after) != content { //nolint:gosec // test file
			t.Errorf("%s: the file was rewritten: %q", name, after)
		}
		if entries, err := filepath.Glob(filepath.Join(env["WINK_CONFIG_DIR"], "credentials", "*")); err == nil {
			for _, e := range entries {
				if !strings.HasSuffix(e, ".lock") {
					t.Errorf("%s: the login was left: %s", name, e)
				}
			}
		}
		if len(testKeyring.items) != 0 {
			t.Errorf("%s: %d keys left", name, len(testKeyring.items))
		}
	}
}

func TestAnotherUserIsPointedOut(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "profiles:\n  default:\n    account: acc-7\n")
	if got := login(ctxb, false, env); got.code != 0 || strings.Contains(got.stderr, "Warning: this profile") {
		t.Fatalf("%+v", got)
	}
	if got := login(ctxb, false, env); strings.Contains(got.stderr, "Warning: this profile") {
		t.Errorf("the same user: %+v", got)
	}
	p.access = fakeJWT("u-2", "Bob")
	got := login(ctxb, false, env)
	for _, part := range []string{"Warning: this profile was logged in as Alice", "Bob", "acc-7"} {
		if !strings.Contains(got.stderr, part) {
			t.Errorf("%q lacks %q", got.stderr, part)
		}
	}
}

func TestTheProfileCheck(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	p.profileStatus = http.StatusNotFound
	if got := login(ctxb, false, p.env(t, "")); got.code != 0 {
		t.Errorf("404: %+v", got)
	}
	for status, code := range map[int]int{401: 3, 403: 4, 500: 7} {
		p.profileStatus = status
		env := p.env(t, "")
		got := login(ctxb, false, env, "--debug")
		if got.code != code || !strings.Contains(got.stderr, "the login was saved") {
			t.Errorf("%d: %+v", status, got)
		}
		if _, found := storedLogin(t, env, "default"); !found {
			t.Errorf("%d: not saved", status)
		}
		noSecrets(t, p, got)
	}
}
