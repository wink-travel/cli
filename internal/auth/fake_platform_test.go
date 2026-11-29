package auth

import (
	"cmp"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

const profile = "0123456789abcdef0123456789abcdef"

// noKeychain keeps the tests off any real keychain.
type noKeychain struct{}

func (noKeychain) Get(context.Context, string) (string, error) { return "", credential.ErrNoKeychain }
func (noKeychain) Set(context.Context, string, string) error   { return credential.ErrNoKeychain }
func (noKeychain) Delete(context.Context, string) error        { return credential.ErrNoKeychain }

func plainStore(dir string) *credential.Store {
	return credential.NewStore(credential.Options{Dir: dir, Keyring: noKeychain{}, Insecure: true})
}

// rotating is a fake platform whose refresh tokens work once. Only its newest access token is
// accepted.
type rotating struct {
	*httptest.Server
	mu                sync.Mutex
	generation        int
	exchanges, reused int
	apiRequests       int
	// status, when set, is answered by the token endpoint instead of tokens.
	status int
	// refusal replaces the body sent with status.
	refusal string
	// answer replaces the body of a successful exchange.
	answer    string
	expiresIn int
	// during runs while an exchange is being answered.
	during func()
}

func access(generation int) string  { return "fake-access-" + strconv.Itoa(generation) }
func refresh(generation int) string { return "fake-refresh-" + strconv.Itoa(generation) }

func newRotating(t *testing.T) *rotating {
	t.Helper()
	p := &rotating{generation: 1, expiresIn: 3600}
	p.Server = httptest.NewServer(p)
	t.Cleanup(p.Close)
	return p
}

func (p *rotating) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path != tokenPath {
		p.apiRequests++
		if r.Header.Get("Authorization") != "Bearer "+access(p.generation) {
			w.WriteHeader(http.StatusUnauthorized)
		}
		_, _ = io.WriteString(w, "{}")
		return
	}
	p.exchanges++
	if p.during != nil {
		p.during()
	}
	switch {
	case p.status != 0:
		w.WriteHeader(p.status)
		_, _ = io.WriteString(w, cmp.Or(p.refusal, "{}"))
	case r.PostFormValue("refresh_token") != refresh(p.generation):
		p.reused++
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
	case p.answer != "":
		p.generation++
		_, _ = io.WriteString(w, p.answer)
	default:
		p.generation++
		_, _ = io.WriteString(w, `{"access_token":"`+access(p.generation)+`","refresh_token":"`+refresh(p.generation)+
			`","expires_in":`+strconv.Itoa(p.expiresIn)+`,"scope":"account.read"}`)
	}
}

func (p *rotating) hosts() config.Hosts {
	return config.Hosts{API: p.URL, Integrations: p.URL, IAM: p.URL}
}

// login is the first generation, with left until it expires.
func (p *rotating) login(left time.Duration) credential.Login {
	return credential.Login{
		Kind: credential.Device, AccessToken: credential.Secret(access(1)), RefreshToken: credential.Secret(refresh(1)),
		Expiry: start.Add(left), Scopes: []string{"booking.read"}, Hosts: p.hosts(),
	}
}

// session is a stored login and the source that reads it.
type session struct {
	platform *rotating
	dir      string
	store    *credential.Store
	source   *Source
	warnings []string
}

func newSession(t *testing.T, login func(*rotating) credential.Login) *session {
	t.Helper()
	s := &session{platform: newRotating(t), dir: t.TempDir()}
	s.store = plainStore(s.dir)
	if err := s.store.Save(context.Background(), profile, login(s.platform)); err != nil {
		t.Fatal(err)
	}
	s.source = s.newSource(api.Options{Hosts: s.platform.hosts()})
	return s
}

func (s *session) newSource(options api.Options) *Source {
	return NewSource(SourceOptions{
		Store: s.store, ProfileID: profile, API: options,
		Now:  func() time.Time { return start },
		Warn: func(w string) { s.warnings = append(s.warnings, w) },
	})
}

func expiring(left time.Duration) func(*rotating) credential.Login {
	return func(p *rotating) credential.Login { return p.login(left) }
}

func (s *session) stored(t *testing.T) credential.Login {
	t.Helper()
	login, err := s.store.Load(context.Background(), profile, s.platform.hosts())
	if err != nil {
		t.Fatal(err)
	}
	return login
}

// noTokens fails when text holds any token of the fake platform.
func noTokens(t *testing.T, text string) {
	t.Helper()
	if strings.Contains(text, "fake-access") || strings.Contains(text, "fake-refresh") {
		t.Errorf("a token is shown: %s", text)
	}
}
