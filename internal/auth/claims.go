package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Identity is who an access token says it is for.
type Identity struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

// IdentityOf reads the claims of an access token without checking its signature, for display only:
// the platform is what decides what a token may do. An unreadable token gives nothing.
func IdentityOf(accessToken string) Identity {
	parts := strings.Split(accessToken, ".")
	if len(parts) != 3 {
		return Identity{}
	}
	claims, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Identity{}
	}
	var identity Identity
	if json.Unmarshal(claims, &identity) != nil {
		return Identity{}
	}
	return identity
}
