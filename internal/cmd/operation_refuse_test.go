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
		"widgets widget create": "a request body yet (" + issue14 + "). Use, in a Unix-style shell: wink api '" + of + "/widget' -X POST --input body.json",
		"widgets widget upload": "an upload yet (" + issue14 + "). Use, in a Unix-style shell: wink api '" + of + "/widget/<widget>/image' -X PUT " +
			"-H 'Content-Type: multipart/form-data; boundary=<boundary>' --input form.txt",
		"widgets widget search": "query parameters yet (" + issue14 + "). Use, in a Unix-style shell: wink api '/api/widget/search?q=<q>&size=<size>'",
		"widgets widget-part replace p1 --widget w1": "a request body and query parameters yet (" + issue14 + "). Use, in a Unix-style shell: wink api '" +
			of + "/widget/<widget>/part/<part>?mode=<mode>' -X POST --input body.json",
		// Without -X, "wink api" would send a body with POST.
		"widgets account purge": "Use, in a Unix-style shell: wink api '/api/managing-entity/<account-id>' -X GET --input body.json",
		// Copied, the call must act on the same account of the same environment.
		"widgets widget create --account fake-one --env staging --profile default": "--input body.json " +
			"--account 'fake-one' --env 'staging' --profile 'default'",
	} {
		refusedUnsent(t, e, env, want, strings.Fields(args)...)
	}
	// The argument and the flags are not asked for first: the refusal is what there is to say.
	refusedUnsent(t, e, env, "wink cannot send", "widgets", "widget-part", "replace")
	// What a shell would read is quoted.
	refusedUnsent(t, e, env, `--account 'it'\''s $(x)'`, "widgets", "widget", "create", "--account", "it's $(x)")
	refusedUnsent(t, e, env, "takes no account", "widgets", "widget", "search", "--account", hotelID)
}

// What the variables chose is part of the call as well: it may be run where they are not set.
func TestRefusalCarriesTheVariables(t *testing.T) {
	env := configDir(t, "profiles:\n  fake-profile:\n    id: "+loginID+"\n")
	env["WINK_ACCOUNT"], env["WINK_ENV"], env["WINK_PROFILE"] = "fake-one", "staging", "fake-profile"
	env["WINK_OUTPUT"] = "text"
	for args, want := range map[string]string{
		"widgets widget create": "--input body.json --account 'fake-one' --env 'staging' --profile 'fake-profile'",
		// A flag wins over the variable.
		"widgets widget create --account other --env prod": "--account 'other' --env 'prod' --profile 'fake-profile'",
		// This call has no {account}, and "wink api" would refuse --account.
		"widgets widget search": "size=<size>' --env 'staging' --profile 'fake-profile'",
	} {
		got := runTable(env, strings.Fields(args)...)
		if got.code != 2 || !strings.Contains(got.stderr, want) {
			t.Errorf("%s: %+v does not mention %q", args, got, want)
		}
	}
}

// A refused command asks for no login and looks nothing up.
func TestRefusalNeedsNothing(t *testing.T) {
	got := runTable(configDir(t, ""), "widgets", "widget", "create", "--account", "fake-one")
	if got.code != 2 || !strings.Contains(got.stderr, issue14) {
		t.Errorf("%+v", got)
	}
}

func TestRefusedHelp(t *testing.T) {
	got := runTable(configDir(t, ""), "widgets", "widget", "create", "--help")
	if got.code != 0 || !strings.Contains(got.stdout, "Not usable yet: wink cannot send a request body ("+issue14+").") {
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

// Over the platform's whole table: nothing is sent without what it requires.
func TestNothingRequiredIsLeftOut(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	id := "22222222-2222-4222-8222-222222222222"
	for _, o := range generated.Operations() {
		args := words(o)
		if o.Positional.Name != "" {
			args = append(args, id)
		}
		for _, p := range o.Flags {
			args = append(args, "--"+p.Label, id)
		}
		if o.Account != "" {
			args = append(args, "--account", hotelID)
		}
		e.seen = nil
		got := invokeWith(false, env, args...)
		switch {
		// The fake answers the account list itself, and keeps no record of it.
		case o.Path == "/api/managing-entity/list":
			if got.code != 0 {
				t.Errorf("%v: %+v", args, got)
			}
		case o.Body || o.Upload || len(o.Query) > 0:
			if got.code != 2 || len(e.seen) != 0 {
				t.Errorf("%v: %+v, %d sent", args, got, len(e.seen))
			}
		case got.code != 0 || len(e.seen) != 1 || e.seen[0].Method != o.Method || strings.Contains(e.seen[0].URL.Path, "{"):
			t.Errorf("%v: %+v, %d sent", args, got, len(e.seen))
		}
	}
}
