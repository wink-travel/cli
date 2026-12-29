package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// checkedTable has one operation whose body is checked and one whose body is not.
func checkedTable() []operation.Operation {
	op := func(verb string, checked bool) operation.Operation {
		return operation.Operation{Group: "checks", Verb: verb, Method: "POST", Path: ofAccount + "/item", Short: "Does " + verb,
			Long: "Does " + verb + ".", Host: operation.API, Account: "managingEntityIdentifier", Body: operation.OptionalBody, Checked: checked,
			Fields: []operation.Field{
				{Name: "name", Label: "name", Kind: operation.Text},
				{Name: "roomCount", Label: "room-count", Kind: operation.Integer},
				{Name: "price", Label: "price", Kind: operation.Number},
				{Name: "on", Label: "on", Kind: operation.Boolean},
				{Name: "kind", Label: "kind", Kind: operation.Text, Values: []string{"Alpha", "Beta"}},
			},
			Others: []string{"owner", "tags"}, Required: []string{"name", "owner"}}
	}
	return []operation.Operation{op("save", true), op("loose", false)}
}

func runChecked(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader("")
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, checkedTable()), args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func checkedEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

func TestCheckRefusesWithoutSending(t *testing.T) {
	const secret = "fake-secret-value"
	for name, c := range map[string]struct{ data, mentions string }{
		"missing required":     {`{"name":"x"}`, "owner is required"},
		"null required":        {`{"name":null,"owner":{}}`, "name is required (--name)"},
		"wrong text":           {`{"name":1,"owner":{}}`, "name must be text (--name)"},
		"text for integer":     {`{"name":"x","owner":{},"roomCount":"7"}`, "roomCount must be a whole number (--room-count)"},
		"fraction":             {`{"name":"x","owner":{},"roomCount":1.5}`, "a whole number"},
		"huge":                 {`{"name":"x","owner":{},"roomCount":1e300}`, "a whole number"},
		"fraction in exponent": {`{"name":"x","owner":{},"roomCount":1.5e0}`, "a whole number"},
		"text for number":      {`{"name":"x","owner":{},"price":"1"}`, "price must be a number"},
		"text for boolean":     {`{"name":"x","owner":{},"on":"true"}`, "on must be true or false"},
		"bad enum":             {`{"name":"x","owner":{},"kind":"gamma"}`, "kind must be one of Alpha, Beta"},
		"odd key":              {`{"name":"x","owner":{},"password=fake-secret-value":1}`, "a field with an unusual name is not a field of this body"},
		"unknown field":        {`{"name":"x","owner":{},"nmme":"fake-secret-value"}`, "is not a field of this body"},
		"secret in a value":    {`{"name":{"a":"fake-secret-value"},"owner":{}}`, "name must be text"},
	} {
		e, env := checkedEnv(t)
		got := runChecked(env, "checks", "save", "--data", c.data)
		if got.code != clierr.Usage || !strings.Contains(got.stderr, c.mentions) || len(e.body) != 0 || strings.Contains(got.stdout+got.stderr, secret) {
			t.Errorf("%s: %+v, %d sent", name, got, len(e.body))
		}
		if dry := runChecked(env, "checks", "save", "--data", c.data, "--dry-run"); dry.code != clierr.Usage || len(e.body) != 0 {
			t.Errorf("%s dry: %+v", name, dry)
		}
	}
}

// A refusal of an unknown field says that wink api sends a body as it is.
func TestCheckHintsAtWinkAPI(t *testing.T) {
	op := checkedTable()[0]
	if err := checkBody(op, []byte(`{"name":"x","owner":{},"derived":1}`)); err == nil || !strings.Contains(err.Error(), "wink api") {
		t.Errorf("%v", err)
	}
	if err := checkBody(op, []byte(`{"name":1,"owner":{}}`)); err == nil || strings.Contains(err.Error(), "wink api") {
		t.Errorf("no hint for a wrong type: %v", err)
	}
}

func TestCheckAllows(t *testing.T) {
	for name, data := range map[string]string{
		"all given":          `{"name":"x","owner":{"a":1},"roomCount":7,"price":1.5,"on":true,"kind":"Beta","tags":["a"]}`,
		"optional null":      `{"name":"x","owner":{},"roomCount":null,"price":null}`,
		"not an object":      `[1]`,
		"enum in other case": `{"name":"x","owner":{},"kind":"alpha"}`,
		"a negative integer": `{"name":"x","owner":{},"roomCount":-3}`,
		"a whole float":      `{"name":"x","owner":{},"roomCount":2.0}`,
		"a whole exponent":   `{"name":"x","owner":{},"roomCount":1e3}`,
	} {
		e, env := checkedEnv(t)
		if got := runChecked(env, "checks", "save", "--data", data); got.code != 0 || len(e.body) != 1 {
			t.Errorf("%s: %+v", name, got)
		}
	}
	_, env := checkedEnv(t)
	// An operation that is not Checked sends anything.
	if got := runChecked(env, "checks", "loose", "--data", `{"unknown":1}`); got.code != 0 {
		t.Errorf("%+v", got)
	}
	// Options and the check work together: the option gives the missing field.
	if got := runChecked(env, "checks", "save", "--data", `{"owner":{}}`, "--name", "x"); got.code != 0 {
		t.Errorf("%+v", got)
	}
}

// A required field that may be null takes a null, but must still be given.
func TestCheckRequiredNullable(t *testing.T) {
	op := checkedTable()[0]
	op.Nullable = []string{"name"}
	if err := checkBody(op, []byte(`{"name":null,"owner":{}}`)); err != nil {
		t.Errorf("a null that is allowed: %v", err)
	}
	if err := checkBody(op, []byte(`{"owner":{}}`)); err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Errorf("a missing field: %v", err)
	}
	if err := checkBody(op, []byte(`{"name":null,"owner":null}`)); err == nil || !strings.Contains(err.Error(), "owner is required") {
		t.Errorf("a null that is not allowed: %v", err)
	}
}

func TestCheckCutsTheList(t *testing.T) {
	op := checkedTable()[0]
	err := checkBody(op, []byte(`{"a":1,"b":1,"c":1,"d":1,"e":1,"f":1,"g":1,"h":1}`))
	if err == nil || !strings.Contains(err.Error(), "more") || strings.Count(err.Error(), ";") != mostFailures {
		t.Errorf("%v", err)
	}
	long := checkBody(op, []byte(`{"`+strings.Repeat("n", 100)+`":1}`))
	if long == nil || strings.Contains(long.Error(), "nnnnn") || !strings.Contains(long.Error(), "unusual name") {
		t.Errorf("a long name is not shown: %v", long)
	}
}
