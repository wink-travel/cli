package auth

import (
	"context"
	"errors"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/credential"
)

var bg = context.Background()

func wantToken(t *testing.T, s *session, want string, exchanges int) {
	t.Helper()
	got, err := s.source.Token(bg)
	if err != nil || got != want || s.platform.exchanges != exchanges {
		t.Errorf("%q, %d exchanges, %v", got, s.platform.exchanges, err)
	}
}

func wantFailure(t *testing.T, err error, code int, part string) {
	t.Helper()
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Code != code || !strings.Contains(typed.Detail, part) {
		t.Fatalf("%v, want exit %d mentioning %q", err, code, part)
	}
	noTokens(t, err.Error())
}

func TestProactiveRefresh(t *testing.T) {
	s := newSession(t, expiring(60*time.Second))
	wantToken(t, s, access(1), 0)
	s = newSession(t, expiring(59*time.Second))
	wantToken(t, s, access(2), 1)
	got := s.stored(t)
	if got.AccessToken.Reveal() != access(2) || got.RefreshToken.Reveal() != refresh(2) || !got.Expiry.Equal(start.Add(time.Hour)) {
		t.Errorf("%+v %v", got, got.Expiry)
	}
}

func TestRefreshAfter401(t *testing.T) {
	s := newSession(t, expiring(time.Hour))
	// The platform has moved on, so the stored access token is refused.
	login := s.platform.login(time.Hour)
	login.AccessToken = "fake-access-revoked"
	if err := s.store.Save(bg, profile, login); err != nil {
		t.Fatal(err)
	}
	client := api.New(api.Options{Hosts: s.platform.hosts(), Tokens: s.source})
	if _, err := client.Do(bg, api.Request{Method: http.MethodPost, Path: "/api/thing"}); err != nil {
		t.Fatal(err)
	}
	if s.platform.apiRequests != 2 || s.platform.exchanges != 1 {
		t.Errorf("%d requests, %d exchanges", s.platform.apiRequests, s.platform.exchanges)
	}
}

func TestAnotherProcessRefreshedFirst(t *testing.T) {
	s := newSession(t, expiring(time.Hour))
	got, err := s.source.Refresh(bg, "fake-access-0")
	if err != nil || got != access(1) || s.platform.exchanges != 0 {
		t.Errorf("after a 401: %q, %v", got, err)
	}

	// Proactively: the other process holds the lock while this one wants it.
	s = newSession(t, expiring(30*time.Second))
	held, release := make(chan struct{}), make(chan struct{})
	updated := make(chan error)
	go func() {
		_, err := s.store.Update(bg, profile, s.platform.hosts(), func(l credential.Login) (credential.Login, error) {
			close(held)
			<-release
			l.AccessToken, l.Expiry = "fake-access-other", start.Add(time.Hour)
			return l, nil
		})
		updated <- err
	}()
	<-held
	time.AfterFunc(200*time.Millisecond, func() { close(release) })
	wantToken(t, s, "fake-access-other", 0)
	if err := <-updated; err != nil {
		t.Fatal(err)
	}
}

func TestInvalidGrantLogsOut(t *testing.T) {
	for _, left := range []time.Duration{30 * time.Second, -time.Hour} {
		s := newSession(t, expiring(left))
		s.platform.generation = 7
		got, err := s.source.Token(bg)
		wantFailure(t, err, clierr.AuthRequired, `run "wink auth login"`)
		if got != "" || len(s.warnings) != 0 {
			t.Errorf("%q, %v", got, s.warnings)
		}
		if _, err := os.Stat(s.dir + "/" + profile); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the login is still there: %v", err)
		}
		_, err = s.source.Token(bg)
		wantFailure(t, err, clierr.AuthRequired, "wink auth login")
	}
}

