package cmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/wink-travel/cli/internal/clierr"
)

// runTableWith runs a command of the made-up table with standard input, as a person at a terminal
// (tty) or not.
func runTableWith(env map[string]string, input string, tty bool, args ...string) outcome {
	streams, stdout, stderr := testIO(false)
	streams.In, streams.InTTY, streams.ErrTTY = strings.NewReader(input), tty, tty
	streams.Getenv = func(name string) string { return env[name] }
	root := newRootCommand(testInfo, streams, widgetTable())
	code := execute(context.Background(), root, args, streams)
	return outcome{code, stdout.String(), stderr.String()}
}

func dataEnv(t *testing.T) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	return e, e.loggedIn(t, "    account: "+hotelID+"\n")
}

func TestDataSources(t *testing.T) {
	_, env := dataEnv(t)
	// Sent as given: nothing is reformatted, whatever the whitespace, and a list is a body too.
	for _, body := range []string{"{\n  \"a\" : 1\n}\n", "[1,2]", " {} ", `"text"`, "null", "42"} {
		file := fileOf(t, body)
		want := sent(t, env, "/api/echo", "-X", "POST", "--input", file)
		for name, got := range map[string]outcome{
			"inline": runTableWith(env, "", false, "widgets", "echo", "--data", body),
			"file":   runTableWith(env, "", false, "widgets", "echo", "--data", "@"+file),
			"stdin":  runTableWith(env, body, false, "widgets", "echo", "--data", "-"),
		} {
			if got.code != 0 {
				t.Errorf("%s %q: %+v", name, body, got)
				continue
			}
			if sentOut := decode[echoed](t, got); sentOut != want || sentOut.Body != body || sentOut.Type != "application/json" {
				t.Errorf("%s %q: %+v, wink api sends %+v", name, body, sentOut, want)
			}
		}
	}
}

func TestDataRefuses(t *testing.T) {
	e, env := dataEnv(t)
	dir := t.TempDir()
	empty := fileOf(t, "")
	for _, c := range []struct {
		data, input string
		mention     string
	}{
		{"", "", "--data is empty"},
		{"@", "", "file name"},
		{"@-", "", "--data -"},
		{"@" + filepath.Join(dir, "missing"), "", "no such file"},
		{"@" + dir, "", "cannot be read"},
		{"@" + empty, "", "--data is empty"},
		{"-", "", "--data is empty"},
		{"-", " \n", "--data is empty"},
		{"{", "", "not valid JSON"},
		{`{"token":"` + fakeSecret + `"`, "", "not valid JSON"},
		{"{} {}", "", "not valid JSON"},
		{"{} " + fakeSecret, "", "not valid JSON"},
		{"\xef\xbb\xbf{}", "", "not valid JSON"},
		{"-", "{} " + fakeSecret, "not valid JSON"},
		{"@" + fileOf(t, "{"+fakeSecret), "", "valid JSON"},
	} {
		e.seen = nil
		got := runTableWith(env, c.input, false, "widgets", "echo", "--data", c.data)
		if got.code != clierr.Usage || len(e.seen) != 0 || !strings.Contains(got.stderr, c.mention) || strings.Contains(got.stderr, fakeSecret) {
			t.Errorf("%q: %+v, %d sent; want exit 2 mentioning %q and not the text", c.data, got, len(e.seen), c.mention)
		}
	}
}

func TestDataRequired(t *testing.T) {
	e, env := dataEnv(t)
	refusedUnsent(t, e, env, "data", "widgets", "echo")
	// An optional body that is not given is not sent, and no content type goes with it.
	if got := ran(t, env, "widgets", "maybe"); got.Body != "" || got.Type != "" {
		t.Errorf("%+v", got)
	}
	if got := ran(t, env, "widgets", "maybe", "--data", "{}"); got.Body != "{}" || got.Type != "application/json" {
		t.Errorf("%+v", got)
	}
	// A command without a body has no --data.
	e.seen = nil
	refusedUnsent(t, e, env, "unknown flag", "widgets", "ping", "--data", "{}")
	refusedUnsent(t, e, env, "unknown flag", "widgets", "widget", "upload", "--data", "{}")
}

// Nobody can be asked anything on standard input that has been read.
func TestDataStdinNeverAsks(t *testing.T) {
	a := newAccounts(t)
	env := a.loggedIn(t, "")
	two := []string{"--account", "fake twin"}
	// The account is ambiguous: on a terminal a person is asked, unless the body took the input.
	asked := runTableWith(env, "2\n", true, append([]string{"widgets", "widget", "create", "--data", "{}"}, two...)...)
	if strings.Contains(asked.stderr, "accounts are") || !strings.Contains(asked.stderr, "Which account?") {
		t.Errorf("a person should be asked: %+v", asked)
	}
	for name, args := range map[string][]string{
		"generated": {"widgets", "widget", "create", "--data", "-"},
		"wink api":  {"api", "/api/{account}/x", "-X", "POST", "--input", "-"},
	} {
		got := runTableWith(env, "{}", true, append(args, two...)...)
		if got.code != clierr.Usage || !strings.Contains(got.stderr, "give the id") || strings.Contains(got.stderr, "Which account?") {
			t.Errorf("%s: %+v", name, got)
		}
	}
	// The id needs no asking.
	if got := runTableWith(env, "{}", true, "widgets", "widget", "create", "--data", "-", "--account", twinID); strings.Contains(got.stderr, "give the id") {
		t.Errorf("%+v", got)
	}
}

// Standard input that cannot be read is not a file that cannot be read.
func TestDataStdinFails(t *testing.T) {
	_, env := dataEnv(t)
	streams, stdout, stderr := testIO(false)
	streams.In = iotest.ErrReader(errors.New("pipe broke"))
	streams.Getenv = func(name string) string { return env[name] }
	code := execute(context.Background(), newRootCommand(testInfo, streams, widgetTable()), []string{"widgets", "echo", "--data", "-"}, streams)
	if code != 2 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "standard input cannot be read") || strings.Contains(stderr.String(), "file") {
		t.Errorf("%d: %s", code, stderr.String())
	}
}

func TestUploadsStillRefuse(t *testing.T) {
	e, env := dataEnv(t)
	refusedUnsent(t, e, env, "an upload", "widgets", "widget", "upload", "w1")
}

func TestDataFileNotQuoted(t *testing.T) {
	_, env := dataEnv(t)
	dir := filepath.Join(t.TempDir(), fakeSecret)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := runTableWith(env, "", false, "widgets", "echo", "--data", "@"+dir); strings.Contains(got.stderr, fakeSecret) {
		t.Errorf("the path was quoted: %+v", got)
	}
}
