package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

// Characters that have to be form-encoded in a Basic header.
const (
	machineID     = "app id:1"
	machineSecret = "s3cr/t+key:?x" //nolint:gosec // a fake secret for the fake server
	machineLife   = 8 * time.Hour
)

// machines is a fake sign-in server for machine clients: its tokens last eight hours and have no
// refresh token.
type machines struct {
	*httptest.Server
	mu     sync.Mutex
	mints  int
	forms  []url.Values
	status int
	// refusal is the OAuth error sent for a client it does not know.
	refusal string
}

func accessOf(mint int) string { return "machine-access-" + strconv.Itoa(mint) }

func newMachines(t *testing.T) *machines {
	t.Helper()
	m := &machines{}
	m.Server = httptest.NewServer(m)
	t.Cleanup(m.Close)
	return m
}

func (m *machines) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = r.ParseForm()
	m.forms = append(m.forms, r.PostForm)
	id, secret, ok := r.BasicAuth()
	id, _ = url.QueryUnescape(id)
	secret, _ = url.QueryUnescape(secret)
	switch {
	case m.status != 0:
		w.WriteHeader(m.status)
		_, _ = w.Write([]byte(m.refusal))
	case r.URL.Path != tokenPath || !ok || id != machineID || secret != machineSecret || r.PostForm.Get("grant_type") != clientGrant:
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	default:
		m.mints++
		_, _ = w.Write([]byte(`{"access_token":"` + accessOf(m.mints) + `","token_type":"Bearer","expires_in":28800,"scope":"booking.read account.read"}`))
	}
}

func (m *machines) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.mints
}

func (m *machines) hosts() config.Hosts {
	return config.Hosts{API: m.URL, Integrations: m.URL, IAM: m.URL}
}

func (m *machines) options() api.Options { return api.Options{Hosts: m.hosts()} }

func TestMintSendsTheClientAsBasicAndAsksForNothingElse(t *testing.T) {
	m := newMachines(t)
	tokens, err := Mint(context.Background(), api.New(m.options()), machineID, machineSecret, start)
	if err != nil {
		t.Fatal(err)
	}
	if tokens.AccessToken.Reveal() != accessOf(1) || tokens.RefreshToken != "" {
		t.Errorf("tokens = %+v", tokens)
	}
	if want := start.Add(machineLife); !tokens.Expiry.Equal(want) {
		t.Errorf("expiry = %v, want %v", tokens.Expiry, want)
	}
	if len(tokens.Scopes) != 2 {
		t.Errorf("scopes = %v", tokens.Scopes)
	}
	// client_secret_basic: the client is in the header, never in the body.
	if form := m.forms[0]; form.Get("client_secret") != "" || form.Get("client_id") != "" || len(form) != 1 {
		t.Errorf("form = %v", form)
	}
}

func TestMintExplainsARefusedClientWithoutTheSecret(t *testing.T) {
	m := newMachines(t)
	_, err := Mint(context.Background(), api.New(m.options()), machineID, "wrong-secret", start)
	if clierr.CodeOf(err) != clierr.AuthRequired {
		t.Fatalf("code = %d, err = %v", clierr.CodeOf(err), err)
	}
	if !strings.Contains(err.Error(), "client id and secret") || strings.Contains(err.Error(), "wrong-secret") {
		t.Errorf("err = %v", err)
	}
}

func TestMintKeepsTheExitCodeOfAFailingServer(t *testing.T) {
	m := newMachines(t)
	m.status, m.refusal = http.StatusServiceUnavailable, `{"error":"temporarily_unavailable"}`
	_, err := Mint(context.Background(), api.New(m.options()), machineID, machineSecret, start)
	if err == nil || clierr.CodeOf(err) == clierr.AuthRequired {
		t.Errorf("a server that fails must not read as a refused client: %v", err)
	}
}

func TestMintBlanksTheSecretWhereTheServerRepeatsIt(t *testing.T) {
	m := newMachines(t)
	m.status, m.refusal = http.StatusBadRequest, `{"error":"invalid_request","error_description":"bad `+machineSecret+`"}`
	_, err := Mint(context.Background(), api.New(m.options()), machineID, machineSecret, start)
	if err == nil || strings.Contains(err.Error(), machineSecret) {
		t.Errorf("err = %v", err)
	}
}

