package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

const (
	refreshGrant  = "refresh_token"
	refreshFailed = "Refresh failed"
)

// errSpent is a refresh token the sign-in server no longer takes: expired, revoked or already used,
// or its user is gone.
var errSpent = errors.New("the refresh token is no longer valid")

// exchange trades a refresh token for new tokens. now is when it was asked for.
func exchange(ctx context.Context, c Doer, refreshToken credential.Secret, now time.Time) (Tokens, error) {
	form := url.Values{"grant_type": {refreshGrant}, "refresh_token": {refreshToken.Reveal()}, "client_id": {clientID}}
	response, err := post(ctx, c, tokenPath, form, refreshToken.Reveal())
	if refused, ok := oauthErrorOf(response); ok && response.Status < http.StatusInternalServerError &&
		response.Status != http.StatusTooManyRequests {
		if refused.Name == "invalid_grant" {
			return Tokens{}, errSpent
		}
		err = refused.failure(clierr.General)
	}
	var tokens Tokens
	if err == nil {
		tokens, err = parseTokens(response, now)
	}
	if err != nil {
		return Tokens{}, titled(refreshFailed, without(unexplained(err), refreshToken))
	}
	return tokens, nil
}

// unexplained keeps a refusal that gives no OAuth reason, as of a gateway, from reading as the end
// of the login, a lack of permission or a mistake in the command.
func unexplained(err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) || !misleading(typed) {
		return err
	}
	general := *typed
	general.Code, general.Title = clierr.General, refreshFailed
	general.Detail = "the sign-in server refused the refresh: " + typed.Error()
	return &general
}

// misleading reports a code that says something about the command or its caller.
func misleading(failed *clierr.Error) bool {
	switch failed.Code {
	case clierr.AuthRequired, clierr.Forbidden, clierr.NotFound:
		return true
	}
	// A usage error without a status is about this computer's settings, and stays one.
	return failed.Code == clierr.Usage && failed.Status != 0
}

// titled renames a failure that is worded for a login.
func titled(title string, err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Title != "Login failed" {
		return err
	}
	renamed := *typed
	renamed.Title = title
	return &renamed
}
