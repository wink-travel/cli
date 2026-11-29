package output

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func TestResolve(t *testing.T) {
	cases := []struct {
		name        string
		o           Options
		tty, isList bool
		want        Format
		wantErr     bool
	}{
		{name: "piped list", isList: true, want: JSON},
		{name: "piped object", want: JSON},
		{name: "tty list", tty: true, isList: true, want: Table},
		{name: "tty object", tty: true, want: Text},
		{name: "explicit wins on tty", o: Options{Format: YAML}, tty: true, want: YAML},
		{name: "explicit table piped", o: Options{Format: Table}, want: Table},
		{name: "jq alone", o: Options{JQ: "."}, tty: true, isList: true, want: JSON},
		{name: "jq with json", o: Options{JQ: ".", Format: JSON}, want: JSON},
		{name: "jq with table", o: Options{JQ: ".", Format: Table}, wantErr: true},
		{name: "jq with text", o: Options{JQ: ".", Format: Text}, wantErr: true},
		{name: "template alone", o: Options{Template: "x"}, tty: true, want: JSON},
		{name: "template with format", o: Options{Template: "x", Format: JSON}, wantErr: true},
		{name: "columns imply table", o: Options{Columns: []string{"id"}}, want: Table},
		{name: "columns with table", o: Options{Columns: []string{"id"}, Format: Table}, want: Table},
		{name: "columns with json", o: Options{Columns: []string{"id"}, Format: JSON}, wantErr: true},
		{name: "jq with template", o: Options{JQ: ".", Template: "x"}, wantErr: true},
		{name: "jq with columns", o: Options{JQ: ".", Columns: []string{"id"}}, wantErr: true},
		{name: "template with columns", o: Options{Template: "x", Columns: []string{"id"}}, wantErr: true},
		{name: "unknown format", o: Options{Format: "xml"}, wantErr: true},
	}
	for _, c := range cases {
		got, err := Resolve(c.o, c.tty, c.isList)
		if c.wantErr {
			if clierr.CodeOf(err) != clierr.Usage {
				t.Errorf("%s: err = %v, want a usage error", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestUnknownFormatListsValidValues(t *testing.T) {
	_, err := Resolve(Options{Format: "xml"}, false, false)
	if err == nil || !strings.Contains(err.Error(), "json, yaml, table, text") {
		t.Errorf("err = %v", err)
	}
}

func TestRenderRejectsUnencodableData(t *testing.T) {
	io, _ := testIO(false, nil)
	if err := Render(io, Options{}, Result{Data: func() {}}); err == nil {
		t.Error("expected an error")
	}
}
