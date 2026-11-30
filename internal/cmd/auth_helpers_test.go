package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	idA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	idB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	idC = "cccccccccccccccccccccccccccccccc"
	// One profile, "default", whose login is idA.
	oneProfile = "profiles:\n  default:\n    id: " + idA + "\n"
)

// recording is a server that notes what it is asked before it answers.
type recording struct {
	*httptest.Server
	mu     sync.Mutex
	paths  []string
	bodies []string
	answer http.HandlerFunc
}

// asked and forms are copies: a request that was given up on may still be being served.
func (r *recording) asked() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.paths)
}

func (r *recording) forms() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.bodies)
}

func newRecording(t *testing.T, answer http.HandlerFunc) *recording {
	t.Helper()
	r := &recording{answer: answer}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		_ = request.ParseForm()
		r.mu.Lock()
		r.paths = append(r.paths, request.Method+" "+request.URL.Path)
		r.bodies = append(r.bodies, request.PostForm.Encode())
		r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		r.answer(w, request)
	}))
	t.Cleanup(r.Close)
	return r
}

func replying(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func writeConfig(t *testing.T, env map[string]string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// authEnv is a configuration holding profiles, whose hosts are server, with an empty keychain of its
// own.
func authEnv(t *testing.T, server, profiles string) map[string]string {
	t.Helper()
	previous := testKeyring
	t.Cleanup(func() { testKeyring = previous })
	testKeyring = &fakeKeyring{items: map[string]string{}}
	env := configDir(t, profiles)
	env["WINK_API_HOST"], env["WINK_INTEGRATIONS_HOST"], env["WINK_IAM_HOST"] = server, server, server
	return env
}

func hostsOf(server string) config.Hosts {
	return config.Hosts{API: server, Integrations: server, IAM: server}
}

// aLogin is a device login made against server that is good for an hour.
func aLogin(server string) credential.Login {
	return credential.Login{
		Kind: credential.Device, AccessToken: credential.Secret(fakeJWT("u-1", "Alice")), RefreshToken: refreshToken,
		Expiry: time.Now().Add(time.Hour).Truncate(time.Second), Scopes: []string{"account.read"}, Hosts: hostsOf(server),
	}
}

func storeOf(env map[string]string) *credential.Store {
	return credential.NewStore(credential.Options{Dir: filepath.Join(env["WINK_CONFIG_DIR"], "credentials"), Keyring: testKeyring})
}

// keep stores a login under the id.
func keep(t *testing.T, env map[string]string, id string, l credential.Login) {
	t.Helper()
	if err := storeOf(env).Save(ctxb, id, l); err != nil {
		t.Fatal(err)
	}
}

func authRun(ctx context.Context, terminal bool, env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(terminal)
	streams.Getenv = func(name string) string { return env[name] }
	code := ExecuteContext(ctx, testInfo, append([]string{"auth"}, args...), streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func logout(env map[string]string, args ...string) outcome {
	return authRun(ctxb, false, env, append([]string{"logout"}, args...)...)
}

func signedIn(t *testing.T, answer http.HandlerFunc) (*recording, map[string]string) {
	t.Helper()
	server := newRecording(t, answer)
	env := authEnv(t, server.URL, oneProfile)
	keep(t, env, idA, aLogin(server.URL))
	return server, env
}

// hidden fails when a token is shown.
func hidden(t *testing.T, got outcome) {
	t.Helper()
	for _, secret := range []string{"fakehead", refreshToken} {
		if strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("%q is shown:\n%s\n%s", secret, got.stdout, got.stderr)
		}
	}
}
