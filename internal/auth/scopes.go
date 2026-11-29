// Package auth signs in with the OAuth 2.0 device authorization grant (RFC 8628).
package auth

import (
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// The server does not publish what a client may ask for, so the list is carried here. It is the
// platform's consentable catalogue without the MCP transport scopes.
var sections = []string{
	"account", "inventory", "booking", "marketing", "content", "analytics", "integrations", "payment", "accounting",
}

var actions = []string{"read", "write", "remove"}

// openID is refused by the device grant, which issues no id_token.
const openID = "openid"

// DefaultScopes is everything a login may ask for.
func DefaultScopes() []string {
	scopes := make([]string, 0, len(sections)*len(actions))
	for _, section := range sections {
		for _, action := range actions {
			scopes = append(scopes, section+"."+action)
		}
	}
	return scopes
}

// CleanScopes tidies the scopes a person asked for and leaves out openid, saying whether it did.
func CleanScopes(requested []string) (scopes []string, droppedOpenID bool, err error) {
	for _, entry := range requested {
		for _, scope := range strings.Fields(entry) {
			switch {
			case strings.EqualFold(scope, openID):
				droppedOpenID = true
			case !slices.Contains(scopes, scope):
				scopes = append(scopes, scope)
			}
		}
	}
	if len(scopes) == 0 {
		return nil, droppedOpenID, clierr.Usagef("--scopes names no scope that can be asked for")
	}
	return scopes, droppedOpenID, nil
}
