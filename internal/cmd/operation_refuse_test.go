package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/operation"
)

// "wink api" names no server, so every path must lead to its own.
func TestIntegrationsPathsRouteThemselves(t *testing.T) {
	for _, o := range generated.Operations() {
		routed := strings.HasPrefix(o.Path, "/api/channel-manager/") ||
			strings.HasPrefix(o.Path, "/api/managing-entity/{managingEntityIdentifier}/channel-manager/")
		if routed != (o.Host == operation.Integrations) {
			t.Errorf("%s %s goes to %s: the suggestion needs --host", o.Method, o.Path, o.Host)
		}
	}
}

// Over the platform's whole table: every command sends one request, with what it requires.
func TestEveryOperationRuns(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, o := range generated.Operations() {
		args := append(append(commandArgs(o, hotelID), uploadArgs(t, o)...), "--yes")
		e.seen = nil
		got := invokeWith(false, env, args...)
		switch {
		// The fake answers the account list itself, and keeps no record of it.
		case o.Path == "/api/managing-entity/list":
			if got.code != 0 {
				t.Errorf("%v: %+v", args, got)
			}
		case got.code != 0 || len(e.seen) != 1 || e.seen[0].Method != o.Method || strings.Contains(e.seen[0].URL.Path, "{") ||
			o.Upload != strings.HasPrefix(e.seen[0].Header.Get("Content-Type"), "multipart/form-data; boundary="):
			t.Errorf("%v: %+v, %d sent", args, got, len(e.seen))
		}
	}
}

// `managingEntityIdentifier` of a query is an entity to leave out of a check, not the account in force.
func TestAccountQueryOption(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	got := decode[echoed](t, wink(t, env, "settings", "managing-entity", "is-name-unique", "--name", "x",
		"--managing-entity-identifier", twinID))
	if got.Path != "/api/managing-entity/name" || got.Query != "managingEntityIdentifier="+twinID+"&name=x" {
		t.Errorf("%+v", got)
	}
	// Nothing of the selected account goes with it.
	if got := decode[echoed](t, wink(t, env, "settings", "managing-entity", "is-name-unique", "--name", "x")); got.Query != "name=x" {
		t.Errorf("%+v", got)
	}
	e.seen = nil
	failsWith(t, invokeWith(false, env, "settings", "managing-entity", "is-name-unique", "--name", "x", "--account", hotelID), 2, "takes no account")
	if len(e.seen) != 0 {
		t.Errorf("%d sent", len(e.seen))
	}
}

// commandArgs is a command line that satisfies an operation: an id for each argument and flag, the
// account (by the given value) where it takes one, each required option, and a body where one is
// required.
func commandArgs(o operation.Operation, account string) []string {
	const id = "22222222-2222-4222-8222-222222222222"
	args := words(o)
	if o.Positional.Name != "" {
		args = append(args, id)
	}
	for _, p := range o.Flags {
		args = append(args, "--"+p.Label, id)
	}
	if o.Account != "" {
		args = append(args, "--account", account)
	}
	for _, q := range o.Query {
		if q.Required {
			args = append(args, optionArgs(q)...)
		}
	}
	if o.Body == operation.RequiredBody {
		args = append(args, "--data", requiredBody(o))
	}
	return args
}
