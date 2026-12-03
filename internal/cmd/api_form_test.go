package cmd

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAPIFormSendsFilesAndText(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	a, b := sample(t, "a.txt", "one"), sample(t, "b.txt", "two")
	got := callAPI(env, "/api/x", "--form", "note=hello there", "--form", "files=@"+a, "--form", "files=@"+b)
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	parts := sentParts(t, e)
	want := []sentPart{{"note", "", "", "hello there"}, {"files", "a.txt", "text/plain; charset=utf-8", "one"}, {"files", "b.txt", "text/plain; charset=utf-8", "two"}}
	if len(parts) != 3 || parts[0] != want[0] || parts[1] != want[1] || parts[2] != want[2] {
		t.Errorf("%+v", parts)
	}
	// Something to send makes it a POST, as -f and -F do.
	if e.seen[0].Method != "POST" {
		t.Errorf("method %s", e.seen[0].Method)
	}
}

func TestAPIFormMethodCanBeChosen(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	if got := callAPI(env, "/api/x", "-X", "put", "--form", "f=@"+sample(t, "a.txt", "x")); got.code != 0 || e.seen[0].Method != "PUT" {
		t.Errorf("%+v", got)
	}
}

func TestAPIFormRefusals(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	good := sample(t, "a.txt", "x")
	for name, args := range map[string][]string{
		"with -f":              {"-f", "a=b", "--form", "f=@" + good},
		"with -F":              {"-F", "a=1", "--form", "f=@" + good},
		"with --input":         {"--input", good, "--form", "f=@" + good},
		"with a content type":  {"-H", "Content-Type: application/json", "--form", "f=@" + good},
		"no name":              {"--form", "=x"},
		"no equals":            {"--form", "x"},
		"stdin":                {"--form", "f=@-"},
		"no file name":         {"--form", "f=@"},
		"a missing file":       {"--form", "f=@" + filepath.Join(filepath.Dir(good), "gone.txt")},
		"a bad file after one": {"--form", "f=@" + good, "--form", "g=@" + filepath.Dir(good)},
	} {
		got := callAPI(env, append([]string{"/api/x"}, args...)...)
		if got.code != 2 || got.stdout != "" || len(e.seen) != 0 {
			t.Errorf("%s: %+v, %d sent", name, got, len(e.seen))
		}
	}
	if got := callAPI(env, "/api/x", "--form", "f=@-"); !strings.Contains(got.stderr, "file name") {
		t.Errorf("stdin: %s", got.stderr)
	}
}

func TestAPIFormDryRunShowsPartsNotContent(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	path := sample(t, "fake-secret-name.txt", "TOP-SECRET-CONTENT")
	got := callAPI(env, "/api/x", "--form", "note=PRIVATE-NOTE", "--form", "f=@"+path, "--dry-run")
	if got.code != 0 || e.total != 0 {
		t.Fatalf("%+v, %d requests", got, e.total)
	}
	if strings.Contains(got.stdout, "TOP-SECRET-CONTENT") || strings.Contains(got.stdout, filepath.Dir(path)) ||
		strings.Contains(got.stdout, "PRIVATE-NOTE") || !strings.Contains(got.stdout, "fake-secret-name.txt") || !strings.Contains(got.stdout, "multipart") {
		t.Errorf("%s", got.stdout)
	}
}

func TestAPIFormPartNameCannotForgeHeaders(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, value := range []string{"a\r\nX-Evil: 1=v", "a\r\nX-Evil: 1=@" + sample(t, "a.txt", "x")} {
		got := callAPI(env, "/api/x", "--form", value)
		if got.code != 2 || len(e.seen) != 0 || strings.Contains(got.stderr, "X-Evil") {
			t.Errorf("%+v, %d sent", got, len(e.seen))
		}
	}
}

// A read has no body: -X GET or HEAD with --form is a mistake, not a request with a form.
func TestAPIFormRefusedOnAMethodThatReads(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	good := sample(t, "a.txt", "x")
	for _, method := range []string{"GET", "head"} {
		got := callAPI(env, "/api/x", "-X", method, "--form", "f=@"+good)
		if got.code != 2 || len(e.seen) != 0 || !strings.Contains(got.stderr, "--form") {
			t.Errorf("%s: %+v, %d sent", method, got, len(e.seen))
		}
	}
}

// A part name is quoted in a message, so that it cannot write to the terminal.
func TestAPIFormMessageQuotesTheName(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	got := callAPI(env, "/api/x", "--form", "a\x1b[31mb=@")
	if got.code != 2 || strings.Contains(got.stderr, "\x1b") {
		t.Errorf("%+v", got)
	}
}
