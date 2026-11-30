package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/wink-travel/cli/internal/credential"
	"github.com/wink-travel/cli/internal/output"
)

const revokePath = "/oauth2/revoke"

// Revoke asks the sign-in server to end a refresh token (RFC 7009). It returns nil only when the
// server answered 200. The error says why not, and never holds the token.
func Revoke(ctx context.Context, c Doer, refreshToken credential.Secret) error {
	form := url.Values{"token": {refreshToken.Reveal()}, "token_type_hint": {refreshGrant}, "client_id": {clientID}}
	response, err := post(ctx, c, revokePath, form, refreshToken.Reveal())
	if refused, ok := oauthErrorOf(response); ok {
		// The name alone: the description may quote the request.
		err = errors.New(output.Sanitize("the sign-in server refused: " + refused.Name))
	} else if err == nil && response.Status != http.StatusOK {
		err = fmt.Errorf("the sign-in server answered %d", response.Status)
	}
	if err == nil || refreshToken == "" {
		return err
	}
	// Only the words are passed on, so that nothing behind them can still hold the token.
	return errors.New(strings.ReplaceAll(err.Error(), refreshToken.Reveal(), "[redacted]"))
}
