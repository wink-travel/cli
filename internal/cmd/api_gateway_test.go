package cmd

import (
	"strings"
	"testing"
)

const mayHaveHappened = "may have reached the platform"

// A gateway can give up after the platform has the request, so a write answered by one may have been
// carried out. The platform's own failures (500, 503) are its answer about itself.
func TestAPIWriteAnsweredByAGatewayWarns(t *testing.T) {
	for _, status := range []int{502, 504} {
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			e := newEcho(t)
			env := e.loggedIn(t, "")
			e.answers(status, "text/plain", "Bad Gateway: internal secret detail")
			got := callAPI(env, "/api/x", "-X", method)
			if got.code != 7 || !strings.Contains(got.stderr, mayHaveHappened) || !strings.Contains(got.stderr, method) ||
				strings.Contains(got.stderr, "secret detail") || len(e.seen) != 1 {
				t.Errorf("%s %d: %+v, %d sent", method, status, got, len(e.seen))
			}
		}
	}
}

func TestAPIOnlyAGatewayFailureOfAWriteWarns(t *testing.T) {
	for _, c := range []struct {
		status int
		method string
	}{{500, "POST"}, {503, "POST"}, {500, "DELETE"}, {502, "GET"}, {504, "HEAD"}, {429, "POST"}, {404, "POST"}} {
		e := newEcho(t)
		env := e.loggedIn(t, "")
		e.answers(c.status, "text/plain", "failed")
		got := callAPI(env, "/api/x", "-X", c.method)
		if got.code == 0 || strings.Contains(got.stderr, mayHaveHappened) {
			t.Errorf("%s %d: %+v", c.method, c.status, got)
		}
	}
}

// The commands of the platform's operations say the same.
func TestOperationWriteAnsweredByAGatewayWarns(t *testing.T) {
	e, env := uploadEnv(t)
	e.answers(504, "text/plain", "Gateway Timeout")
	got := runTable(env, "widgets", "widget", "ship", "--kind", "k", "--file", sample(t, "a.txt", "x"))
	if got.code != 7 || !strings.Contains(got.stderr, mayHaveHappened) {
		t.Errorf("%+v", got)
	}
}
