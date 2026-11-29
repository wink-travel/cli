package output

import (
	"strings"
	"testing"
)

func TestColorEnabled(t *testing.T) {
	cases := []struct {
		name    string
		tty     bool
		noColor bool
		env     map[string]string
		want    bool
	}{
		{name: "tty", tty: true, want: true},
		{name: "piped"},
		{name: "flag beats force", tty: true, noColor: true, env: map[string]string{"CLICOLOR_FORCE": "1"}},
		{name: "NO_COLOR beats force", tty: true, env: map[string]string{"NO_COLOR": "1", "CLICOLOR_FORCE": "1"}},
		{name: "empty NO_COLOR is unset", tty: true, env: map[string]string{"NO_COLOR": ""}, want: true},
		{name: "force when piped", env: map[string]string{"CLICOLOR_FORCE": "1"}, want: true},
		{name: "force zero is off", env: map[string]string{"CLICOLOR_FORCE": "0"}},
	}
	for _, c := range cases {
		io, _ := testIO(c.tty, c.env)
		if got := colorEnabled(io, Options{NoColor: c.noColor}); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestOnlyTheTableHeaderIsColoured(t *testing.T) {
	got := render(t, true, Options{Format: Table}, listFixture)
	lines := strings.Split(got, "\n")
	if !strings.HasPrefix(lines[0], "\x1b[1m") || !strings.HasSuffix(lines[0], "\x1b[0m") {
		t.Errorf("header = %q", lines[0])
	}
	if strings.Contains(strings.Join(lines[1:], "\n"), "\x1b") {
		t.Errorf("rows are coloured: %q", got)
	}
}

func TestNoColorCodesInJSONWithForce(t *testing.T) {
	for _, f := range []Format{JSON, YAML, Text} {
		io, out := testIO(true, map[string]string{"CLICOLOR_FORCE": "1"})
		if err := Render(io, Options{Format: f}, Result{Data: listFixture}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), "\x1b") {
			t.Errorf("%s has colour: %q", f, out.String())
		}
	}
}
