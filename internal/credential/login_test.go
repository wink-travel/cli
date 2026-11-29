package credential

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/wink-travel/cli/internal/config"
)

const (
	fakeAccess  = "fake-access-token-aaaa"
	fakeRefresh = "fake-refresh-token-bbbb"
)

var testHosts = config.Hosts{API: "https://api.test", Integrations: "https://int.test", IAM: "https://iam.test"}

func testLogin() Login {
	return Login{
		Kind: Device, AccessToken: fakeAccess, RefreshToken: fakeRefresh,
		Expiry: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Scopes: []string{"account.read", "booking.write"}, Hosts: testHosts,
	}
}

func sameLogin(a, b Login) bool {
	return a.Kind == b.Kind && a.AccessToken.Reveal() == b.AccessToken.Reveal() && a.RefreshToken.Reveal() == b.RefreshToken.Reveal() &&
		a.Expiry.Equal(b.Expiry) && strings.Join(a.Scopes, " ") == strings.Join(b.Scopes, " ") && a.Hosts == b.Hosts
}

func leaks(s string) bool {
	return strings.Contains(s, "fake-access") || strings.Contains(s, "fake-refresh") ||
		strings.Contains(s, fmt.Sprintf("%x", fakeAccess)) || strings.Contains(s, fmt.Sprintf("%X", fakeAccess))
}

func TestSecretNeverPrints(t *testing.T) {
	login := testLogin()
	var shown []string
	for _, value := range []any{login, &login, login.AccessToken, &login.RefreshToken, []Secret{login.AccessToken}, map[string]Secret{"a": login.RefreshToken}} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d"} {
			shown = append(shown, fmt.Sprintf(verb, value))
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		asYAML, err := yaml.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		shown = append(shown, string(encoded), string(asYAML), fmt.Sprint(value), fmt.Errorf("%v: %w", value, errors.New("x")).Error())
	}
	shown = append(shown, login.AccessToken.String(), login.AccessToken.GoString())
	for _, s := range shown {
		if leaks(s) {
			t.Errorf("shown: %s", s)
		}
	}
	if got := fmt.Sprint(login.AccessToken); got != "[redacted]" {
		t.Errorf("%q", got)
	}
	if got := fmt.Sprint(Secret("")); got != "" {
		t.Errorf("empty = %q", got)
	}
	if login.AccessToken.Reveal() != fakeAccess {
		t.Error("Reveal lost the value")
	}
}
