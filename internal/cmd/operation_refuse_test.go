package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/operation"
)

const issue14 = "https://github.com/wink-travel/cli/issues/14"

func TestRefusals(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	env["WINK_OUTPUT"] = "text"
	of := "/api/managing-entity/{account}"
	for args, want := range map[string]string{
		"widgets widget upload": "an upload yet (" + issue14 + "). Use, in a Unix-style shell: wink api '" + of + "/widget/<widget>/image' -X PUT " +
			"-H 'Content-Type: multipart/form-data; boundary=<boundary>' --input form.txt",
		// What a required query parameter needs is in the call.
		"widgets widget ship": "wink api '/api/widget/ship?kind=<kind>' -X POST -H",
		// Copied, the call must act on the same account of the same environment.
		"widgets widget upload w1 --account fake-one --env staging --profile default": "--input form.txt " +
			"--account 'fake-one' --env 'staging' --profile 'default'",
	} {
		refusedUnsent(t, e, env, want, strings.Fields(args)...)
	}
	// The argument is not asked for first: the refusal is what there is to say.
	refusedUnsent(t, e, env, "wink cannot send", "widgets", "widget", "upload")
	// What a shell would read is quoted.
	refusedUnsent(t, e, env, `--account 'it'\''s $(x)'`, "widgets", "widget", "upload", "--account", "it's $(x)")
	refusedUnsent(t, e, env, "takes no account", "widgets", "widget", "ship", "--account", hotelID)
	// A body is not what refuses any more.
	refusedUnsent(t, e, env, `"data" not set`, "widgets", "widget", "create")
}

// What the variables chose is part of the call as well: it may be run where they are not set.
func TestRefusalCarriesTheVariables(t *testing.T) {
	env := configDir(t, "profiles:\n  fake-profile:\n    id: "+loginID+"\n")
	env["WINK_ACCOUNT"], env["WINK_ENV"], env["WINK_PROFILE"] = "fake-one", "staging", "fake-profile"
	env["WINK_OUTPUT"] = "text"
	for args, want := range map[string]string{
		"widgets widget upload": "--input form.txt --account 'fake-one' --env 'staging' --profile 'fake-profile'",
		// A flag wins over the variable.
		"widgets widget upload --account other --env prod": "--account 'other' --env 'prod' --profile 'fake-profile'",
		// This call has no {account}, and "wink api" would refuse --account.
		"widgets widget ship": "form.txt --env 'staging' --profile 'fake-profile'",
	} {
		got := runTable(env, strings.Fields(args)...)
		if got.code != 2 || !strings.Contains(got.stderr, want) {
			t.Errorf("%s: %+v does not mention %q", args, got, want)
		}
	}
}

// A refused command asks for no login and looks nothing up.
func TestRefusalNeedsNothing(t *testing.T) {
	got := runTable(configDir(t, ""), "widgets", "widget", "upload", "--account", "fake-one")
	if got.code != 2 || !strings.Contains(got.stderr, issue14) {
		t.Errorf("%+v", got)
	}
}

func TestRefusedHelp(t *testing.T) {
	got := runTable(configDir(t, ""), "widgets", "widget", "upload", "--help")
	if got.code != 0 || !strings.Contains(got.stdout, "Not usable yet: wink cannot send an upload ("+issue14+").") {
		t.Errorf("%+v", got)
	}
	if usable := runTable(configDir(t, ""), "widgets", "widget", "list", "--help"); strings.Contains(usable.stdout, "Not usable") {
		t.Errorf("%+v", usable)
	}
}

// The suggested "wink api" call names no server, so every path must lead to its own.
func TestIntegrationsPathsRouteThemselves(t *testing.T) {
	for _, o := range generated.Operations() {
		routed := strings.HasPrefix(o.Path, "/api/channel-manager/") ||
			strings.HasPrefix(o.Path, "/api/managing-entity/{managingEntityIdentifier}/channel-manager/")
		if routed != (o.Host == operation.Integrations) {
			t.Errorf("%s %s goes to %s: the suggestion needs --host", o.Method, o.Path, o.Host)
		}
	}
}

// Over the platform's whole table: every command sends one request, with what it requires, and
// only the uploads refuse.
func TestEveryOperationRuns(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, o := range generated.Operations() {
		args := append(commandArgs(o, hotelID), "--yes")
		e.seen = nil
		got := invokeWith(false, env, args...)
		switch {
		// The fake answers the account list itself, and keeps no record of it.
		case o.Path == "/api/managing-entity/list":
			if got.code != 0 {
				t.Errorf("%v: %+v", args, got)
			}
		case o.Upload:
			if !unsupported(o) || got.code != 2 || len(e.seen) != 0 {
				t.Errorf("%v: %+v, %d sent", args, got, len(e.seen))
			}
		case unsupported(o) || got.code != 0 || len(e.seen) != 1 || e.seen[0].Method != o.Method || strings.Contains(e.seen[0].URL.Path, "{"):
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
