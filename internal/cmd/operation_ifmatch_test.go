package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// matchTable is a made-up table with an operation that takes If-Match and one that does not.
func matchTable() []operation.Operation {
	op := func(verb string, ifMatch bool) operation.Operation {
		return operation.Operation{Group: "versions", Verb: verb, Method: "PATCH", Path: ofAccount + "/item/{itemIdentifier}", Short: "Does " + verb,
			Long: "Does " + verb + ".", Host: operation.API, Account: "managingEntityIdentifier", IfMatch: ifMatch,
			Positional: operation.Param{Name: "itemIdentifier", Label: "item"}}
	}
	return []operation.Operation{op("plain", false), op("update", true)}
}

func runMatch(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader("")
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, matchTable()), args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func matchEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

func TestIfMatchOption(t *testing.T) {
	_, env := matchEnv(t)
	if got := runMatch(env, "versions", "update", "i1"); got.code != 0 {
		t.Errorf("never required: %+v", got)
	}
	if got := runMatch(env, "versions", "plain", "i1", "--if-match", "3"); got.code != clierr.Usage || got.stdout != "" {
		t.Errorf("a command without it has no --if-match: %+v", got)
	}
	if help := runMatch(env, "versions", "update", "--help"); !strings.Contains(help.stdout, "--if-match") {
		t.Errorf("%s", help.stdout)
	}
}

func TestIfMatchSent(t *testing.T) {
	e, env := matchEnv(t)
	for _, version := range []string{`"3"`, "W/\"fake\"", "7"} {
		before := len(e.seen)
		if got := runMatch(env, "versions", "update", "i1", "--if-match", version); got.code != 0 || len(e.seen) != before+1 {
			t.Fatalf("%q: %+v", version, got)
		}
		if got := e.seen[len(e.seen)-1].Header.Get("If-Match"); got != version {
			t.Errorf("sent %q, given %q", got, version)
		}
	}
	runMatch(env, "versions", "update", "i1")
	if _, has := e.seen[len(e.seen)-1].Header["If-Match"]; has {
		t.Error("a header that was not asked for")
	}
}

func TestIfMatchRefused(t *testing.T) {
	e, env := matchEnv(t)
	for name, value := range map[string]string{"empty": "", "spaces": "   ", "leading": " fake-ver", "trailing": "fake-ver ", "tab": "\tfake-ver", "newline": "fake-ver\nsion", "control": "fake-ver\x01sion", "delete": "fake-ver\x7fsion"} {
		got := runMatch(env, "versions", "update", "i1", "--if-match", value)
		if got.code != clierr.Usage || !strings.Contains(got.stderr, "--if-match") || strings.Contains(got.stderr, "fake-ver") || len(e.seen) != 0 {
			t.Errorf("%s: %+v, %d sent", name, got, len(e.seen))
		}
	}
}

func TestIfMatchDryRun(t *testing.T) {
	e, env := matchEnv(t)
	got := dryRun(t, runMatch(env, "versions", "update", "i1", "--if-match", "v3", "--dry-run"))
	if len(e.seen) != 0 || len(got.Headers["If-Match"]) != 1 || got.Headers["If-Match"][0] != "v3" {
		t.Errorf("%+v", got)
	}
}

func TestIfMatchConflictAdvice(t *testing.T) {
	e, env := matchEnv(t)
	const advice = "read it again"
	for _, status := range []int{409, 412} {
		e.answers(status, "application/problem+json", `{"title":"Conflict","detail":"the version is stale"}`)
		with := runMatch(env, "versions", "update", "i1", "--if-match", "v1")
		if with.code == 0 || !strings.Contains(with.stderr, "Conflict") || !strings.Contains(with.stderr, "the version is stale") || !strings.Contains(with.stderr, advice) {
			t.Errorf("%d: %+v", status, with)
		}
		if without := runMatch(env, "versions", "update", "i1"); strings.Contains(without.stderr, advice) {
			t.Errorf("%d without the header: %+v", status, without)
		}
	}
	// A 409 that is not about the version is something else: a duplicate, say.
	e.answers(409, "application/problem+json", `{"title":"Conflict","detail":"the name is taken"}`)
	if other := runMatch(env, "versions", "update", "i1", "--if-match", "v1"); other.code == 0 || strings.Contains(other.stderr, advice) {
		t.Errorf("a 409 about a name: %+v", other)
	}
	e.answers(404, "application/problem+json", `{"title":"Missing"}`)
	if other := runMatch(env, "versions", "update", "i1", "--if-match", "v1"); other.code == 0 || strings.Contains(other.stderr, advice) {
		t.Errorf("%+v", other)
	}
}
