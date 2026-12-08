package auth

import (
	"context"
	"errors"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	// refreshEarly is how long before its expiry an access token is replaced.
	refreshEarly = 60 * time.Second
	// refreshLimit is the time an exchange has of its own.
	refreshLimit = 30 * time.Second
)

// Why there is no token, for a caller that words its own advice.
var (
	ErrEnded   = errors.New("the login has ended")
	ErrExpired = errors.New("the login has expired")
)

// SourceOptions configure a Source.
type SourceOptions struct {
	Store     *credential.Store
	ProfileID string
	// API is how to reach the sign-in server. Its Hosts are those the login must have been made
	// against.
	API api.Options
	// Now defaults to time.Now.
	Now func() time.Time
	// Warn, when set, is told of a failed refresh that did not stop the command.
	Warn func(string)
}

// Source gives the access token of a stored login and refreshes it when needed, one wink process at
// a time. It implements api.TokenSource.
type Source struct {
	options SourceOptions
	client  *api.Client
}

// NewSource returns a Source.
func NewSource(options SourceOptions) *Source {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Warn == nil {
		options.Warn = func(string) {}
	}
	signIn := options.API
	// A refresh token works once, so the caller's shorter timeout must not abandon its exchange.
	signIn.Tokens, signIn.Timeout = api.NoToken{}, refreshLimit
	return &Source{options: options, client: api.New(signIn)}
}

func (s *Source) load(ctx context.Context) (credential.Login, error) {
	return s.options.Store.Load(ctx, s.options.ProfileID, s.options.API.Hosts)
}

// Token returns the access token, refreshed first when it is about to expire.
func (s *Source) Token(ctx context.Context) (string, error) {
	login, err := s.load(ctx)
	if err != nil {
		return "", err
	}
	return s.tokenOf(ctx, login)
}

// Unexpired is Token, but fails rather than give an expired one: a login with nothing to refresh it
// with is otherwise given as it is.
func (s *Source) Unexpired(ctx context.Context) (string, error) {
	login, err := s.load(ctx)
	if err != nil {
		return "", err
	}
	if !renewable(login) && !login.Expiry.After(s.options.Now()) {
		return "", &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in",
			Detail: `the login has expired: run "wink auth login"`, Cause: ErrExpired}
	}
	return s.tokenOf(ctx, login)
}

func (s *Source) tokenOf(ctx context.Context, login credential.Login) (string, error) {
	if s.settled(login, "") {
		return login.AccessToken.Reveal(), nil
	}
	return s.renew(ctx, login, "")
}

// Refresh replaces a token the platform rejected. It returns "" when it cannot be replaced.
func (s *Source) Refresh(ctx context.Context, rejected string) (string, error) {
	login, err := s.load(ctx)
	if err != nil || !renewable(login) {
		return "", err
	}
	return s.renew(ctx, login, rejected)
}

// settled reports a login that needs no exchange: nothing to refresh with, a token that has long
// enough left, or, after a rejection, a token other than the rejected one.
func (s *Source) settled(login credential.Login, rejected string) bool {
	switch {
	case !renewable(login):
		return true
	case rejected != "":
		return login.AccessToken.Reveal() != rejected
	}
	return login.Expiry.Sub(s.options.Now()) >= refreshEarly
}

// attempt is one try at renewing a login.
type attempt struct {
	// held is the login as last seen.
	held credential.Login
	// locked says that the lock was had and the login read, obtained that new tokens arrived, and
	// ended that the server no longer takes the refresh token. unsent says that the command was
	// stopped before anything was sent.
	locked, obtained, ended, unsent bool
}

