package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

const listItemSchema = `{"items":{"properties":{"enabled":{"type":"boolean"},"identifier":{"type":"string"},"index":{"type":"integer"},"kind":{"enum":["ALPHA","BETA"],"type":"string"}},"required":["enabled","identifier"],"type":"object"},"type":"array"}`

// listTable has operations whose body is a list: of objects, of strings, and one with no schema.
func listTable() []operation.Operation {
	op := func(verb, schema string, itemsChecked bool) operation.Operation {
		return operation.Operation{Group: "lists", Verb: verb, Method: "PUT", Path: ofAccount + "/items", Short: "Does " + verb,
			Long: "Does " + verb + ".", Host: operation.API, Account: "managingEntityIdentifier", Body: operation.RequiredBody,
			BodySchema: schema, ItemsChecked: itemsChecked}
	}
	return []operation.Operation{
		op("objects", listItemSchema, true),
		op("strings", `{"items":{"type":"string"},"type":"array"}`, true),
		// The generator does not hold the items of this one to the schema: the item is open, composed or has
		// a member that the platform fills in.
		op("loose", listItemSchema, false),
		op("kinds", `{"items":{"enum":["ALPHA","BETA"],"type":"string"},"type":"array"}`, true),
		op("bare", `{"type":"array"}`, true),
		// A schema that the check cannot read still gets the check that the body is a list.
		op("unreadable", `{"items":{"properties":{"a":{"type":["string","null"]}},"type":"object"},"type":"array"}`, true),
	}
}

func runList(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader("")
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, listTable()), args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func TestListBodyRefusedWithoutSending(t *testing.T) {
	const secret = "fake-secret-value"
	for name, c := range map[string]struct{ verb, data, mentions string }{
		"object":                      {"objects", `{"identifier":"a","enabled":true}`, "must be a JSON array"},
		"string":                      {"objects", `"fake-secret-value"`, "must be a JSON array"},
		"number":                      {"objects", `7`, "must be a JSON array"},
		"null":                        {"objects", `null`, "must be a JSON array"},
		"missing required":            {"objects", `[{"identifier":"a"}]`, "item 0: \"enabled\" is required"},
		"null required":               {"objects", `[{"identifier":"a","enabled":true},{"identifier":null,"enabled":true}]`, "item 1: \"identifier\" is required"},
		"wrong type":                  {"objects", `[{"identifier":"a","enabled":"yes"}]`, "item 0: \"enabled\" must be true or false"},
		"wrong integer":               {"objects", `[{"identifier":"a","enabled":true,"index":1.5}]`, "\"index\" must be a whole number"},
		"outside fixed list":          {"objects", `[{"identifier":"a","enabled":true,"kind":"GAMMA"}]`, "\"kind\" must be one of ALPHA, BETA"},
		"unknown field":               {"objects", `[{"identifier":"a","enabled":true,"nmme":"fake-secret-value"}]`, "\"nmme\" is not a field of this body"},
		"item not object":             {"objects", `["fake-secret-value"]`, "item 0: must be an object"},
		"item of wrong kind":          {"strings", `["a",1]`, "item 1: must be text"},
		"outside fixed list in items": {"kinds", `["ALPHA","GAMMA"]`, "item 1: must be one of ALPHA, BETA"},
		"null item":                   {"strings", `["a",null]`, "item 1: must be a value, not null"},
		"unreadable object":           {"unreadable", `{}`, "must be a JSON array"},
		"loose object":                {"loose", `{}`, "must be a JSON array"},
		"secret in a value":           {"objects", `[{"identifier":{"a":"fake-secret-value"},"enabled":true}]`, "\"identifier\" must be text"},
	} {
		e := newEcho(t)
		env := e.loggedIn(t, "    account: "+hotelID+"\n")
		got := runList(env, "lists", c.verb, "--data", c.data)
		if got.code != clierr.Usage || !strings.Contains(strings.ReplaceAll(got.stderr, `\"`, `"`), c.mentions) || len(e.body) != 0 || strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("%s: %+v, %d sent", name, got, len(e.body))
		}
		if dry := runList(env, "lists", c.verb, "--data", c.data, "--dry-run"); dry.code != clierr.Usage || len(e.body) != 0 {
			t.Errorf("%s dry: %+v", name, dry)
		}
	}
}

func TestListBodyAllowed(t *testing.T) {
	for name, c := range map[string]struct{ verb, data string }{
		"valid items":            {"objects", `[{"identifier":"a","enabled":true,"index":2,"kind":"beta"},{"identifier":"b","enabled":false}]`},
		"empty list":             {"objects", `[]`},
		"optional null":          {"objects", `[{"identifier":"a","enabled":true,"index":null}]`},
		"fixed list in any case": {"kinds", `["alpha","BETA"]`},
		"whole float":            {"objects", `[{"identifier":"a","enabled":true,"index":2.0}]`},
		"strings":                {"strings", `["a","b"]`},
		"items not checked":      {"loose", `[{"anything":1},"x",null]`},
		"unreadable items":       {"unreadable", `[{"a":1}]`},
		"no item schema":         {"bare", `[1,"a",{}]`},
		"padded array":           {"objects", " \n[{\"identifier\":\"a\",\"enabled\":true}]\n "},
	} {
		e := newEcho(t)
		env := e.loggedIn(t, "    account: "+hotelID+"\n")
		got := runList(env, "lists", c.verb, "--data", c.data)
		if got.code != 0 || len(e.body) != 1 || strings.TrimSpace(e.body[0]) != strings.TrimSpace(c.data) {
			t.Errorf("%s: %+v, sent %q", name, got, e.body)
		}
	}
}

func TestListBodyCutsTheFailures(t *testing.T) {
	op := listTable()[0]
	err := checkBody(op, []byte(`[{},{},{},{}]`))
	if err == nil || !strings.Contains(err.Error(), "more") || strings.Count(err.Error(), ";") != mostFailures {
		t.Errorf("%v", err)
	}
}

func TestListBodyHintsAtWinkAPI(t *testing.T) {
	op := listTable()[0]
	if err := checkBody(op, []byte(`{}`)); err == nil || !strings.Contains(err.Error(), "wink api") {
		t.Errorf("%v", err)
	}
	if err := checkBody(op, []byte(`[{"identifier":"a","enabled":true,"x":1}]`)); err == nil || !strings.Contains(err.Error(), "wink api") {
		t.Errorf("%v", err)
	}
	if err := checkBody(op, []byte(`[{"identifier":1,"enabled":true}]`)); err == nil || strings.Contains(err.Error(), "wink api") {
		t.Errorf("no hint for a wrong type: %v", err)
	}
}
