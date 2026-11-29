package cmd

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// wink's browser is given the address with the code in it, so nobody is asked to type one.
func TestTheMessageSaysWhatTheBrowserWillDo(t *testing.T) {
	p, s := newPlatform(t), newSeams(t)
	got := login(ctxb, true, p.env(t, ""))
	want := "Opening your browser to approve the login (code BCDF-GHJK).\nIf it does not open, go to " + p.URL + "/activate and enter the code.\n"
	if !strings.Contains(got.stderr, want) || strings.Contains(got.stderr, "To log in, open") {
		t.Errorf("%q", got.stderr)
	}

	manual := "To log in, open " + p.URL + "/activate and enter the code BCDF-GHJK\n"
	for name, setUp := range map[string]func() []string{
		"--no-browser":  func() []string { return []string{"--no-browser"} },
		"empty BROWSER": func() []string { s.vars["BROWSER"] = ""; return nil },
		"a browser that will not start": func() []string {
			delete(s.vars, "BROWSER")
			openBrowser = func(string, ...string) error { return errors.New("no display") }
			return nil
		},
	} {
		saved := openBrowser
		delete(s.vars, "BROWSER")
		got := login(ctxb, true, p.env(t, ""), setUp()...)
		openBrowser = saved
		if got.code != 0 || !strings.Contains(got.stderr, manual) || strings.Contains(got.stderr, "Opening your browser") {
			t.Errorf("%s: %q", name, got.stderr)
		}
	}
}

// The name is said once on a terminal, and still said wherever the result would not show it.
func TestTheNameIsNotSaidTwice(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	got := login(ctxb, true, p.env(t, ""), "--no-browser")
	if got.stdout != "Logged in as Alice (Alice@example.test) on prod.\n" || strings.Contains(got.stderr, "Signed in as") {
		t.Errorf("%q %q", got.stdout, got.stderr)
	}
	for _, args := range [][]string{{"-o", "json"}, {"-o", "table"}, {"--jq", ".env"}, {"--columns", "env"}} {
		if got := login(ctxb, true, p.env(t, ""), append(args, "--no-browser")...); !strings.Contains(got.stderr, "Signed in as Alice") {
			t.Errorf("%v: %q", args, got.stderr)
		}
	}
	if got := login(ctxb, false, p.env(t, "")); !strings.Contains(got.stderr, "Signed in as Alice") {
		t.Errorf("piped: %q", got.stderr)
	}
	p.profileStatus = http.StatusInternalServerError
	if got := login(ctxb, true, p.env(t, ""), "--no-browser"); !strings.Contains(got.stderr, "Signed in as Alice") {
		t.Errorf("a failed check: %q", got.stderr)
	}
}
