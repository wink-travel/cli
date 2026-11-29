package credential_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

const profile = "0123456789abcdef0123456789abcdef"

// stored gives the access token of a stored login, as the token source of #7 will.
type stored struct {
	store *credential.Store
	hosts config.Hosts
}

func (s stored) Token(ctx context.Context) (string, error) {
	login, err := s.store.Load(ctx, profile, s.hosts)
	return login.AccessToken.Reveal(), err
}

func (stored) Refresh(context.Context, string) (string, error) { return "", nil }

func TestAStoredTokenStaysOutOfTheTrace(t *testing.T) {
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("Authorization")
		w.Header().Set("X-Echo", sent)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	hosts := config.Hosts{API: server.URL, Integrations: server.URL, IAM: server.URL}
	store := credential.NewStore(credential.Options{Dir: filepath.Join(t.TempDir(), "c"), Insecure: true})
	login := credential.Login{Kind: credential.Device, AccessToken: "fake-stored-token-123", RefreshToken: "fake-stored-refresh", Hosts: hosts} //nolint:gosec // obvious fakes
	if err := store.Save(context.Background(), profile, login); err != nil {
		t.Fatal(err)
	}
	var trace bytes.Buffer
	client := api.New(api.Options{Hosts: hosts, Tokens: stored{store, hosts}, Debug: &trace})
	_, err := client.Do(context.Background(), api.Request{Path: "/x"})
	if err == nil || sent != "Bearer fake-stored-token-123" {
		t.Fatalf("%q, %v", sent, err)
	}
	if shown := trace.String() + err.Error(); strings.Contains(shown, "fake-stored") || !strings.Contains(shown, "Authorization: [redacted]") {
		t.Errorf("%s", shown)
	}
}
