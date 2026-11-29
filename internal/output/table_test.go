package output

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestRenderGoldenHuman(t *testing.T) { goldenFormats(t, Table, Text) }

func TestColumns(t *testing.T) {
	mixed := json.RawMessage(`[{"zeta":1,"name":"n1","owner":{"a":1}},{"id":2,"alpha":[1],"zeta":"z"}]`)

	got := render(t, false, Options{Format: Table}, mixed)
	if want := "ID  NAME  ZETA\n    n1    1\n2         z\n"; got != want {
		t.Errorf("union of scalar fields:\n got %q\nwant %q", got, want)
	}

	got = render(t, false, Options{Columns: []string{"owner", "name"}}, mixed)
	if want := "OWNER    NAME\n{\"a\":1}  n1\n         \n"; got != want {
		t.Errorf("requested order and nested:\n got %q\nwant %q", got, want)
	}

	io, _ := testIO(false, nil)
	err := Render(io, Options{Columns: []string{"nope"}}, Result{Data: mixed})
	if clierr.CodeOf(err) != clierr.Usage || !strings.Contains(err.Error(), "id, name, alpha, owner, zeta") {
		t.Errorf("unknown column: %v", err)
	}

	for _, f := range []Format{Table, Text} {
		if got := render(t, false, Options{Format: f}, []int{}); got != "" {
			t.Errorf("empty %s list = %q", f, got)
		}
	}
	if got := render(t, false, Options{Columns: []string{"id"}}, []int{}); got != "" {
		t.Errorf("empty list with columns = %q", got)
	}
}

func TestDataWithOnlyNestedFieldsIsStillShown(t *testing.T) {
	data := json.RawMessage(`[{"a":[1]},{"a":[2],"b":{}}]`)
	if got := render(t, false, Options{Format: Table}, data); got != "A    B\n[1]  \n[2]  {}\n" {
		t.Errorf("table = %q", got)
	}
	if got := render(t, false, Options{Format: Text}, data); got != "[1]\t\n[2]\t{}\n" {
		t.Errorf("text = %q", got)
	}
	for _, f := range []Format{Table, Text} {
		if got := render(t, true, Options{Format: f}, json.RawMessage(`[{},{}]`)); got != "" {
			t.Errorf("%s of empty objects = %q", f, got)
		}
	}
}

func TestMixedAndScalarLists(t *testing.T) {
	got := render(t, false, Options{Format: Table}, json.RawMessage(`[1,{"a":2},null,"x"]`))
	if want := "VALUE\n1\n{\"a\":2}\n\nx\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	io, _ := testIO(false, nil)
	err := Render(io, Options{Columns: []string{"a"}}, Result{Data: []int{1}})
	if clierr.CodeOf(err) != clierr.Usage {
		t.Errorf("columns on scalars: %v", err)
	}
}

func TestObjectColumnsAndScalars(t *testing.T) {
	got := render(t, false, Options{Columns: []string{"name", "id"}}, objectFixture)
	if want := "KEY   VALUE\nname  Hotel Example\nid    9007199254740993\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, f := range []Format{Table, Text} {
		if got := render(t, false, Options{Format: f}, 42); got != "42\n" {
			t.Errorf("%s scalar = %q", f, got)
		}
	}
}

func TestLineIsTheTextForm(t *testing.T) {
	io, out := testIO(true, nil)
	if err := Render(io, Options{}, Result{Data: objectFixture, Line: "one line"}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "one line\n" {
		t.Errorf("got %q", out.String())
	}
}

func TestSanitize(t *testing.T) {
	if got := Sanitize("a\x1b[31mb\nc\u202e\td\r\u2066"); got != "a[31mb c d" {
		t.Errorf("got %q", got)
	}
}

func TestServerStringsAreSanitizedForPeople(t *testing.T) {
	evil := []map[string]any{{"na\x1bme": "a\x1b]0;t\x07\nb", "n": []string{"\u202e"}}}
	for _, o := range []Options{{Format: Table}, {Format: Text}, {Columns: []string{"n"}}} {
		got := render(t, true, o, evil)
		if strings.ContainsAny(strings.ReplaceAll(strings.ReplaceAll(got, "\x1b[1m", ""), "\x1b[0m", ""), "\x1b\x07\u202e") {
			t.Errorf("%+v: unsafe output %q", o, got)
		}
	}
}
