package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	tokenPath   = "/oauth2/token" //nolint:gosec // a path, not a credential
	deviceGrant = "urn:ietf:params:oauth:grant-type:device_code"
	slowDownBy  = 5 * time.Second
	// defaultLife is assumed of an access token whose answer names none.
	defaultLife = time.Hour
	again       = "run \"wink auth login\" again"
)

// Tokens are what an approved device is given.
type Tokens struct {
	AccessToken, RefreshToken credential.Secret
	Expiry                    time.Time
	Scopes                    []string
}

// Clock is the time of polling, so that tests need not wait.
type Clock struct {
	Now   func() time.Time
	Sleep func(context.Context, time.Duration) error
}

// SystemClock is the real time.
func SystemClock() Clock {
	return Clock{Now: time.Now, Sleep: func(ctx context.Context, d time.Duration) error {
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return nil
		}
	}}
}

func denied(detail string) error {
	return &clierr.Error{Code: clierr.AuthRequired, Title: "Login failed", Detail: detail}
}

// polling is one wait for approval.
type polling struct {
	code     Code
	clock    Clock
	interval time.Duration
	// uncertain is set when an answer was lost: the server may have given out the tokens in it.
	uncertain bool
	// trouble is why the latest poll got no answer, or nil when it got one.
	trouble error
}

// Poll asks for the tokens until the person has approved or refused, or the code runs out.
func Poll(ctx context.Context, c Doer, code Code, clock Clock) (Tokens, error) {
	p := &polling{code: code, clock: clock, interval: code.Interval}
	deadline := clock.Now().Add(code.ExpiresIn)
	form := url.Values{"grant_type": {deviceGrant}, "device_code": {code.DeviceCode.Reveal()}, "client_id": {clientID}}
	for clock.Now().Add(p.interval).Before(deadline) {
		if err := clock.Sleep(ctx, p.interval); err != nil {
			return Tokens{}, err
		}
		response, err := post(ctx, c, tokenPath, form, code.DeviceCode.Reveal())
		// Tokens that arrived are kept, whatever happened meanwhile: the code cannot be used again.
		if err != nil && ctx.Err() != nil {
			return Tokens{}, ctx.Err()
		}
		tokens, done, err := p.answer(response, err)
		if done {
			return tokens, err
		}
	}
	return Tokens{}, p.expired()
}

// expired explains a code that ran out. When wink could not ask, that is the reason to give.
func (p *polling) expired() error {
	if p.trouble == nil {
		return denied("the code expired before it was approved: " + again)
	}
	return denied("the code expired while wink could not get an answer (" + p.withoutCode(p.trouble).Error() + "): " + again)
}

// answer decides what one poll means. done is false when polling goes on.
func (p *polling) answer(response *api.Response, err error) (tokens Tokens, done bool, failure error) {
	p.trouble = nil
	switch {
	case err == nil:
		tokens, failure = parseTokens(response, p.clock.Now())
		return tokens, true, failure
	case response == nil || response.Status < http.StatusMultipleChoices || response.Status >= http.StatusInternalServerError:
		// No answer, one cut off, or a fault of the server. A request that never left cannot have
		// used up the code.
		p.uncertain = p.uncertain || !api.NeverSent(err)
		p.trouble = err
		return Tokens{}, false, nil
	case response.Status == http.StatusTooManyRequests:
		return Tokens{}, false, nil
	}
	refused, ok := oauthErrorOf(response)
	if !ok {
		return Tokens{}, true, p.withoutCode(err)
	}
	switch refused.Name {
	case "authorization_pending":
		return Tokens{}, false, nil
	case "slow_down":
		p.interval += slowDownBy
		return Tokens{}, false, nil
	case "access_denied":
		return Tokens{}, true, p.spent("the request was denied in the browser")
	case "invalid_grant":
		return Tokens{}, true, p.spent("the code is no longer valid: " + again)
	case "expired_token":
		return Tokens{}, true, denied("the code expired before it was approved: " + again)
	default:
		return Tokens{}, true, p.withoutCode(refused.failure(clierr.General))
	}
}

// spent explains a refused code. After a lost answer a used code looks like a refused one.
func (p *polling) spent(why string) error {
	if p.uncertain {
		return denied("an answer from the sign-in server was lost, and the approval may have gone through: " + again)
	}
	return denied(why)
}

// withoutCode blanks the device code in an error, should the server have repeated it.
func (p *polling) withoutCode(err error) error { return without(err, p.code.DeviceCode) }

// without blanks a secret in an error.
func without(err error, secret credential.Secret) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) {
		return err
	}
	blank := func(s string) string {
		return strings.ReplaceAll(s, secret.Reveal(), "[redacted]")
	}
	clean := *typed
	clean.Title, clean.Detail, clean.Reason, clean.RequestID = blank(typed.Title), blank(typed.Detail), blank(typed.Reason), blank(typed.RequestID)
	clean.Fields = nil
	return &clean
}

// parseTokens reads a successful answer of the token endpoint. now is the time its expiry counts
// from.
func parseTokens(response *api.Response, now time.Time) (Tokens, error) {
	var answer struct {
		AccessToken  string  `json:"access_token"`
		RefreshToken string  `json:"refresh_token"`
		ExpiresIn    float64 `json:"expires_in"`
		Scope        string  `json:"scope"`
	}
	if json.Unmarshal(response.Body, &answer) != nil || answer.AccessToken == "" {
		return Tokens{}, badAnswer("it holds no access token")
	}
	life := seconds(answer.ExpiresIn, 24*time.Hour)
	if life <= 0 {
		life = defaultLife
	}
	return Tokens{
		AccessToken: credential.Secret(answer.AccessToken), RefreshToken: credential.Secret(answer.RefreshToken),
		Expiry: now.Add(life), Scopes: strings.Fields(answer.Scope),
	}, nil
}
