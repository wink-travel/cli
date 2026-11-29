package auth

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

const oldRefresh = "fake-refresh-old-777"

func TestExchange(t *testing.T) {
	s, client := fake(t, reply{200, goodTokens})
	got, err := exchange(context.Background(), client, oldRefresh, start)
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken.Reveal() != "fake-access" || got.RefreshToken.Reveal() != "fake-refresh" || !got.Expiry.Equal(start.Add(time.Hour)) {
		t.Errorf("%+v %v", got, got.Expiry)
	}
	form := s.forms[0]
	if s.paths[0] != "POST /oauth2/token" || len(form) != 3 || form["grant_type"] != "refresh_token" ||
		form["refresh_token"] != oldRefresh || form["client_id"] != "wink-cli" || s.headers[0].Get("Authorization") != "" {
		t.Errorf("%v %v", s.paths, form)
	}
}

func TestExchangeSpent(t *testing.T) {
	_, client := fake(t, oauth("invalid_grant"))
	if _, err := exchange(context.Background(), client, oldRefresh, start); !errors.Is(err, errSpent) {
		t.Errorf("%v", err)
	}
}

func TestExchangeFailures(t *testing.T) {
	tests := map[string]reply{
		"invalid_client":  oauth("invalid_client"),
		"500":             {500, `{"error":"invalid_grant"}`},
		"not json":        {200, "not json"},
		"no access token": {200, `{"refresh_token":"x"}`},
		"a bare 400":      {400, "no"},
	}
	for name, answer := range tests {
		_, client := fake(t, answer)
		_, err := exchange(context.Background(), client, oldRefresh, start)
		var typed *clierr.Error
		if errors.Is(err, errSpent) || !errors.As(err, &typed) || typed.Code == clierr.AuthRequired || typed.Title == "Login failed" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestExchangeNeverShowsTheToken(t *testing.T) {
	for _, status := range []int{200, 400, 500} {
		s, _ := fake(t, reply{status, `{"error":"invalid_client","error_description":"` + oldRefresh + `","detail":"` + oldRefresh + `"}`})
		var trace bytes.Buffer
		client := api.New(api.Options{Hosts: config.Hosts{API: s.URL, Integrations: s.URL, IAM: s.URL}, Debug: &trace})
		_, err := exchange(context.Background(), client, oldRefresh, start)
		if err == nil || strings.Contains(err.Error(), oldRefresh) || strings.Contains(trace.String(), oldRefresh) || trace.Len() == 0 {
			t.Errorf("%d: %v\n%s", status, err, trace.String())
		}
	}
}
