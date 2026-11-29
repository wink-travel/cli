package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

var start = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// testClock passes time only when told to sleep.
func testClock() (Clock, *[]time.Duration) {
	now := start
	var slept []time.Duration
	return Clock{
		Now: func() time.Time { return now },
		Sleep: func(ctx context.Context, d time.Duration) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			slept = append(slept, d)
			now = now.Add(d)
			return nil
		},
	}, &slept
}

var testCode = Code{DeviceCode: "fake-device-code-123", Interval: 5 * time.Second, ExpiresIn: 300 * time.Second}

const goodTokens = `{"access_token":"fake-access","refresh_token":"fake-refresh","token_type":"Bearer","expires_in":3600,"scope":"a.read b.write"}`

func oauth(name string) reply { return reply{400, `{"error":"` + name + `"}`} }

func TestPollSucceedsAfterWaiting(t *testing.T) {
	s, client := fake(t, oauth("authorization_pending"), oauth("slow_down"), oauth("authorization_pending"), reply{200, goodTokens})
	clock, slept := testClock()
	got, err := Poll(context.Background(), client, testCode, clock)
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{5 * time.Second, 5 * time.Second, 10 * time.Second, 10 * time.Second}
	if !slices.Equal(*slept, want) {
		t.Errorf("slept %v", *slept)
	}
	if got.AccessToken.Reveal() != "fake-access" || got.RefreshToken.Reveal() != "fake-refresh" ||
		!got.Expiry.Equal(start.Add(30*time.Second+time.Hour)) || !slices.Equal(got.Scopes, []string{"a.read", "b.write"}) {
		t.Errorf("%+v %v", got, got.Expiry)
	}
	form := s.forms[0]
	if s.paths[0] != "POST /oauth2/token" || form["grant_type"] != "urn:ietf:params:oauth:grant-type:device_code" ||
		form["device_code"] != "fake-device-code-123" || form["client_id"] != "wink-cli" || len(form) != 3 || s.headers[0].Get("Authorization") != "" {
		t.Errorf("%v %v", s.paths, form)
	}
}

