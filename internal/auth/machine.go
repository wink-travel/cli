package auth

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/url"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

const clientGrant = "client_credentials"

// basicHeader is the Authorization header of a client that signs in with its secret
// (client_secret_basic): its id and secret are form-encoded first (RFC 6749, section 2.3.1).
func basicHeader(clientID string, secret credential.Secret) string {
	pair := url.QueryEscape(clientID) + ":" + url.QueryEscape(secret.Reveal())
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(pair))
}

// Mint signs a machine client in. The tokens it gets act as the user who made the client, and there is
// no refresh token with them: a new access token is minted the same way. now is when it was asked for.
func Mint(ctx context.Context, c Doer, clientID string, secret credential.Secret, now time.Time) (Tokens, error) {
	header := basicHeader(clientID, secret)
	response, err := c.Do(ctx, api.Request{
		// What the debug output must never show: the secret, and the header that holds it.
		Secrets:        []string{secret.Reveal(), header},
		SecretResponse: true,
		Method:         http.MethodPost,
		Path:           tokenPath,
		Host:           api.IAMHost,
		Header:         http.Header{"Content-Type": {formType}, "Authorization": {header}},
		Body:           []byte(url.Values{"grant_type": {clientGrant}}.Encode()),
	})
	// A refusal that says why is worded here; one that does not, as of a gateway, is not taken for the end of
	// the login.
	if refused, ok := oauthErrorOf(response); ok && !failedByServer(response.Status) {
		return Tokens{}, without(clientRefusal(refused), secret)
	}
	var tokens Tokens
	if err == nil {
		tokens, err = parseTokens(response, now)
	}
	if err != nil {
		return Tokens{}, without(unexplained(err, "Login failed", "the sign-in server refused the client: "), secret)
	}
	return tokens, nil
}

// clientRefusal words the refusal of a machine client, which says what to check.
func clientRefusal(refused oauthError) error {
	switch refused.Name {
	case "invalid_client":
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Login failed", Detail: "the sign-in server did not accept the client id " +
			"and secret: check them, and that the application still exists under My Account → Applications"}
	case "unauthorized_client":
		return &clierr.Error{Code: clierr.AuthRequired, Title: "Login failed", Detail: "this application is not a machine client: " +
			"create one of that type under My Account → Applications"}
	}
	return refused.failure(clierr.General)
}