func machineSource(m *machines, store *credential.Store, now func() time.Time) *MachineSource {
	return NewMachineSource(MachineOptions{ClientID: machineID, Secret: machineSecret, Store: store, API: m.options(), Now: now})
}

func at(now *time.Time) func() time.Time { return func() time.Time { return *now } }

func TestMachineSourceMintsOnceAndCachesForTheNextRun(t *testing.T) {
	m, store, now := newMachines(t), plainStore(t.TempDir()), start
	first, err := machineSource(m, store, at(&now)).Token(context.Background())
	if err != nil || first != accessOf(1) {
		t.Fatalf("token = %q, %v", first, err)
	}
	// Another run: a new source over the same cache.
	again := machineSource(m, store, at(&now))
	second, err := again.Token(context.Background())
	if err != nil || second != first || m.count() != 1 {
		t.Errorf("token = %q, %v after %d mints, want the cached %q", second, err, m.count(), first)
	}
	if _, ok := again.Current(); !ok {
		t.Error("the token of the cache is not reported as current")
	}
}

func TestMachineSourceMintsAgainBeforeTheTokenEnds(t *testing.T) {
	m, store, now := newMachines(t), plainStore(t.TempDir()), start
	source := machineSource(m, store, at(&now))
	if _, err := source.Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = start.Add(machineLife - refreshEarly + time.Second)
	got, err := source.Token(context.Background())
	if err != nil || got != accessOf(2) {
		t.Errorf("token = %q, %v, want a new one", got, err)
	}
	// And the new one is what the next run finds.
	next, err := machineSource(m, store, at(&now)).Token(context.Background())
	if err != nil || next != accessOf(2) || m.count() != 2 {
		t.Errorf("token = %q, %v after %d mints", next, err, m.count())
	}
}

func TestMachineSourceRefreshMintsOnlyWhenNothingNewerIsCached(t *testing.T) {
	m, store, now := newMachines(t), plainStore(t.TempDir()), start
	source := machineSource(m, store, at(&now))
	first, _ := source.Token(context.Background())
	replaced, err := source.Refresh(context.Background(), first)
	if err != nil || replaced != accessOf(2) {
		t.Fatalf("refresh = %q, %v", replaced, err)
	}
	// Told that an older token was rejected, it hands out the newer one it holds.
	again, err := source.Refresh(context.Background(), first)
	if err != nil || again != replaced || m.count() != 2 {
		t.Errorf("refresh = %q, %v after %d mints", again, err, m.count())
	}
}

func TestMachineSourceDoesNotTakeACachedTokenForAWrongSecret(t *testing.T) {
	m, store, now := newMachines(t), plainStore(t.TempDir()), start
	if _, err := machineSource(m, store, at(&now)).Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	wrong := NewMachineSource(MachineOptions{ClientID: machineID, Secret: "rotated", Store: store, API: m.options(), Now: at(&now)})
	if _, err := wrong.Token(context.Background()); clierr.CodeOf(err) != clierr.AuthRequired {
		t.Errorf("a token cached for the right secret was given: %v", err)
	}
}

func TestMachineSourceWorksWithoutAnyCache(t *testing.T) {
	m, now := newMachines(t), start
	source := machineSource(m, nil, at(&now))
	for range 3 {
		if got, err := source.Token(context.Background()); err != nil || got != accessOf(1) {
			t.Fatalf("token = %q, %v", got, err)
		}
	}
	if m.count() != 1 {
		t.Errorf("minted %d times in one run", m.count())
	}
}

func TestMachineSourceStillWorksWhenTheCacheCannotBeWritten(t *testing.T) {
	m, now := newMachines(t), start
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// A directory that is a file: nothing can be saved there.
	source := machineSource(m, plainStore(filepath.Join(blocked, "credentials")), at(&now))
	if got, err := source.Token(context.Background()); err != nil || got != accessOf(1) {
		t.Errorf("token = %q, %v", got, err)
	}
}

func TestMachineSourceNeverKeepsTheSecret(t *testing.T) {
	m, dir, now := newMachines(t), t.TempDir(), start
	if _, err := machineSource(m, plainStore(dir), at(&now)).Token(context.Background()); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cache was written: %v", err)
	}
	for _, name := range files {
		data, err := os.ReadFile(name) //nolint:gosec // a file of the test's own temporary directory
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), machineSecret) || strings.Contains(string(data), url.QueryEscape(machineSecret)) {
			t.Errorf("%s holds the client secret", name)
		}
	}
}

