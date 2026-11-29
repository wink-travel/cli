package api

import "context"

// TokenSource supplies the bearer token of the api and integrations hosts. "" means there is none.
//
// A source must give a token only while the hosts of the client are those its login was made
// against.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
	// Refresh replaces a token the platform rejected.
	Refresh(ctx context.Context, rejected string) (string, error)
}

// NoToken is the source of someone who is not logged in.
type NoToken struct{}

// Token returns no token.
func (NoToken) Token(context.Context) (string, error) { return "", nil }

// Refresh returns no token.
func (NoToken) Refresh(context.Context, string) (string, error) { return "", nil }
