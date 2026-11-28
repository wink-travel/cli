package output

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

var filterFixture = json.RawMessage(`[{"id":9007199254740993,"name":"one","count":1},{"id":18446744073709551616,"name":"two","count":2}]`)

func TestJQ(t *testing.T) {
	cases := []struct {
		query, want string
	}{
		{".[].id", "9007199254740993\n18446744073709551616\n"},
		{".[] | select(.count > 1) | .name", "two\n"},
		{".[0] | {name}", "{\"name\":\"one\"}\n"},
		{"env.HOME", "null\n"},
		{"$ENV.HOME", "null\n"},
		{"empty", ""},
		{"halt", ""},
	}
	t.Setenv("HOME", "/secret")
	for _, c := range cases {
		if got := render(t, false, Options{JQ: c.query}, filterFixture); got != c.want {
			t.Errorf("%s: got %q, want %q", c.query, got, c.want)
		}
	}
}

func TestJQIndentsOnATerminal(t *testing.T) {
	if got := render(t, true, Options{JQ: ".[0] | {name}"}, filterFixture); got != "{\n  \"name\": \"one\"\n}\n" {
		t.Errorf("got %q", got)
	}
}

func assertUsageError(t *testing.T, o Options, data any) {
	t.Helper()
	io, _ := testIO(false, nil)
	if err := Render(io, o, Result{Data: data}); clierr.CodeOf(err) != clierr.Usage {
		t.Errorf("%+v: err = %v, want a usage error", o, err)
	}
}

func TestBadFiltersAreUsageErrors(t *testing.T) {
	for _, o := range []Options{
		{JQ: ".["},
		{JQ: "nosuchfunction"},
		{JQ: `error("x")`},
		{JQ: "halt_error"},
		{Template: "{{"},
		{Template: "{{range .}}{{.missing}}{{end}}"},
	} {
		assertUsageError(t, o, filterFixture)
	}
}

func TestTemplate(t *testing.T) {
	got := render(t, false, Options{Template: "{{range .}}{{if eq .count 2}}{{.name}}{{end}}{{end}}"}, filterFixture)
	if got != "two" {
		t.Errorf("got %q", got)
	}
	got = render(t, false, Options{Template: "{{range .}}{{.id}};{{end}}"}, filterFixture)
	if got != "9007199254740993;18446744073709551616;" {
		t.Errorf("ids = %q", got)
	}
	got = render(t, false, Options{Template: "{{if gt .price 1.0}}{{.price}}{{end}}"}, json.RawMessage(`{"price":1.5}`))
	if got != "1.5" {
		t.Errorf("decimal = %q", got)
	}
}

func TestFiltersSanitizeOnlyOnATerminal(t *testing.T) {
	data := map[string]any{"v": "a\x1b[31mb\u202e", "n": []any{map[string]any{"v": "c\x07"}}}
	for _, o := range []Options{{JQ: ".v"}, {Template: "{{.v}}"}} {
		if got := render(t, false, o, data); got != "a\x1b[31mb\u202e"+newlineFor(o) {
			t.Errorf("%+v piped = %q", o, got)
		}
		if got := render(t, true, o, data); got != "a[31mb"+newlineFor(o) {
			t.Errorf("%+v terminal = %q", o, got)
		}
	}
	if got := render(t, true, Options{JQ: ".n[0].v"}, data); got != "c\n" {
		t.Errorf("nested = %q", got)
	}
}

func TestFiltersSanitizeKeysOnATerminal(t *testing.T) {
	data := map[string]any{"k\x1b": 1}
	if got := render(t, true, Options{JQ: "keys[]"}, data); got != "k\n" {
		t.Errorf("jq keys = %q", got)
	}
	if got := render(t, true, Options{Template: "{{range $k, $v := .}}{{$k}}{{end}}"}, data); got != "k" {
		t.Errorf("template keys = %q", got)
	}
}

// A filter can turn harmless server text into control characters, so what is printed on a terminal
// is checked too, not only what goes into the filter.
func TestFiltersCannotCreateControlCharactersOnATerminal(t *testing.T) {
	// The server string holds a backslash escape as plain text; decoding it yields ESC and CSI.
	data := map[string]any{"v": `"a\u001b[31m\u009b\u202eb"`}
	for _, o := range []Options{
		{JQ: ".v | fromjson"},
		{JQ: ".v | fromjson | [.]"},
		{Template: `{{printf "%c%s%c" 27 "x" 155}}`},
	} {
		got := render(t, true, o, data)
		if strings.ContainsAny(got, "\x1b\u009b\u202e") {
			t.Errorf("%+v: unsafe terminal output %q", o, got)
		}
	}
	if got := render(t, false, Options{JQ: ".v | fromjson"}, data); !strings.Contains(got, "\x1b") {
		t.Errorf("piped output must stay as it is: %q", got)
	}
}

func TestTerminalFilterOutputKeepsItsLayout(t *testing.T) {
	got := render(t, true, Options{Template: "a\tb\nc\n"}, nil)
	if got != "a\tb\nc\n" {
		t.Errorf("got %q", got)
	}
}

func newlineFor(o Options) string {
	if o.JQ != "" {
		return "\n"
	}
	return ""
}
