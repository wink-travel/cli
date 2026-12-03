package credential

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestClientCredentialsRoundTripAndStayHidden(t *testing.T) {
	for _, insecure := range []bool{true, false} {
		f := newFixture(t)
		store := f.store(insecure)
		login := Login{
			Kind: ClientCredentials, AccessToken: "access-1", Expiry: time.Now().Add(time.Hour).Truncate(time.Second),
			Hosts: testHosts, ClientID: "app-1", ClientSecret: "the-client-secret",
		}
		if err := store.Save(context.Background(), profileA, login); err != nil {
			t.Fatal(err)
		}
		got, err := store.Load(context.Background(), profileA, testHosts)
		if err != nil || got.ClientID != "app-1" || got.ClientSecret.Reveal() != "the-client-secret" || got.Kind != ClientCredentials {
			t.Fatalf("insecure=%v: %+v, %v", insecure, got, err)
		}
		if shown := strings.Join([]string{got.ClientSecret.String(), got.AccessToken.String()}, " "); strings.Contains(shown, "secret") {
			t.Errorf("shown as %q", shown)
		}
	}
}
