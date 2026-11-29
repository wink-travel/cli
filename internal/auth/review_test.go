package auth

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

func TestTokensThatArrivedAreKeptThroughAnInterrupt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	clock, _ := testClock()
	got, err := Poll(ctx, doerFunc(func(context.Context, api.Request) (*api.Response, error) {
		cancel()
		return &api.Response{Status: 200, Body: []byte(goodTokens)}, nil
	}), testCode, clock)
	if err != nil || got.AccessToken.Reveal() != "fake-access" {
		t.Errorf("%v", err)
	}
}

func lost(cause error) error {
	return &clierr.Error{Code: clierr.General, Title: "Network error", Detail: "POST https://iam.test/oauth2/token: " + cause.Error(), Cause: cause}
}

func TestExpiryNamesTheTroubleThatWasInTheWay(t *testing.T) {
	trouble := lost(&net.OpError{Op: "dial", Err: errors.New("no such host")})
	clock, _ := testClock()
	code := testCode
	code.ExpiresIn = 20 * time.Second
	_, err := Poll(context.Background(), doerFunc(func(context.Context, api.Request) (*api.Response, error) {
		return nil, trouble
	}), code, clock)
	if clierr.CodeOf(err) != clierr.AuthRequired || !strings.Contains(err.Error(), "no such host") || !strings.Contains(err.Error(), "expired") {
		t.Errorf("%v", err)
	}
	// Trouble that passed is not the reason.
	_, client := fake(t, oauth("authorization_pending"))
	clock, _ = testClock()
	_, err = Poll(context.Background(), &failing{then: client, failures: []error{trouble}}, code, clock)
	if err == nil || strings.Contains(err.Error(), "no such host") {
		t.Errorf("%v", err)
	}
}

// A request that never left cannot have used up the code.
func TestARefusalAfterAConnectionThatNeverOpenedIsARefusal(t *testing.T) {
	for name, cause := range map[string]error{
		"dial":        &net.OpError{Op: "dial", Err: errors.New("refused")},
		"certificate": &tls.CertificateVerificationError{Err: errors.New("unknown authority")},
	} {
		_, client := fake(t, oauth("access_denied"))
		clock, _ := testClock()
		_, err := Poll(context.Background(), &failing{then: client, failures: []error{lost(cause)}}, testCode, clock)
		if err == nil || !strings.Contains(err.Error(), "denied") || strings.Contains(err.Error(), "may have") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
