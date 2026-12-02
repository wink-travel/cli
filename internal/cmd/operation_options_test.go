package cmd

import (
	"net/url"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

// optionArgs is a valid way to give an option, for a test that runs every command.
func optionArgs(q operation.Query) []string {
	flag := "--" + q.Label
	switch {
	case len(q.Values) > 0:
		return []string{flag, q.Values[0]}
	case q.Kind == operation.Boolean:
		return []string{flag}
	case q.Kind == operation.Integer:
		return []string{flag, "1"}
	case q.Kind == operation.Date:
		return []string{flag, "2026-01-02"}
	case q.Kind == operation.DateTime:
		return []string{flag, "2026-01-02T03:04:05Z"}
	}
	return []string{flag, "x"}
}

const fakeSecret = "zz-not-a-secret"

func optionEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	return e, env
}

func TestQueryOptionsSend(t *testing.T) {
	_, env := optionEnv(t)
	got := ran(t, env, "widgets", "options", "--q", "bar", "--size", "3", "--active", "--tags", "a", "--tags", "b",
		"--from", "2026-01-31", "--until", "2026-01-31T09:30:00Z", "--state", "OPEN")
	want := "active=true&from=2026-01-31&q=bar&size=3&state=OPEN&tags=a&tags=b&until=2026-01-31T09%3A30%3A00Z"
	if got.Query != want {
		t.Errorf("%s, want %s", got.Query, want)
	}
	// What wink api sends for the same request.
	if api := sent(t, env, "/api/options?"+want); got != api {
		t.Errorf("%+v, wink api sends %+v", got, api)
	}
}

func TestQueryValuesAreOne(t *testing.T) {
	_, env := optionEnv(t)
	for _, value := range []string{"a&b=c", "x#y", "50%", "a+b", "a b", "é", "a;b", "a=b", "%26", "?"} {
		got := ran(t, env, "widgets", "options", "--q", value)
		parsed, err := url.ParseQuery(got.Query)
		if err != nil || len(parsed) != 1 || len(parsed["q"]) != 1 || parsed["q"][0] != value {
			t.Errorf("%q: %q parses to %v, %v", value, got.Query, parsed, err)
		}
	}
}

func TestQueryEnum(t *testing.T) {
	e, env := optionEnv(t)
	if got := ran(t, env, "widgets", "options", "--state", "open"); got.Query != "state=OPEN" {
		t.Errorf("%+v", got)
	}
	if got := ran(t, env, "widgets", "options", "--state", "Closed"); got.Query != "state=CLOSED" {
		t.Errorf("%+v", got)
	}
	e.seen = nil
	refusedUnsent(t, e, env, "OPEN, CLOSED", "widgets", "options", "--state", "nope")
}

func TestQueryList(t *testing.T) {
	_, env := optionEnv(t)
	if got := ran(t, env, "widgets", "options", "--tags", "a,b", "--tags", "c"); got.Query != "tags=a%2Cb&tags=c" {
		t.Errorf("%+v", got)
	}
}

func TestQueryBoolean(t *testing.T) {
	_, env := optionEnv(t)
	for args, want := range map[string]string{"": "", "--active": "active=true", "--active=false": "active=false", "--active=true": "active=true"} {
		got := ran(t, env, append([]string{"widgets", "options"}, strings.Fields(args)...)...)
		if got.Query != want {
			t.Errorf("%q: %q, want %q", args, got.Query, want)
		}
	}
	// A required one counts --must=false as given.
	if got := ran(t, env, "widgets", "needs", "--q", "x", "--must=false", "--items", "i"); got.Query != "items=i&must=false&q=x" {
		t.Errorf("%+v", got)
	}
}

func TestQueryNeverDefault(t *testing.T) {
	_, env := optionEnv(t)
	if got := ran(t, env, "widgets", "options"); got.Query != "" {
		t.Errorf("%+v", got)
	}
}

func TestQueryRefused(t *testing.T) {
	e, env := optionEnv(t)
	for _, c := range []struct {
		mention string
		args    []string
	}{
		{"required", []string{"needs"}},
		{"required", []string{"needs", "--q", "x", "--must"}},
		{"required", []string{"needs", "--q", "x", "--items", "i"}},
		{"--q is empty", []string{"options", "--q="}},
		{"--tags is empty", []string{"options", "--tags="}},
		{"--tags is empty", []string{"options", "--tags", "a", "--tags", ""}},
		{"--size must be a whole number", []string{"options", "--size", "1.5"}},
		{"--size must be a whole number", []string{"options", "--size", fakeSecret}},
		{"--from must be a date", []string{"options", "--from", "2026-13-01"}},
		{"--from must be a date", []string{"options", "--from", fakeSecret}},
		{"--until must be a date and time", []string{"options", "--until", "2026-01-01"}},
		{"--state must be one of", []string{"options", "--state", fakeSecret}},
	} {
		e.seen = nil
		got := runTable(env, append([]string{"widgets"}, c.args...)...)
		if got.code != 2 || len(e.seen) != 0 || !strings.Contains(got.stderr, c.mention) || strings.Contains(got.stderr, fakeSecret) {
			t.Errorf("%v: %+v, %d sent; want exit 2 mentioning %q and not the value", c.args, got, len(e.seen), c.mention)
		}
	}
}

// pflag itself says what a true or false option was given, so only that case is left to it.
func TestQueryBooleanMistake(t *testing.T) {
	e, env := optionEnv(t)
	refusedUnsent(t, e, env, "--active", "widgets", "options", "--active=maybe")
}

// A word that a shell split off a value is a mistake of quoting, and what it said is not repeated.
func TestStrayWordsAreNotQuoted(t *testing.T) {
	e, env := optionEnv(t)
	for _, args := range [][]string{
		{"echo", "--data", "{a:", fakeSecret + "}"},
		{"options", "--q", "a", fakeSecret},
		{"widget", "show", "w1", fakeSecret},
		{"widget", "upload", "w1", fakeSecret},
		{"widget", "list", fakeSecret},
	} {
		e.seen = nil
		got := runTable(env, append([]string{"widgets"}, args...)...)
		if got.code != 2 || len(e.seen) != 0 || strings.Contains(got.stderr, fakeSecret) || !strings.Contains(got.stderr, "quote") {
			t.Errorf("%v: %+v, %d sent; want exit 2 with a hint about quoting and not the word", args, got, len(e.seen))
		}
	}
	// The slips that end so: --flag false, and a file that lacks its @.
	refusedUnsent(t, e, env, "--flag=false", "widgets", "options", "--active", "false")
	refusedUnsent(t, e, env, "--data @file", "widgets", "echo", "--data", "body.json")
}

func TestQueryHelp(t *testing.T) {
	env := configDir(t, "")
	got := runTable(env, "widgets", "options", "--help")
	// The word after an option is its type, as pflag shows it.
	for _, part := range []string{"--size number", "--from date", "--until time", "--tags text", "whole number", "true or false", "date and time", "one of OPEN, CLOSED", "may be repeated"} {
		if got.code != 0 || !strings.Contains(got.stdout, part) {
			t.Errorf("%s: %+v", part, got)
		}
	}
	got = runTable(env, "widgets", "needs", "--help")
	for _, part := range []string{"(required)", "wink widgets needs --q <q> --must --items <items>"} {
		if !strings.Contains(got.stdout, part) {
			t.Errorf("%s: %+v", part, got)
		}
	}
}