func TestFailureKeepsTheLogin(t *testing.T) {
	s := newSession(t, expiring(30*time.Second))
	s.platform.status = http.StatusInternalServerError
	wantToken(t, s, access(1), 1)
	if len(s.warnings) != 1 || s.stored(t).RefreshToken.Reveal() != refresh(1) {
		t.Errorf("%v", s.warnings)
	}
	noTokens(t, strings.Join(s.warnings, " "))
	_, err := s.source.Refresh(bg, access(1))
	wantFailure(t, err, clierr.ServerError, "")

	s = newSession(t, expiring(-time.Second))
	s.platform.status = http.StatusInternalServerError
	_, err = s.source.Token(bg)
	wantFailure(t, err, clierr.ServerError, "")
	if s.stored(t).RefreshToken.Reveal() != refresh(1) {
		t.Error("the login changed")
	}
}

func TestARefusalWithoutAReasonKeepsTheLogin(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound} {
		s := newSession(t, expiring(30*time.Second))
		s.platform.status = status
		wantToken(t, s, access(1), 1)
		if len(s.warnings) != 1 {
			t.Errorf("%d: %v", status, s.warnings)
		}
		s = newSession(t, expiring(-time.Second))
		s.platform.status = status
		_, err := s.source.Token(bg)
		wantFailure(t, err, clierr.General, "")
		if s.stored(t).RefreshToken.Reveal() != refresh(1) {
			t.Errorf("%d: the login changed", status)
		}
	}
}

func TestATimeoutAfterAFailedExchangeSaysWhatFailed(t *testing.T) {
	s := newSession(t, expiring(30*time.Second))
	s.platform.status = http.StatusInternalServerError
	s.platform.during = func() { time.Sleep(800 * time.Millisecond) }
	limited, cancel := context.WithTimeout(bg, 500*time.Millisecond)
	defer cancel()
	got, err := s.source.Token(limited)
	wantFailure(t, err, clierr.ServerError, "")
	if got != "" || strings.Contains(err.Error(), "was refreshed") || len(s.warnings) != 0 {
		t.Errorf("%q, %v, %v", got, err, s.warnings)
	}
}

func TestNoRefreshToken(t *testing.T) {
	s := newSession(t, func(p *rotating) credential.Login {
		l := p.login(-time.Hour)
		l.Kind, l.RefreshToken = credential.ClientCredentials, ""
		return l
	})
	wantToken(t, s, access(1), 0)
	if got, err := s.source.Refresh(bg, access(1)); got != "" || err != nil || s.platform.exchanges != 0 {
		t.Errorf("%q, %v", got, err)
	}
}

func TestLeftOutFieldsAreKept(t *testing.T) {
	s := newSession(t, expiring(0))
	s.platform.answer = `{"access_token":"fake-access-2","expires_in":3600}`
	wantToken(t, s, access(2), 1)
	got := s.stored(t)
	if got.RefreshToken.Reveal() != refresh(1) || len(got.Scopes) != 1 || got.Scopes[0] != "booking.read" || got.Kind != credential.Device {
		t.Errorf("%+v", got)
	}
}

func TestOtherHostsGetNoToken(t *testing.T) {
	s := newSession(t, expiring(0))
	hosts := s.platform.hosts()
	hosts.API = "https://evil.test"
	source := s.newSource(api.Options{Hosts: hosts})
	got, err := source.Token(bg)
	wantFailure(t, err, clierr.AuthRequired, "other servers")
	again, err := source.Refresh(bg, access(1))
	wantFailure(t, err, clierr.AuthRequired, "other servers")
	if got != "" || again != "" || s.platform.exchanges != 0 {
		t.Errorf("%q %q, %d", got, again, s.platform.exchanges)
	}
}

func TestShortTimeoutStillSaves(t *testing.T) {
	s := newSession(t, expiring(0))
	s.platform.during = func() { time.Sleep(800 * time.Millisecond) }
	s.source = s.newSource(api.Options{Hosts: s.platform.hosts(), Timeout: 10 * time.Millisecond})
	limited, cancel := context.WithTimeout(bg, 500*time.Millisecond)
	defer cancel()
	_, err := s.source.Token(limited)
	wantFailure(t, err, clierr.General, "run the command again")
	if s.stored(t).RefreshToken.Reveal() != refresh(2) {
		t.Error("the new login was not saved")
	}
}

