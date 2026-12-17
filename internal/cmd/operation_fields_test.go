package cmd

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// fieldsTable is a made-up table with a body that has a field of each kind: save takes it as an
// optional body, put as a required one, and bare has a body of nested fields only.
func fieldsTable() []operation.Operation {
	fields := []operation.Field{
		{Name: "name", Label: "name", Kind: operation.Text},
		{Name: "roomCount", Label: "room-count", Kind: operation.Integer},
		{Name: "price", Label: "price", Kind: operation.Number},
		{Name: "on", Label: "on", Kind: operation.Boolean},
		{Name: "since", Label: "since", Kind: operation.Date},
		{Name: "at", Label: "at", Kind: operation.DateTime},
		{Name: "kind", Label: "kind", Kind: operation.Text, Values: []string{"Alpha", "Beta"}},
	}
	op := func(verb string, body operation.Body, fields []operation.Field) operation.Operation {
		return operation.Operation{Group: "bodies", Verb: verb, Method: "POST", Path: ofAccount + "/item", Short: "Does " + verb,
			Long: "Does " + verb + ".", Host: operation.API, Account: "managingEntityIdentifier", Body: body, Fields: fields,
			Required: []string{"name"}}
	}
	return []operation.Operation{op("save", operation.OptionalBody, fields), op("put", operation.RequiredBody, fields),
		op("bare", operation.RequiredBody, nil)}
}

func runFields(env map[string]string, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In = strings.NewReader("")
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, fieldsTable()), args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func fieldsEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

// sentBody is the one body the fake server saw, as an object.
func sentBody(t *testing.T, e *echo) map[string]any {
	t.Helper()
	if len(e.body) != 1 {
		t.Fatalf("%d requests", len(e.body))
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(e.body[0]), &body); err != nil {
		t.Fatalf("%q: %v", e.body[0], err)
	}
	return body
}

func TestFieldOptionsMakeTheBody(t *testing.T) {
	e, env := fieldsEnv(t)
	got := runFields(env, "bodies", "save", "--name", "Fake Inn", "--room-count", "12", "--price", "99.5", "--on=false",
		"--since", "2026-01-31", "--at", "2026-01-31T09:30:00Z", "--kind", "beta")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	body := sentBody(t, e)
	want := map[string]any{"name": "Fake Inn", "roomCount": 12.0, "price": 99.5, "on": false, "since": "2026-01-31",
		"at": "2026-01-31T09:30:00Z", "kind": "Beta"}
	if len(body) != len(want) {
		t.Errorf("%v", body)
	}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("%s is %v, want %v", k, body[k], v)
		}
	}
}

