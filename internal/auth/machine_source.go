package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/credential"
)

// StaticSource gives a bearer token as it was given: it is never refreshed, stored or looked into.
// It is the source of WINK_TOKEN.
type StaticSource struct{ token string }

// NewStaticSource returns a StaticSource of token.
func NewStaticSource(token string) StaticSource { return StaticSource{token} }

// Token returns the token.
func (s StaticSource) Token(context.Context) (string, error) { return s.token, nil }

// Unexpired returns the token. Nothing is known of when it ends: the platform says so when it does.
func (s StaticSource) Unexpired(context.Context) (string, error) { return s.token, nil }

// Refresh returns no token: there is nothing to replace one with.
func (StaticSource) Refresh(context.Context, string) (string, error) { return "", nil }

// MachineOptions configure a MachineSource.
type MachineOptions struct {
	ClientID string
	Secret   credential.Secret
	// Store caches the access token between runs. A nil Store caches nothing.
	Store *credential.Store
	// API is how to reach the sign-in server. Its Hosts are those the tokens are good for.
	API api.Options
	// Now defaults to time.Now.
	Now func() time.Time
}

// MachineSource gives the access token of a machine client whose id and secret it was given, minting a
// new one shortly before the old one ends, as there is no refresh token. A token is cached in the
// store, so that a series of runs mints one; a cache that cannot be read or written costs only another
// token. The secret itself is never stored. It implements api.TokenSource.
type MachineSource struct {
	options MachineOptions
	client  *api.Client

	mu   sync.Mutex
	held credential.Login
}

// NewMachineSource returns a MachineSource.
func NewMachineSource(options MachineOptions) *MachineSource {
	if options.Now == nil {
		options.Now = time.Now
	}
	signIn := options.API
	signIn.Tokens, signIn.Timeout = api.NoToken{}, refreshLimit
	return &MachineSource{options: options, client: api.New(signIn)}
}

// CacheID is the id under which the tokens of a client are cached for the sign-in server. It has the form
// of a profile id, since the cache is kept the way a profile's login is. The secret is part of what it is
// made from, so that a wrong or rotated secret finds no token of the right one; the id does not reveal it.
func CacheID(hosts config.Hosts, clientID string, secret credential.Secret) string {
	sum := sha256.Sum256([]byte("wink machine client\x00" + hosts.IAM + "\x00" + clientID + "\x00" + secret.Reveal()))
	return hex.EncodeToString(sum[:16])
}

func (s *MachineSource) id() string {
	return CacheID(s.options.API.Hosts, s.options.ClientID, s.options.Secret)
}

// fresh reports a login whose token has long enough left.
func (s *MachineSource) fresh(login credential.Login) bool {
	return login.AccessToken != "" && login.Expiry.Sub(s.options.Now()) >= refreshEarly
}

// cached returns the token held in memory or in the cache, when it is good for some time yet.
func (s *MachineSource) cached(ctx context.Context) (credential.Login, bool) {
	if s.fresh(s.held) {
		return s.held, true
	}
	if s.options.Store == nil {
		return credential.Login{}, false
	}
	login, err := s.options.Store.Load(ctx, s.id(), s.options.API.Hosts)
	if err != nil || login.Kind != credential.ClientCredentials || login.ClientID != s.options.ClientID || !s.fresh(login) {
		return credential.Login{}, false
	}
	return login, true
}

// Token returns the access token, minted first when there is none that is good for some time yet.
func (s *MachineSource) Token(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if login, ok := s.cached(ctx); ok {
		s.held = login
		return login.AccessToken.Reveal(), nil
	}
	return s.mint(ctx)
}

// Unexpired is Token: a token that is about to end is replaced, so none that has ended is given.
func (s *MachineSource) Unexpired(ctx context.Context) (string, error) { return s.Token(ctx) }

// Refresh replaces a token the platform rejected, unless another has been minted since.
func (s *MachineSource) Refresh(ctx context.Context, rejected string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if login, ok := s.cached(ctx); ok && login.AccessToken.Reveal() != rejected {
		s.held = login
		return login.AccessToken.Reveal(), nil
	}
	return s.mint(ctx)
}

// mint gets a new token and caches it.
func (s *MachineSource) mint(ctx context.Context) (string, error) {
	tokens, err := Mint(ctx, s.client, s.options.ClientID, s.options.Secret, s.options.Now())
	if err != nil {
		return "", err
	}
	s.held = credential.Login{
		Kind: credential.ClientCredentials, AccessToken: tokens.AccessToken, Expiry: tokens.Expiry,
		Scopes: tokens.Scopes, Hosts: s.options.API.Hosts, ClientID: s.options.ClientID,
	}
	if s.options.Store != nil {
		// The cache only saves the next run a request, so a token that cannot be kept is still used.
		_ = s.options.Store.Save(context.WithoutCancel(ctx), s.id(), s.held)
	}
	return tokens.AccessToken.Reveal(), nil
}

// Current returns the login of the token last given, without the secret.
func (s *MachineSource) Current() (credential.Login, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.held, s.held.AccessToken != ""
}