func TestPollEndings(t *testing.T) {
	tests := []struct {
		name    string
		replies []reply
		code    int
		parts   []string
	}{
		{"denied", []reply{oauth("access_denied")}, clierr.AuthRequired, []string{"denied"}},
		{"spent", []reply{oauth("invalid_grant")}, clierr.AuthRequired, []string{"no longer"}},
		{"expired", []reply{oauth("expired_token")}, clierr.AuthRequired, []string{"expired", "wink auth login"}},
		{"another oauth error", []reply{{400, `{"error":"invalid_client","error_description":"unknown client"}`}}, clierr.General, []string{"invalid_client", "unknown client"}},
		{"another status", []reply{{404, ""}}, clierr.NotFound, nil},
		{"no access token", []reply{{200, `{"token_type":"Bearer"}`}}, clierr.General, []string{"cannot use"}},
		{"not json", []reply{{200, "<html>"}}, clierr.General, []string{"cannot use"}},
		{"lost then denied", []reply{{503, ""}, oauth("access_denied")}, clierr.AuthRequired, []string{"may have gone through"}},
		{"lost then spent", []reply{{502, ""}, oauth("invalid_grant")}, clierr.AuthRequired, []string{"may have gone through"}},
		{"throttled then denied", []reply{{429, ""}, oauth("access_denied")}, clierr.AuthRequired, []string{"denied"}},
	}
	for _, tt := range tests {
		_, client := fake(t, tt.replies...)
		clock, _ := testClock()
		got, err := Poll(context.Background(), client, testCode, clock)
		var typed *clierr.Error
		if !errors.As(err, &typed) || typed.Code != tt.code || got.AccessToken != "" {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		for _, part := range tt.parts {
			if !strings.Contains(typed.Detail, part) {
				t.Errorf("%s: %q lacks %q", tt.name, typed.Detail, part)
			}
		}
		if tt.name == "throttled then denied" && strings.Contains(typed.Detail, "may have") {
			t.Errorf("%q", typed.Detail)
		}
	}
}

func TestPollGivesUpWhenTheCodeRunsOut(t *testing.T) {
	for _, answer := range []reply{oauth("authorization_pending"), {503, ""}, {429, ""}} {
		s, client := fake(t, answer)
		clock, _ := testClock()
		code := testCode
		code.ExpiresIn = 20 * time.Second
		_, err := Poll(context.Background(), client, code, clock)
		if clierr.CodeOf(err) != clierr.AuthRequired || !strings.Contains(err.Error(), "wink auth login") || len(s.forms) != 3 {
			t.Errorf("%d: %d polls, %v", answer.status, len(s.forms), err)
		}
	}
}

// failing stands for a server that cannot be reached, or whose answer is cut off.
type failing struct {
	then     Doer
	failures []error
	status   int
}

func (f *failing) Do(ctx context.Context, r api.Request) (*api.Response, error) {
	if len(f.failures) == 0 {
		return f.then.Do(ctx, r)
	}
	err := f.failures[0]
	f.failures = f.failures[1:]
	if f.status != 0 {
		return &api.Response{Status: f.status}, err
	}
	return nil, err
}

func TestPollPassesOverAnswersThatDoNotArrive(t *testing.T) {
	lost := &clierr.Error{Code: clierr.General, Title: "Network error", Detail: "no answer"}
	for _, status := range []int{0, 200} {
		_, client := fake(t, reply{200, goodTokens})
		clock, _ := testClock()
		got, err := Poll(context.Background(), &failing{then: client, failures: []error{lost, lost}, status: status}, testCode, clock)
		if err != nil || got.AccessToken.Reveal() != "fake-access" {
			t.Errorf("status %d: %v", status, err)
		}
	}
	_, client := fake(t, oauth("invalid_grant"))
	clock, _ := testClock()
	_, err := Poll(context.Background(), &failing{then: client, failures: []error{lost}, status: 200}, testCode, clock)
	if err == nil || !strings.Contains(err.Error(), "may have gone through") {
		t.Errorf("%v", err)
	}
}

func TestPollNeverRepeatsTheDeviceCode(t *testing.T) {
	for _, answer := range []reply{
		{400, `{"error":"fake-device-code-123","error_description":"bad fake-device-code-123"}`},
		{404, `{"title":"fake-device-code-123","detail":"fake-device-code-123"}`},
		{401, `{"error":"invalid_client","error_description":"fake-device-code-123"}`},
	} {
		_, client := fake(t, answer)
		clock, _ := testClock()
		_, err := Poll(context.Background(), client, testCode, clock)
		var typed *clierr.Error
		if !errors.As(err, &typed) || strings.Contains(typed.Detail+typed.Title+typed.Reason, "fake-device-code") {
			t.Errorf("%d: %+v", answer.status, typed)
		}
	}
}

func TestPollStopsWhenCancelled(t *testing.T) {
	_, client := fake(t, oauth("authorization_pending"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	clock, _ := testClock()
	if _, err := Poll(ctx, client, testCode, clock); !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
	// Cancelled while a poll is on its way.
	ctx, cancel = context.WithCancel(context.Background())
	_, err := Poll(ctx, doerFunc(func(context.Context, api.Request) (*api.Response, error) {
		cancel()
		return nil, &clierr.Error{Code: clierr.General, Detail: "cancelled"}
	}), testCode, clock)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
}

type doerFunc func(context.Context, api.Request) (*api.Response, error)

func (f doerFunc) Do(ctx context.Context, r api.Request) (*api.Response, error) { return f(ctx, r) }

func TestSystemClock(t *testing.T) {
	clock := SystemClock()
	if clock.Now().IsZero() {
		t.Error("no time")
	}
	if err := clock.Sleep(context.Background(), time.Millisecond); err != nil {
		t.Error(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := clock.Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("%v", err)
	}
}