func TestMachineSourceFailsWithAnAdviceOfItsOwnWhenTheClientIsRefused(t *testing.T) {
	m, now := newMachines(t), start
	source := NewMachineSource(MachineOptions{ClientID: machineID, Secret: "nope", API: m.options(), Now: at(&now)})
	_, err := source.Token(context.Background())
	if clierr.CodeOf(err) != clierr.AuthRequired || strings.Contains(err.Error(), "wink auth login") {
		t.Errorf("err = %v", err)
	}
}

func TestCacheIDsDifferByClientServerAndSecretAndLookLikeProfileIDs(t *testing.T) {
	a := CacheID(config.Hosts{IAM: "https://a"}, "one", "s")
	if len(a) != 32 || a == CacheID(config.Hosts{IAM: "https://a"}, "two", "s") || a == CacheID(config.Hosts{IAM: "https://b"}, "one", "s") ||
		a == CacheID(config.Hosts{IAM: "https://a"}, "one", "other") {
		t.Errorf("ids = %q", a)
	}
}

func TestStaticSourceGivesTheTokenAndNothingElse(t *testing.T) {
	source := NewStaticSource("abc")
	if got, err := source.Token(context.Background()); got != "abc" || err != nil {
		t.Errorf("token = %q, %v", got, err)
	}
	if got, err := source.Unexpired(context.Background()); got != "abc" || err != nil {
		t.Errorf("unexpired = %q, %v", got, err)
	}
	if got, err := source.Refresh(context.Background(), "abc"); got != "" || err != nil {
		t.Errorf("refresh = %q, %v", got, err)
	}
}

// A stored machine login mints again, with the secret it holds, when its token has ended.
func TestSourceMintsAgainForAStoredMachineLogin(t *testing.T) {
	m, dir, now := newMachines(t), t.TempDir(), start
	store := plainStore(dir)
	login := credential.Login{
		Kind: credential.ClientCredentials, AccessToken: "old", Expiry: start.Add(-time.Hour), Hosts: m.hosts(),
		ClientID: machineID, ClientSecret: machineSecret,
	}
	if err := store.Save(context.Background(), profile, login); err != nil {
		t.Fatal(err)
	}
	source := NewSource(SourceOptions{Store: store, ProfileID: profile, API: m.options(), Now: at(&now)})
	got, err := source.Unexpired(context.Background())
	if err != nil || got != accessOf(1) {
		t.Fatalf("token = %q, %v", got, err)
	}
	saved, err := store.Load(context.Background(), profile, m.hosts())
	if err != nil || saved.ClientSecret != machineSecret || saved.ClientID != machineID || saved.Kind != credential.ClientCredentials {
		t.Errorf("stored login = %+v, %v", saved, err)
	}
	// A token the platform rejected is replaced the same way.
	replaced, err := source.Refresh(context.Background(), got)
	if err != nil || replaced != accessOf(2) {
		t.Errorf("refresh = %q, %v", replaced, err)
	}
}

// A machine login without a secret has nothing to renew itself with, as a device login without a refresh
// token.
func TestSourceGivesAMachineLoginWithoutASecretAsItIs(t *testing.T) {
	m, dir, now := newMachines(t), t.TempDir(), start
	store := plainStore(dir)
	login := credential.Login{Kind: credential.ClientCredentials, AccessToken: "kept", Expiry: start.Add(time.Hour), Hosts: m.hosts()}
	if err := store.Save(context.Background(), profile, login); err != nil {
		t.Fatal(err)
	}
	source := NewSource(SourceOptions{Store: store, ProfileID: profile, API: m.options(), Now: at(&now)})
	if got, err := source.Token(context.Background()); err != nil || got != "kept" || m.count() != 0 {
		t.Errorf("token = %q, %v after %d mints", got, err, m.count())
	}
	if _, err := source.Unexpired(context.Background()); err != nil {
		t.Errorf("unexpired: %v", err)
	}
	now = start.Add(2 * time.Hour)
	if _, err := source.Unexpired(context.Background()); !errors.Is(err, ErrExpired) {
		t.Errorf("an ended login without a secret: %v", err)
	}
}
