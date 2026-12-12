package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/config"
)

func TestSelectSaysAnUnusableVariableWillFail(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	for _, value := range []string{"   ", "a\x01b"} {
		got := invokeWith(false, plus(env, "WINK_ACCOUNT", value), "account", "select", hotelID)
		if got.code != 0 || !strings.Contains(got.stderr, "will fail") || strings.Contains(got.stderr, "takes precedence") {
			t.Errorf("%q: %+v", value, got)
		}
	}
}

func TestOwnSettingsKeepTheAccountOfTheProfile(t *testing.T) {
	streams, _, _ := testIO(false)
	streams.Getenv = func(name string) string {
		if name == "WINK_ACCOUNT" {
			return agencyID
		}
		return ""
	}
	r := &statusRun{
		cmd: &cobra.Command{}, session: &session{streams: streams},
		file: config.File{Profiles: map[string]config.Profile{"other": {Account: hotelID}}},
	}
	got, err := r.ownSettings("other")
	if err != nil || got.Account != hotelID {
		t.Errorf("%q, %v", got.Account, err)
	}
}
