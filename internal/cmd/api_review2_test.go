package cmd

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// An unset variable in "Authorization: $TOKEN" must not turn into the profile's own login.
func TestAPIRefusesAnEmptyAuthorization(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, args := range [][]string{
		{"-H", "Authorization:"},
		{"-H", "authorization:   "},
		{"-H", "Authorization:", "-H", ownAuth},
		{"-H", ownAuth, "-H", "Authorization:"},
	} {
		failsWith(t, callAPI(env, append([]string{"/api/x", "-X", "DELETE"}, args...)...), 2, "Authorization")
	}
	if len(e.seen) != 0 {
		t.Errorf("sent %d", len(e.seen))
	}
}

func TestAPIKeepsEveryAccept(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, tt := range []struct{ args, want []string }{
		{[]string{"-H", "Accept: application/pdf", "-H", "accept: application/json"}, []string{"application/pdf", "application/json"}},
		{[]string{"-H", "Accept:", "-H", "Accept: text/csv"}, []string{"", "text/csv"}},
		{[]string{"-H", "Accept:"}, []string{apiAccept}},
	} {
		wink(t, env, append([]string{"api", "/api/x"}, tt.args...)...)
		if got := e.seen[len(e.seen)-1].Header.Values("Accept"); !slices.Equal(got, tt.want) {
			t.Errorf("%v: %q", tt.args, got)
		}
	}
}

// "No response" does not mean "not done", and a script that thinks so writes twice.
func TestAPIAnUnansweredWrite(t *testing.T) {
	slow := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	dropped := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	for _, tt := range []struct {
		answer func(http.ResponseWriter, *http.Request)
		args   []string
		warns  bool
	}{
		{slow, []string{"-X", "POST"}, true},
		{dropped, []string{"-X", "DELETE"}, true},
		{slow, []string{"-F", "take=1", "--paginate"}, true},
		{slow, []string{"-X", "GET"}, false},
		{slow, []string{"-X", "HEAD"}, false},
	} {
		// A fake each: a handler may still be running when the client has given up.
		e := newEcho(t)
		e.answer = tt.answer
		got := callAPI(e.loggedIn(t, ""), append([]string{"/api/x", "--timeout", "200ms"}, tt.args...)...)
		if got.code != 1 || strings.Contains(got.stderr, "may have") != tt.warns {
			t.Errorf("%v: %+v", tt.args, got)
		}
	}
}

// Nothing is warned of when the request certainly never left.
func TestAPIAWriteThatNeverLeft(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	newSeams(t)
	env := configDir(t, "profiles:\n  default:\n    api_host: "+closed.URL+"\n")
	for _, args := range [][]string{{"-X", "POST", "-H", ownAuth}, {"-X", "POST"}, {"-F", "take=1", "--paginate"}} {
		got := callAPI(env, append([]string{"/api/x"}, args...)...)
		if got.code == 0 || strings.Contains(got.stderr, "may have") {
			t.Errorf("%v: %+v", args, got)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := answering(ctx, env, strings.NewReader(""), "api", "/api/x", "-X", "POST", "-H", ownAuth); strings.Contains(got.stderr, "may have") {
		t.Errorf("%+v", got)
	}
}

func TestAPIAPathErrorShowsWhatWasTyped(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	for _, path := range []string{"/api/{account}/a b", "/api/{managingEntityIdentifier}/{account}/{nope}"} {
		got := callAPI(env, path)
		failsWith(t, got, 2, path)
		if strings.Contains(got.stderr, "00000000") {
			t.Errorf("%q: %q", path, got.stderr)
		}
	}
}
