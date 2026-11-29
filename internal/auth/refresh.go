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
	if refused, ok := oauthErrorOf(response); ok && response.Status < http.StatusInternalServerError {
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
		return Tokens{}, titled(refreshFailed, without(err, refreshToken))
	}
	return tokens, nil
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
