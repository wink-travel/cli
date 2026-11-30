package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

func TestUnexpired(t *testing.T) {
	without := func(left time.Duration) func(*rotating) credential.Login {
		return func(p *rotating) credential.Login {
			login := p.login(left)
			login.RefreshToken = ""
			return login
		}
	}
	for left, expired := range map[time.Duration]bool{time.Hour: false, time.Second: false, 0: true, -time.Second: true} {
		s := newSession(t, without(left))
		got, err := s.source.Unexpired(context.Background())
		if errors.Is(err, ErrExpired) != expired || (got == "") != expired || expired && clierr.CodeOf(err) != clierr.AuthRequired {
			t.Errorf("%s: %q, %v", left, got, err)
		}
		// Token gives it as it is, for the platform to refuse.
		if got, err := s.source.Token(context.Background()); got == "" || err != nil {
			t.Errorf("%s: %q, %v", left, got, err)
		}
	}
}

func TestAnEndedLoginSaysSo(t *testing.T) {
	s := newSession(t, expiring(-time.Minute))
	s.platform.status, s.platform.refusal = 400, `{"error":"invalid_grant"}`
	if _, err := s.source.Token(context.Background()); !errors.Is(err, ErrEnded) || clierr.CodeOf(err) != clierr.AuthRequired {
		t.Errorf("%v", err)
	}
}
