package cmd

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

// stubSource is a token source with fixed answers.
type stubSource struct {
	token, refreshed string
	err              error
}

func (s stubSource) Token(context.Context) (string, error)           { return s.token, s.err }
func (s stubSource) Refresh(context.Context, string) (string, error) { return s.refreshed, s.err }

func TestAdvisedSourcePassesWhatIsNotAboutTheLoginThrough(t *testing.T) {
	plain := errors.New("a failure of the network")
	for name, c := range map[string]struct {
		source stubSource
		want   error
	}{"a token": {stubSource{token: "fake-token", refreshed: "fake-new"}, nil}, "another failure": {stubSource{err: plain}, plain}} {
		advised := advisedSource{TokenSource: c.source}
		gotToken, err := advised.Token(ctxb)
		gotRefreshed, errRefresh := advised.Refresh(ctxb, "fake-old")
		if !errors.Is(err, c.want) || !errors.Is(errRefresh, c.want) || gotToken != c.source.token || gotRefreshed != c.source.refreshed {
			t.Errorf("%s: %q %q %v %v", name, gotToken, gotRefreshed, err, errRefresh)
		}
	}
	// A failure that is about the login is the one that is reworded: it keeps its code.
	_, err := advisedSource{TokenSource: stubSource{err: &clierr.Error{Code: clierr.General, Title: "x"}}}.Token(ctxb)
	if clierr.CodeOf(err) != clierr.General {
		t.Errorf("%v", err)
	}
}

// Whichever command asks for the login, the advice names the profile that the command line named, and
// only that one.
func TestEveryCommandAdvisesTheProfileTheCommandLineNamed(t *testing.T) {
	newSeams(t)
	env := configDir(t, "profiles:\n  ci:\n    api_host: http://127.0.0.1:1\n    account: "+hotelID+"\n  default:\n    api_host: http://127.0.0.1:1\n    account: "+hotelID+"\n")
	for name, args := range map[string][]string{
		"account list": {"account", "list"}, "api": {"api", "/api/x"}, "a resource command": {"webhooks", "list"},
	} {
		got := invokeWith(false, env, append(args, "--profile", "ci")...)
		advised(t, name, got, 3, `run "wink auth login --profile ci"`)
		// Not named on the command line: a variable that chose the profile is not part of the advice.
		got = invokeWith(false, plus(env, "WINK_PROFILE", "ci"), args...)
		said := strings.ReplaceAll(got.stdout+got.stderr, `\"`, `"`)
		if got.code != 3 || !strings.Contains(said, `run "wink auth login"`) || strings.Contains(said, "--profile") {
			t.Errorf("%s with WINK_PROFILE: %+v", name, got)
		}
	}
}
