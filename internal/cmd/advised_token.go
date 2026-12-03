package cmd

import (
	"context"

	"github.com/wink-travel/cli/internal/api"
)

// advisedSource is a token source whose failures about the login say what to do about the login of the
// profile of this run, naming the profile when the command line did. Nothing else about the source
// changes: a token passes through, and a failure that is not about a missing login is returned as it is.
type advisedSource struct {
	api.TokenSource
	advice profileAdvice
	// unexpired is the source's way of giving a token that has not ended.
	unexpired func(context.Context) (string, error)
}

// Token returns the token of the wrapped source.
func (s advisedSource) Token(ctx context.Context) (string, error) {
	token, err := s.TokenSource.Token(ctx)
	return token, s.explained(ctx, err)
}

// Unexpired returns the token of the wrapped source, never one that has ended.
func (s advisedSource) Unexpired(ctx context.Context) (string, error) {
	token, err := s.unexpired(ctx)
	return token, s.explained(ctx, err)
}

// Refresh returns the new token of the wrapped source.
func (s advisedSource) Refresh(ctx context.Context, rejected string) (string, error) {
	token, err := s.TokenSource.Refresh(ctx, rejected)
	return token, s.explained(ctx, err)
}

func (s advisedSource) explained(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	return s.advice.explained(ctx, err)
}
