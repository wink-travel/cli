package cmd

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configText(t *testing.T, env map[string]string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

type selectedRow struct {
	ID, Name, UniqueID, Type, Status, Profile string
}

func TestSelectStoresTheID(t *testing.T) {
	for _, value := range []string{"Fake Hotel One", "fake-one", hotelID} {
		a := newAccounts(t)
		env := a.loggedIn(t, "")
		got := decode[selectedRow](t, wink(t, env, "account", "select", value))
		if got.ID != hotelID || got.Profile != "default" || got.Name != "Fake Hotel One" || got.Status != "ACTIVE" {
			t.Errorf("%s: %+v", value, got)
		}
		if account := stored(t, env).Profiles["default"].Account; account != hotelID {
			t.Errorf("%s: stored %q", value, account)
		}
		if a.requests[len(a.requests)-1] != "/api/managing-entity/"+hotelID {
			t.Errorf("%s: access was not confirmed: %v", value, a.requests)
		}
		// Selecting it again changes nothing and still succeeds.
		before := configText(t, env)
		wink(t, env, "account", "select", value)
		if configText(t, env) != before {
			t.Errorf("%s: written again", value)
		}
	}
}

func TestSelectByPicking(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	got := answering(context.Background(), env, strings.NewReader("3\n"), "account", "select")
	if got.code != 0 || stored(t, env).Profiles["default"].Account != twinID || !strings.Contains(got.stderr, "Fake Hotel One") {
		t.Errorf("%+v", got)
	}
	// The variable plays no part in what is offered or stored, and still wins afterwards.
	got = answering(context.Background(), plus(env, "WINK_ACCOUNT", hotelID), strings.NewReader("2\n"), "account", "select")
	if got.code != 0 || stored(t, env).Profiles["default"].Account != agencyID || !strings.Contains(got.stderr, "WINK_ACCOUNT") {
		t.Errorf("%+v", got)
	}
}

func TestSelectAnAmbiguousName(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	before := configText(t, env)
	failsWith(t, invokeWith(false, env, "account", "select", "Fake Twin"), 2, agencyID, twinID)
	if configText(t, env) != before {
		t.Error("the file changed")
	}
	got := answering(context.Background(), env, strings.NewReader("1\n"), "account", "select", "Fake Twin")
	if got.code != 0 || stored(t, env).Profiles["default"].Account != agencyID {
		t.Errorf("%+v", got)
	}
}

func TestSelectChangesNothingWhenRefused(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	before := configText(t, env)
	failsWith(t, invokeWith(false, env, "account", "select", strangerID), 4)
	a.status = http.StatusNotFound
	failsWith(t, invokeWith(false, env, "account", "select", agencyID), 5)
	failsWith(t, invokeWith(false, env, "account", "select", "nobody"), 5, "wink account list")
	if configText(t, env) != before {
		t.Error("the file changed")
	}
}

// A script takes a failure to mean that nothing changed, also when only the output could not be made.
func TestSelectChangesNothingWhenItsResultCannotBeShown(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	before := configText(t, env)
	for _, flags := range [][]string{
		{"--columns", "bogus"}, {"--jq", ".["}, {"--template", "{{"}, {"--jq", ".id.deeper"}, {"--template", "{{.nope.deeper}}"},
	} {
		got := invokeWith(false, env, append([]string{"account", "select", "fake-agency"}, flags...)...)
		if got.code == 0 || got.stdout != "" || configText(t, env) != before {
			t.Errorf("%v: %+v, %q", flags, got, configText(t, env))
		}
	}
	got := wink(t, env, "account", "select", "fake-agency", "--jq", ".id")
	if strings.Trim(got.stdout, "\"\n") != agencyID {
		t.Errorf("%+v", got)
	}
}

func TestSelectRefusesBeforeAskingTheServer(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	failsWith(t, invokeWith(false, env, "account", "select"), 2, "account")
	failsWith(t, invokeWith(false, env, "account", "select", "fake-one", "--account", hotelID), 2, "--account")
	failsWith(t, invokeWith(false, env, "account", "select", "fake-one", "--env", "staging"), 2, "staging")
	failsWith(t, invokeWith(false, plus(env, "WINK_ENV", "staging"), "account", "select", "fake-one"), 2, "staging")
	for _, args := range [][]string{{"account", "select", ""}, {"account", "select", "  "}} {
		got := answering(context.Background(), env, strings.NewReader("1\n"), args...)
		if got.code != 2 || strings.Contains(got.stderr, "Which") {
			t.Errorf("%q: %+v", args, got)
		}
	}
	if len(a.requests) != 0 {
		t.Errorf("asked %v", a.requests)
	}
	wink(t, env, "account", "select", "fake-one", "--env", "prod")
}

func TestSelectWithNothingToChoose(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	a.byID = nil
	got := answering(context.Background(), env, strings.NewReader("1\n"), "account", "select")
	if got.code != 5 || strings.Contains(got.stderr, "Which") {
		t.Errorf("%+v", got)
	}
}

func TestSelectCancelled(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "    account: "+hotelID+"\n")
	before := configText(t, env)
	got := answering(context.Background(), env, strings.NewReader("\n"), "account", "select")
	if got.code != 1 || !strings.Contains(got.stderr, "cancelled") {
		t.Errorf("empty line: %+v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Ctrl-C while the access is being confirmed.
	a.during = cancel
	got = answering(ctx, env, strings.NewReader("2\n"), "account", "select")
	if got.code != 1 || configText(t, env) != before {
		t.Errorf("interrupt: %+v", got)
	}
}

func TestSelectLeavesAProfileThatChangedMeanwhile(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	path := filepath.Join(env["WINK_CONFIG_DIR"], "config.yaml")
	changed := "profiles:\n  default:\n    env: staging\n"
	a.during = func() {
		if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
			t.Error(err)
		}
	}
	failsWith(t, invokeWith(false, env, "account", "select", "fake-one"), 1, "run the command again")
	if configText(t, env) != changed {
		t.Errorf("written: %q", configText(t, env))
	}
}