// renew reads the login again under its lock, since another process may have refreshed it, and
// otherwise exchanges the refresh token and saves the answer before it is used.
func (s *Source) renew(ctx context.Context, before credential.Login, rejected string) (string, error) {
	try := attempt{held: before}
	login, err := s.options.Store.Update(ctx, s.options.ProfileID, s.options.API.Hosts,
		func(current credential.Login) (credential.Login, error) {
			try.held, try.locked = current, true
			if s.settled(current, rejected) {
				return current, credential.ErrUnchanged
			}
			// Nothing is sent when the answer could not be kept.
			if err := s.options.Store.CanSave(s.options.ProfileID); err != nil {
				return current, err
			}
			// The last moment at which an interrupt or the time limit can still stop the exchange.
			if err := ctx.Err(); err != nil {
				try.unsent = true
				return current, err
			}
			next, err := s.exchanged(ctx, current)
			if errors.Is(err, errSpent) {
				try.ended = true
				return current, credential.Discard(&clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in",
					Detail: `the login has ended: run "wink auth login"`, Cause: ErrEnded})
			}
			try.obtained = err == nil
			return next, err
		})
	return s.outcome(ctx, try, rejected, login, err)
}

// exchanged returns current with new tokens. An interrupt does not stop it: the server may already
// have replaced the refresh token.
func (s *Source) exchanged(ctx context.Context, current credential.Login) (credential.Login, error) {
	limited, cancel := context.WithTimeout(context.WithoutCancel(ctx), refreshLimit)
	defer cancel()
	tokens, err := s.newTokens(limited, current)
	if err != nil {
		return current, err
	}
	next := current
	next.AccessToken, next.Expiry = tokens.AccessToken, tokens.Expiry
	// What the answer leaves out stays as it was.
	if tokens.RefreshToken != "" {
		next.RefreshToken = tokens.RefreshToken
	}
	if len(tokens.Scopes) > 0 {
		next.Scopes = tokens.Scopes
	}
	return next, nil
}

// newTokens gets new tokens for the login: by its refresh token, or, for a machine client, by signing the
// client in again.
func (s *Source) newTokens(ctx context.Context, current credential.Login) (Tokens, error) {
	if current.RefreshToken == "" {
		return Mint(ctx, s.client, current.ClientID, current.ClientSecret, s.options.Now())
	}
	return exchange(ctx, s.client, current.RefreshToken, s.options.Now())
}

// renewable reports a login that can get new tokens: it holds a refresh token, or the secret of a
// machine client.
func renewable(login credential.Login) bool {
	return login.RefreshToken != "" || login.Kind == credential.ClientCredentials && login.ClientSecret != ""
}

// outcome turns the end of an attempt into what the caller gets.
func (s *Source) outcome(ctx context.Context, try attempt, rejected string, login credential.Login, err error) (string, error) {
	switch {
	// There is no login any more: it just ended, or it was gone when it was read again.
	case try.ended, !try.locked && clierr.CodeOf(err) == clierr.AuthRequired:
		return "", err
	case err != nil && try.obtained:
		return "", &clierr.Error{Code: clierr.General, Title: refreshFailed, Detail: err.Error() +
			`. The new login was not saved, so you may have to run "wink auth login" again`}
	case errors.Is(ctx.Err(), context.Canceled):
		return "", ctx.Err()
	case ctx.Err() != nil:
		return "", timedOut(try, err)
	case err == nil:
		return login.AccessToken.Reveal(), nil
	case rejected == "" && s.options.Now().Before(try.held.Expiry):
		s.options.Warn("The login could not be refreshed, so the current token is used: " + err.Error())
		return try.held.AccessToken.Reveal(), nil
	}
	return "", err
}

// timedOut explains a request whose time ran out while its login was being renewed. A failure of the
// renewal itself says more than the time does.
func timedOut(try attempt, err error) error {
	detail := "the login is up to date, but no time was left for the request: run the command again"
	switch {
	case err == nil:
	case try.unsent:
		detail = "the time ran out before the login could be refreshed: run the command again"
	case !try.locked && errors.Is(err, context.DeadlineExceeded):
		detail = "another wink process was still refreshing the login when the time ran out: run the command again"
	default:
		return err
	}
	return &clierr.Error{Code: clierr.General, Title: "Timed out", Detail: detail, Cause: context.DeadlineExceeded}
}
