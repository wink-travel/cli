package cmd

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Fields are what the person typed or the content of their files, so nothing in them is filled in.
func TestAPIFieldsAreNotFilledIn(t *testing.T) {
	const selected = "    account: " + hotelID + "\n"
	e := newEcho(t)
	file := fileOf(t, "Hello {account}!")
	for _, tt := range []struct {
		settings string
		args     []string
		want     string
	}{
		{selected, []string{"-X", "GET", "-f", "q={account}"}, "q=%7Baccount%7D"},
		{"", []string{"-X", "GET", "-F", "q=@" + file}, "q=Hello+%7Baccount%7D%21"},
		{"", []string{"--input", file, "-f", "q={managingEntityIdentifier}"}, "q=%7BmanagingEntityIdentifier%7D"},
	} {
		if got := sent(t, e.loggedIn(t, tt.settings), append([]string{"/api/x"}, tt.args...)...); got.Query != tt.want {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
	env := e.loggedIn(t, selected)
	if got := sent(t, env, "/api/x?of={account}", "-X", "GET", "-f", "q={account}"); got.Query != "of="+hotelID+"&q=%7Baccount%7D" {
		t.Errorf("%+v", got)
	}
	failsWith(t, callAPI(env, "/api/x", "-X", "GET", "-f", "q={account}", "--account", hotelID), 2, "--account")
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestAPIAnAnswerThatCannotBeWritten(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, tt := range []struct {
		status int
		args   []string
		code   int
		parts  []string
	}{
		{201, nil, 1, []string{"sent", "201", "no space left"}},
		{201, []string{"-i"}, 1, []string{"sent", "201", "no space left"}},
		// The platform's refusal says more than the failure to print its headers.
		{403, []string{"-i"}, 4, []string{"it failed"}},
	} {
		e.answers(tt.status, "application/problem+json", `{"title":"Fake","detail":"it failed"}`)
		streams, _, stderr := testIO(false)
		streams.Out = fullDisk{}
		streams.Getenv = func(name string) string { return env[name] }
		code := Execute(testInfo, append([]string{"api", "/api/x", "-X", "POST"}, tt.args...), streams)
		if code != tt.code {
			t.Errorf("%d %v: code %d: %s", tt.status, tt.args, code, stderr)
		}
		for _, part := range tt.parts {
			if !strings.Contains(stderr.String(), part) {
				t.Errorf("%d %v: %q does not mention %q", tt.status, tt.args, stderr, part)
			}
		}
	}
}

// An error that says what the platform answered is worth more than "may have reached".
func TestAPIAnInterruptKeepsWhatIsKnown(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.answer = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("part"))
		_ = http.NewResponseController(w).Flush()
		// Long enough for the status to have arrived.
		time.Sleep(200 * time.Millisecond)
		cancel()
		<-r.Context().Done()
	}
	got := answering(ctx, env, strings.NewReader(""), "api", "/api/x", "-X", "DELETE")
	if got.code != 1 || !strings.Contains(got.stderr, "201") {
		t.Errorf("%+v", got)
	}
}

// A write that was under way may have happened, and "cancelled" alone invites running it again.
func TestAPIInterruptedWrite(t *testing.T) {
	for _, args := range [][]string{{"-X", "DELETE"}, {"-F", "take=2", "--paginate"}} {
		e := newEcho(t)
		env := e.loggedIn(t, "")
		ctx, cancel := context.WithCancel(context.Background())
		e.answer = func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}
		got := answering(ctx, env, strings.NewReader(""), append([]string{"api", "/api/x"}, args...)...)
		if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "may have") {
			t.Errorf("%v: %+v", args, got)
		}
		cancel()
	}
}
