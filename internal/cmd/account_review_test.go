package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wink-travel/cli/internal/fsutil"
)

// failsWithout is failsWith for advice that must not be given.
func failsWithout(t *testing.T, got outcome, advice string) {
	t.Helper()
	if strings.Contains(got.stderr, advice) {
		t.Errorf("%q advises %q", got.stderr, advice)
	}
}

// Selecting another account would not help while a flag or variable chooses it.
func TestARefusedOverrideSaysHowToChangeIt(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	for _, tt := range []struct {
		got    outcome
		advice string
	}{
		{invokeWith(false, env, "account", "current", "--account", strangerID), "--account"},
		{invokeWith(false, plus(env, "WINK_ACCOUNT", strangerID), "account", "current"), "WINK_ACCOUNT"},
	} {
		failsWith(t, tt.got, 4, tt.advice)
		failsWithout(t, tt.got, "wink account select")
	}
}

// The profile's account is not used in another environment, and selecting one would not change that.
func TestNoAccountInAnotherEnvironment(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	for _, tt := range []struct {
		got  outcome
		code int
	}{
		{invokeWith(false, env, "account", "current", "--env", "staging"), 5},
		{invokeWith(false, plus(env, "WINK_ENV", "staging"), "account", "get"), 2},
	} {
		failsWith(t, tt.got, tt.code, "prod", "staging", "use a profile for staging")
		failsWithout(t, tt.got, "wink account select")
		// The profile's login is not used there either, so an account alone would not help.
		failsWithout(t, tt.got, "--account")
	}
}

// "select" without the flag would change another profile than the one the advice is about.
func TestTheAdviceKeepsToTheProfileNamed(t *testing.T) {
	const advice = "wink account select --profile default"
	a := newAccounts(t)
	for _, tt := range []struct {
		settings, command string
		code              int
	}{
		{"", "current", 5},
		{"", "get", 2},
		{"    account: " + strangerID + "\n", "current", 4},
	} {
		env := a.loggedIn(t, tt.settings)
		other := "active_profile: other\n" + configText(t, env) + "  other:\n    env: prod\n"
		if err := os.WriteFile(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml"), []byte(other), 0o600); err != nil {
			t.Fatal(err)
		}
		failsWith(t, invokeWith(false, env, "account", tt.command, "--profile", "default"), tt.code, advice)
	}
}

// WINK_ENV stays in force for the command the advice names, so that command has to override it too.
func TestTheAdviceOverridesAnotherWinkEnv(t *testing.T) {
	a := newAccounts(t)
	env := plus(a.loggedIn(t, ""), "WINK_ENV", "staging")
	failsWith(t, invokeWith(false, env, "account", "current", "--env", "prod"), 5, "wink account select --env prod")
}

const (
	letteredID = "abcdefab-4444-4444-8444-444444444444"
	shoutedID  = "ABCDEFAB-4444-4444-8444-444444444444"
)

func TestSelectStoresTheIDAsThePlatformWritesIt(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	a.byID[shoutedID] = accountJSON(letteredID, "Fake Lettered", "fake-lettered")
	wink(t, env, "account", "select", shoutedID)
	if account := stored(t, env).Profiles["default"].Account; account != letteredID {
		t.Errorf("stored %q", account)
	}
}

func TestSelectRefusesAnAnswerAboutAnotherAccount(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	before := configText(t, env)
	for _, answered := range []string{twinID, "not-an-id"} {
		a.byID[agencyID] = accountJSON(answered, "Fake Other", "fake-other")
		failsWith(t, invokeWith(false, env, "account", "select", agencyID), 1, "Unexpected response")
	}
	if configText(t, env) != before {
		t.Error("the file changed")
	}
}

func TestSelectInterruptedWhileWaitingForTheFile(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	before := configText(t, env)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	released := make(chan struct{})
	a.during = func() {
		// Another wink process is writing the file.
		unlock, err := fsutil.Lock(context.Background(), filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml.lock"), time.Second)
		if err != nil {
			t.Error(err)
			close(released)
			return
		}
		go func() {
			defer close(released)
			// Long enough for select to be waiting for the lock.
			time.Sleep(500 * time.Millisecond)
			cancel()
			unlock()
		}()
	}
	got := answering(ctx, env, strings.NewReader(""), "account", "select", agencyID)
	<-released
	if got.code != 1 || got.stdout != "" || configText(t, env) != before {
		t.Errorf("%+v, %q", got, configText(t, env))
	}
}

// The login that confirms access and the profile that is written come from one reading of the file.
func TestSelectKeepsToOneProfileWhenAnotherIsActivatedMeanwhile(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	path := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
	both := configText(t, env) + "  other:\n    api_host: " + a.URL + "\n"
	if err := os.WriteFile(path, []byte(both), 0o600); err != nil {
		t.Fatal(err)
	}
	asked := 0
	streams, stdout, stderr := testIO(false)
	streams.Getenv = func(name string) string {
		// The second look for the profile is select's own, just after it read the file.
		if name == "WINK_PROFILE" {
			if asked++; asked == 2 {
				if err := os.WriteFile(path, []byte("active_profile: other\n"+both), 0o600); err != nil {
					t.Error(err)
				}
			}
		}
		return env[name]
	}
	code := Execute(testInfo, []string{"account", "select", agencyID}, streams)
	if asked < 2 {
		t.Fatalf("the profile was not activated during select: %d looks", asked)
	}
	if code != 0 || stored(t, env).Profiles["default"].Account != agencyID {
		t.Errorf("code %d: %s%s", code, stdout, stderr)
	}
}