func TestCancelDuringExchangeStillSaves(t *testing.T) {
	s := newSession(t, expiring(0))
	cancelled, cancel := context.WithCancel(bg)
	defer cancel()
	s.platform.during = cancel
	if got, err := s.source.Token(cancelled); got != "" || !errors.Is(err, context.Canceled) {
		t.Errorf("%q, %v", got, err)
	}
	if s.stored(t).RefreshToken.Reveal() != refresh(2) {
		t.Error("the new login was not saved")
	}
}

func TestWaitingTooLongForAnotherProcess(t *testing.T) {
	s := newSession(t, expiring(0))
	held, release := make(chan struct{}), make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = s.store.Update(bg, profile, s.platform.hosts(), func(l credential.Login) (credential.Login, error) {
			close(held)
			<-release
			return l, credential.ErrUnchanged
		})
	}()
	<-held
	defer func() { close(release); <-done }()
	limited, cancel := context.WithTimeout(bg, 50*time.Millisecond)
	defer cancel()
	_, err := s.source.Token(limited)
	wantFailure(t, err, clierr.General, "another wink process")
}

func readOnly(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // read-only on purpose
		t.Error(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) //nolint:gosec // so that it can be removed
}

func skipWithoutReadOnlyDirectories(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a directory cannot be made read-only")
	}
}

func TestUnsavableSendsNothing(t *testing.T) {
	skipWithoutReadOnlyDirectories(t)
	s := newSession(t, expiring(30*time.Second))
	readOnly(t, s.dir)
	wantToken(t, s, access(1), 0)
	if len(s.warnings) != 1 {
		t.Errorf("%v", s.warnings)
	}
	_, err := s.source.Refresh(bg, access(1))
	wantFailure(t, err, clierr.General, "cannot be saved")
}

func TestAnUnsavedTokenIsNotUsed(t *testing.T) {
	skipWithoutReadOnlyDirectories(t)
	s := newSession(t, expiring(30*time.Second))
	s.platform.during = func() { readOnly(t, s.dir) }
	got, err := s.source.Token(bg)
	wantFailure(t, err, clierr.General, `"wink auth login" again`)
	if got != "" || len(s.warnings) != 0 {
		t.Errorf("%q, %v", got, s.warnings)
	}
}

func TestShortLivedTokensDoNotLoop(t *testing.T) {
	s := newSession(t, expiring(0))
	s.platform.expiresIn = 30
	wantToken(t, s, access(2), 1)
	wantToken(t, s, access(3), 2)
}

func TestAStoppedCommandSendsNothing(t *testing.T) {
	cancelled, cancel := context.WithCancel(bg)
	cancel()
	expired, done := context.WithDeadline(bg, time.Unix(0, 0))
	defer done()
	s := newSession(t, expiring(30*time.Second))
	for _, rejected := range []string{"", access(1)} {
		renew := func(ctx context.Context) (string, error) {
			if rejected == "" {
				return s.source.Token(ctx)
			}
			return s.source.Refresh(ctx, rejected)
		}
		if got, err := renew(cancelled); got != "" || !errors.Is(err, context.Canceled) {
			t.Errorf("cancelled: %q, %v", got, err)
		}
		got, err := renew(expired)
		wantFailure(t, err, clierr.General, "before the login could be refreshed")
		if got != "" || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("expired: %q, %v", got, err)
		}
	}
	if s.platform.exchanges != 0 || len(s.warnings) != 0 {
		t.Errorf("%d exchanges, %v", s.platform.exchanges, s.warnings)
	}
}

func TestARateLimitedRefreshSaysSo(t *testing.T) {
	s := newSession(t, expiring(-time.Second))
	s.platform.status = http.StatusTooManyRequests
	s.platform.refusal = `{"error":"Too Many Requests"}`
	_, err := s.source.Token(bg)
	wantFailure(t, err, clierr.RateLimited, "")
}
