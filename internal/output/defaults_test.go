package output

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

var rows = json.RawMessage(`[{"zeta":1,"id":"a","name":"n1","state":"OPEN","extra":true},{"id":"b","name":"n2","state":"SHUT"}]`)

func TestDefaultColumns(t *testing.T) {
	defaults := []string{"id", "name", "state"}
	if got, want := render(t, false, Options{Format: Table, DefaultColumns: defaults}, rows), "ID  NAME  STATE\na   n1    OPEN\nb   n2    SHUT\n"; got != want {
		t.Errorf("defaults:\n got %q\nwant %q", got, want)
	}
	// A default that no row has is left out, and the order is the defaults'.
	if got, want := render(t, false, Options{Format: Table, DefaultColumns: []string{"state", "gone", "id"}}, rows), "STATE  ID\nOPEN   a\nSHUT   b\n"; got != want {
		t.Errorf("a missing default:\n got %q\nwant %q", got, want)
	}
	// None of them in any row: the columns of today.
	if got, want := render(t, false, Options{Format: Table, DefaultColumns: []string{"gone"}}, rows), render(t, false, Options{Format: Table}, rows); got != want {
		t.Errorf("no default is there:\n got %q\nwant %q", got, want)
	}
	// What is asked for replaces the defaults, and a column that no row has is still a mistake.
	if got, want := render(t, false, Options{Columns: []string{"zeta"}, DefaultColumns: defaults}, rows), "ZETA\n1\n\n"; got != want {
		t.Errorf("--columns:\n got %q\nwant %q", got, want)
	}
	io, _ := testIO(false, nil)
	if err := Render(io, Options{Columns: []string{"nope"}, DefaultColumns: defaults}, Result{Data: rows}); clierr.CodeOf(err) != clierr.Usage || !strings.Contains(err.Error(), "unknown column") {
		t.Errorf("%v", err)
	}
}

func TestDefaultColumnsOfAnObjectAndOfText(t *testing.T) {
	object := json.RawMessage(`{"id":"a","name":"n","other":1}`)
	with, without := render(t, false, Options{Format: Table, DefaultColumns: []string{"id"}}, object), render(t, false, Options{Format: Table}, object)
	if with != without {
		t.Errorf("an object has a row for each field: %q, %q", with, without)
	}
	if got, want := render(t, false, Options{Format: Text, DefaultColumns: []string{"id"}}, rows), render(t, false, Options{Format: Text}, rows); got != want {
		t.Errorf("text has none: %q, %q", got, want)
	}
}

// Only what is asked for chooses the table: the defaults are for when one is shown.
func TestDefaultColumnsDoNotChooseTheFormat(t *testing.T) {
	o := Options{DefaultColumns: []string{"id"}}
	if err := Validate(o); err != nil {
		t.Error(err)
	}
	if format, err := Resolve(o, false, true); err != nil || format != JSON {
		t.Errorf("%v, %v", format, err)
	}
	if err := Validate(Options{Format: JSON, DefaultColumns: []string{"id"}}); err != nil {
		t.Errorf("%v", err)
	}
}
