package cmd

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/credential"
)

// unrefreshable is a login that can be refreshed in principle, against a sign-in server that drops
// the connection. api answers everything else.
func unrefreshable(t *testing.T, expiry time.Time, api http.HandlerFunc) map[string]string {
	t.Helper()
	return refreshAnswering(t, expiry, api, func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
}

// refreshAnswering is a login that can be refreshed in principle, against a sign-in server that answers
// the refresh with token. api answers everything else.
func refreshAnswering(t *testing.T, expiry time.Time, api, token http.HandlerFunc) map[string]string {
	t.Helper()
	e := newEcho(t)
	e.answer = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth2/token" {
			token(w, r)
			return
		}
		api(w, r)
	}
	env := e.loggedIn(t, "")
	hosts := stored(t, env).Profiles["default"]
	login := credential.Login{Kind: credential.Device, AccessToken: accessToken, RefreshToken: "fake-refresh-1111", Expiry: expiry}
	login.Hosts.API, login.Hosts.Integrations, login.Hosts.IAM = hosts.APIHost, hosts.IntegrationsHost, hosts.IAMHost
	store := credential.NewStore(credential.Options{
		Dir: filepath.Join(env["WINK_CONFIG_DIR"], "credentials"), Keyring: testKeyring,
	})
	if err := store.Save(context.Background(), loginID, login); err != nil {
		t.Fatal(err)
	}
	return env
}

// A write that was refused, or never made, because the login could not be refreshed was not carried
// out, and a warning would send somebody looking for what did not happen.
func TestAPINoWarningWhenTheLoginCannotBeRefreshed(t *testing.T) {
	refused := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }
	for _, tt := range []struct {
		name   string
		expiry time.Time
		args   []string
	}{
		{"refused with 401", time.Now().Add(time.Hour), []string{"-X", "DELETE"}},
		{"expired before", time.Now().Add(-time.Hour), []string{"-X", "POST"}},
		{"expired before a page", time.Now().Add(-time.Hour), []string{"-F", "take=1", "--paginate"}},
	} {
		got := callAPI(unrefreshable(t, tt.expiry, refused), append([]string{"/api/x"}, tt.args...)...)
		if got.code == 0 || strings.Contains(got.stderr, "may have") || !strings.Contains(got.stderr, "/oauth2/token") {
			t.Errorf("%s: %+v", tt.name, got)
		}
	}
}

// A write without a connection, whatever the reason, never left.
func TestAPINoWarningWithoutAConnection(t *testing.T) {
	plain := newEcho(t)
	silent, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = silent.Close() })
	newSeams(t)
	for name, host := range map[string]string{
		"not a TLS server":      "https://" + strings.TrimPrefix(plain.URL, "http://"),
		"no TLS handshake ever": "https://" + silent.Addr().String(),
	} {
		env := configDir(t, "profiles:\n  default:\n    api_host: "+host+"\n")
		got := callAPI(env, "/api/x", "-X", "POST", "-H", ownAuth, "--timeout", "300ms")
		if got.code != 1 || strings.Contains(got.stderr, "may have") {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// A gateway that fails the refresh of the login is not a gateway that failed the write: the write was
// never sent, or was refused before it, so there is nothing to look for.
func TestAPINoWarningWhenTheGatewayFailsTheRefresh(t *testing.T) {
	for _, status := range []int{502, 504} {
		gateway := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }
		refused := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }
		for _, tt := range []struct {
			name   string
			expiry time.Time
			args   []string
		}{
			{"expired before", time.Now().Add(-time.Hour), []string{"-X", "POST"}},
			{"refused with 401", time.Now().Add(time.Hour), []string{"-X", "DELETE"}},
			{"expired before a page", time.Now().Add(-time.Hour), []string{"-F", "take=1", "--paginate"}},
		} {
			got := callAPI(refreshAnswering(t, tt.expiry, refused, gateway), append([]string{"/api/x"}, tt.args...)...)
			if got.code != 7 || strings.Contains(got.stderr, "may have") || !strings.Contains(got.stderr, "Bad Gateway") && status == 502 {
				t.Errorf("%d, %s: %+v", status, tt.name, got)
			}
		}
	}
}
