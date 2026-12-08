package cmd

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
)

// The texts that suggest a login without being about a missing one, as the packages that make them word them.
const (
	unsavedLogin  = `the refresh answered 500. The new login was not saved, so you may have to run "wink auth login" again`
	unreadableLog = `the stored login cannot be read: log in again with "wink auth login"`
)

func TestEveryLoginAdviceNamesTheProfileTheCommandLineNamed(t *testing.T) {
	named := profileAdvice{named: true, settings: config.Settings{Profile: "ci"}}
	unnamed := profileAdvice{settings: config.Settings{Profile: "ci"}}
	failure := &clierr.Error{Code: clierr.General, Title: "Refresh failed", Detail: unsavedLogin}
	got := named.explained(ctxb, failure)
	if clierr.CodeOf(got) != clierr.General || !errors.Is(got, failure) ||
		!strings.Contains(got.Error(), `run "wink auth login --profile ci" again`) {
		t.Errorf("%v", got)
	}
	// Without the profile on the command line, nothing changes, not even the error itself.
	if got := unnamed.explained(ctxb, failure); !errors.Is(got, failure) || got.Error() != failure.Error() {
		t.Errorf("%v", got)
	}
	// An error that is not about a login is not touched.
	other := errors.New("a failure of the network")
	if got := named.explained(ctxb, &clierr.Error{Code: clierr.ServerError, Title: "x", Detail: "Bad Gateway"}); strings.Contains(got.Error(), "--profile") {
		t.Errorf("%v", got)
	}
	if got := named.explained(ctxb, other); !errors.Is(got, other) {
		t.Errorf("%v", got)
	}
}

// A stored login that cannot be read is told in the same words, with the profile.
func TestAnUnreadableStoreAdvisesTheProfile(t *testing.T) {
	newSeams(t)
	_, env := signedIn(t, replying(200))
	testKeyring.fail = os.ErrPermission
	t.Cleanup(func() { testKeyring.fail = nil })
	advice := profileAdvice{store: storeOf(env), named: true, settings: config.Settings{Profile: "ci", LoginID: idA}}
	original := &clierr.Error{Code: clierr.AuthRequired, Title: "Not logged in", Detail: unreadableLog}
	got := advice.explained(ctxb, original)
	if clierr.CodeOf(got) != clierr.AuthRequired || !strings.Contains(got.Error(), `"wink auth login --profile ci"`) {
		t.Errorf("%v", got)
	}
}
