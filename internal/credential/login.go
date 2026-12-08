// Package credential keeps the logins of wink profiles. Nothing it prints or reports holds a token.
package credential

import (
	"fmt"
	"io"
	"time"

	"github.com/wink-travel/cli/internal/config"
)

const redacted = "[redacted]"

// Secret is a token. However it is printed or encoded it shows as [redacted]; only Reveal gives the
// value.
type Secret string

// Reveal returns the value, for the one place that sends or stores it.
func (s Secret) Reveal() string { return string(s) }

// String blanks the value.
func (s Secret) String() string {
	if s == "" {
		return ""
	}
	return redacted
}

// GoString blanks the value.
func (s Secret) GoString() string { return s.String() }

// Format blanks the value under every verb, %x included. A write that fails has nowhere to be
// reported.
func (s Secret) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, s.String()) }

// MarshalText blanks the value in JSON, YAML and other encodings.
func (s Secret) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

// Kind says how a login was made.
type Kind string

// The kinds of login.
const (
	Device            Kind = "device"
	ClientCredentials Kind = "client_credentials"
)

// Login is what is stored for one profile.
type Login struct {
	Kind         Kind
	AccessToken  Secret
	RefreshToken Secret
	Expiry       time.Time
	Scopes       []string
	// Hosts are the servers the login was made against, and the only ones it may be used with.
	Hosts config.Hosts
	// ClientID and ClientSecret are those of a machine client. A login of that kind has no refresh token,
	// so they are what mints its next access token. A cached token holds the id only.
	ClientID     string
	ClientSecret Secret
}
