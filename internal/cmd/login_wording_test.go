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

// The name is said as soon as it is known, so that nothing that goes wrong afterwards hides it, and
// the result on the same terminal does not repeat it.
func TestTheNameIsSaidOnceAndAtOnce(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	got := login(ctxb, true, p.env(t, ""), "--no-browser")
	if got.stdout != "Logged in on prod.\n" || strings.Count(got.stderr, "Signed in as Alice (Alice@example.test).") != 1 {
		t.Errorf("%q %q", got.stdout, got.stderr)
	}
	for _, tty := range []struct{ out, err bool }{{false, false}, {true, false}, {false, true}} {
		env := p.env(t, "")
		io, stdout, stderr := testIO(tty.out)
		io.ErrTTY = tty.err
		io.Getenv = func(name string) string { return env[name] }
		code := ExecuteContext(ctxb, testInfo, []string{"auth", "login", "--no-browser", "-o", "text"}, io)
		if code != 0 || stdout.String() != "Logged in as Alice (Alice@example.test) on prod.\n" || !strings.Contains(stderr.String(), "Signed in as Alice") {
			t.Errorf("%+v: %q %q", tty, stdout.String(), stderr.String())
		}
	}
}

// Whatever happens during the check, or after it, the name has been said already.
func TestTheNameIsSaidBeforeTheCheck(t *testing.T) {
	p := newPlatform(t)
	newSeams(t)
	env := p.env(t, "")
	var said string
	var stderr interface{ String() string }
	inner := p.Config.Handler
	p.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/profile" {
			said = stderr.String()
		}
		inner.ServeHTTP(w, r)
	})
	io, _, errOut := testIO(true)
	io.ErrTTY = true
	io.Getenv = func(name string) string { return env[name] }
	stderr = errOut
	if code := ExecuteContext(ctxb, testInfo, []string{"auth", "login", "--no-browser"}, io); code != 0 {
		t.Fatalf("%d %s", code, errOut.String())
	}
	if !strings.Contains(said, "Signed in as Alice") {
		t.Errorf("at the time of the check: %q", said)
	}
}
