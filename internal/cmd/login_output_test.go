package cmd

import (
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

// Output that cannot be produced is refused before the person is asked to approve anything: a script
// takes a failed command to mean that nothing changed.
func TestLoginRefusesBadOutputOptionsBeforeAnything(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	for name, args := range map[string][]string{
		"bad --jq":       {"--jq", ".["},
		"bad --template": {"--template", "{{"},
		"bad --output":   {"--output", "nonsense"},
	} {
		env := p.env(t, "")
		before := snapshot(t, env)
		requests := len(p.requests)
		got := login(ctxb, false, env, args...)
		if got.code != clierr.Usage || got.stdout != "" || snapshot(t, env) != before || len(p.requests) != requests {
			t.Errorf("%s: %+v, %d requests, changed %v", name, got, len(p.requests)-requests, snapshot(t, env) != before)
		}
		if _, found := storedLogin(t, env, "default"); found {
			t.Errorf("%s: a login was saved", name)
		}
	}
}

// The other commands that change something are asked the same.
func TestOtherCommandsRefuseBadOutputOptionsBeforeChangingAnything(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	if got := login(ctxb, false, env); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	before := snapshot(t, env)
	for name, args := range map[string][]string{
		"logout":                 {"auth", "logout", "--jq", ".["},
		"logout with a template": {"auth", "logout", "--template", "{{"},
		"status":                 {"auth", "status", "--jq", ".["},
	} {
		requests := len(p.requests)
		got := invokeWith(false, env, args...)
		if got.code != clierr.Usage || snapshot(t, env) != before || len(p.requests) != requests {
			t.Errorf("%s: %+v, %d requests, changed %v", name, got, len(p.requests)-requests, snapshot(t, env) != before)
		}
	}
}