func TestFieldOptionsSendOnlyWhatIsGiven(t *testing.T) {
	e, env := fieldsEnv(t)
	if got := runFields(env, "bodies", "save", "--on"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if body := sentBody(t, e); len(body) != 1 || body["on"] != true {
		t.Errorf("%v", body)
	}
	// An empty text is a value: it can clear a field.
	e2, env2 := fieldsEnv(t)
	if got := runFields(env2, "bodies", "save", "--name", ""); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if body := sentBody(t, e2); body["name"] != "" || len(body) != 1 {
		t.Errorf("%v", body)
	}
}

func TestFieldOptionsMergeOverData(t *testing.T) {
	e, env := fieldsEnv(t)
	got := runFields(env, "bodies", "save", "--data", `{"name":"Old","nested":{"a":[1,2]},"big":12345678901234567890}`, "--name", "New <b>")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if sent := e.body[0]; sent != `{"big":12345678901234567890,"name":"New <b>","nested":{"a":[1,2]}}` {
		t.Errorf("%s", sent)
	}
}

// Without an option, --data is sent as it was written.
func TestDataAloneIsUntouched(t *testing.T) {
	e, env := fieldsEnv(t)
	const written = `{ "name" : "x",   "other":1 }`
	if got := runFields(env, "bodies", "save", "--data", written); got.code != 0 || e.body[0] != written {
		t.Errorf("%+v %q", got, e.body)
	}
}

func TestFieldOptionsRefuse(t *testing.T) {
	_, env := fieldsEnv(t)
	for name, args := range map[string][]string{
		"a list":          {"save", "--data", "[1]", "--name", "x"},
		"null":            {"save", "--data", "null", "--name", "x"},
		"text":            {"save", "--data", `"x"`, "--name", "x"},
		"broken":          {"save", "--data", "{", "--name", "x"},
		"bad enum":        {"save", "--kind", "gamma"},
		"empty enum":      {"save", "--kind", ""},
		"bad date":        {"save", "--since", "tomorrow"},
		"bad time":        {"save", "--at", "9:30"},
		"not an integer":  {"save", "--room-count", "1.5"},
		"hex integer":     {"save", "--room-count", "0x10"},
		"hex number":      {"save", "--price", "0x1p-2"},
		"signed hex":      {"save", "--room-count", "+0x1"},
		"empty integer":   {"save", "--room-count", ""},
		"not a number":    {"save", "--price", "NaN"},
		"infinite":        {"save", "--price", "Inf"},
		"nothing at all":  {"put"},
		"no secret shown": {"save", "--room-count", "fake-secret-value"},
	} {
		e2, env2 := fieldsEnv(t)
		got := runFields(env2, append([]string{"bodies"}, args...)...)
		if got.code != clierr.Usage || len(e2.body) != 0 || strings.Contains(got.stdout+got.stderr, "fake-secret-value") {
			t.Errorf("%s: %+v, %d sent", name, got, len(e2.body))
		}
	}
	// A body that is only nested fields still needs --data.
	if got := runFields(env, "bodies", "bare"); got.code != clierr.Usage || !strings.Contains(got.stderr, "required flag") {
		t.Errorf("%+v", got)
	}
	if got := runFields(env, "bodies", "put"); !strings.Contains(got.stderr, "--data") || !strings.Contains(got.stderr, "options") {
		t.Errorf("names both: %+v", got)
	}
}

// Encoding would silently replace a bad byte with U+FFFD, so nothing is sent and the option is named.
func TestFieldOptionsRefuseWhatIsNotUTF8(t *testing.T) {
	for name, tt := range map[string]struct {
		option string
		args   []string
	}{
		"text":                  {"--name", []string{"--name", "fake-secret\xffb"}},
		"cut short":             {"--name", []string{"--name", "fake-secret\xc3"}},
		"one of several":        {"--name", []string{"--on", "--name", "fake-secret\xff"}},
		"over data":             {"--name", []string{"--data", `{"name":"Old"}`, "--name", "fake-secret\xff"}},
		"enum":                  {"--kind", []string{"--kind", "Alpha\xff"}},
		"date":                  {"--since", []string{"--since", "2026-01-31\xff"}},
		"date and time":         {"--at", []string{"--at", "2026-01-31T09:30:00Z\xff"}},
		"integer":               {"--room-count", []string{"--room-count", "1\xff"}},
		"number":                {"--price", []string{"--price", "1\xff"}},
		"key of merged data":    {"--data", []string{"--data", "{\"fake-secret\xff\":1}", "--name", "x"}},
		"value of merged data":  {"--data", []string{"--data", "{\"other\":\"fake-secret\xff\"}", "--name", "x"}},
		"nested in merged data": {"--data", []string{"--data", "{\"other\":{\"fake-secret\xff\":1}}", "--name", "x"}},
	} {
		for _, dry := range []bool{false, true} {
			e, env := fieldsEnv(t)
			args := append([]string{"bodies", "save"}, tt.args...)
			if dry {
				args = append(args, "--dry-run")
			}
			got := runFields(env, args...)
			if got.code != clierr.Usage || len(e.seen) != 0 || got.stdout != "" || !strings.Contains(got.stderr, tt.option+" ") ||
				strings.Contains(got.stderr, "fake-secret") {
				t.Errorf("%s (dry run %v): %+v, %d sent", name, dry, got, len(e.seen))
			}
		}
	}
}

// Text beyond ASCII is sent as typed, and so is a replacement character that was really typed.
func TestFieldOptionsKeepUTF8(t *testing.T) {
	const typed = "Hôtel 東京 🏨 \ufffd"
	e, env := fieldsEnv(t)
	if got := runFields(env, "bodies", "save", "--name", typed); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if body := sentBody(t, e); body["name"] != typed {
		t.Errorf("%v", body)
	}
}

// An integer or number option reads plain decimals only, as the query options and the check of --data do.
func TestFieldOptionNumbersAreDecimal(t *testing.T) {
	e, env := fieldsEnv(t)
	if got := runFields(env, "bodies", "save", "--room-count", "010", "--price", "-1.5e2"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	if body := sentBody(t, e); body["roomCount"] != 10.0 || body["price"] != -150.0 {
		t.Errorf("%v", body)
	}
}

// A number is sent as it was typed, not rounded through a float.
func TestFieldOptionNumbersKeepTheirDigits(t *testing.T) {
	for typed, sent := range map[string]string{"12345678901234567890.123": "12345678901234567890.123", "1e21": "1e21", "-1.50": "-1.50", "010.5": "10.5"} {
		e, env := fieldsEnv(t)
		if got := runFields(env, "bodies", "save", "--price", typed); got.code != 0 || e.body[0] != `{"price":`+sent+`}` {
			t.Errorf("%s: %+v %q", typed, got, e.body)
		}
	}
}

func TestFieldOptionsInHelpAndDryRun(t *testing.T) {
	_, env := fieldsEnv(t)
	help := runFields(env, "bodies", "save", "--help").stdout
	for _, want := range []string{"--room-count", "field roomCount of the body", "one of Alpha, Beta", "(required)", "--price"} {
		if !strings.Contains(help, want) {
			t.Errorf("--help lacks %q:\n%s", want, help)
		}
	}
	e, env2 := fieldsEnv(t)
	got := dryRun(t, runFields(env2, "bodies", "save", "--name", "Fake Inn", "--dry-run"))
	if shown, _ := got.Body.(map[string]any); len(e.seen) != 0 || len(shown) != 1 || shown["name"] != "Fake Inn" {
		t.Errorf("%v, %d requests", got.Body, len(e.seen))
	}
}
