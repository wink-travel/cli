package cmd

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/wink-travel/cli/internal/config"
)

const refusedVariable = "WINK_ACCOUNT: the account is blank"

func TestCommandsWithoutAnAccountIgnoreTheVariable(t *testing.T) {
	// The echo server accepts the request "auth status" checks the login with.
	e := newEcho(t)
	// Everything else is answered with 200, but "account current" reads an account.
	e.answer = func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, accountJSON(hotelID, "Fake Hotel One", "fake-one"))
	}
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	for _, value := range []string{"   ", "a\x01b"} {
		for _, args := range [][]string{
			{"account", "list"},
			{"account", "current", "--account", hotelID},
			{"auth", "status"},
			{"auth", "token"},
			{"version"},
			{"commands"},
			{"api", "/api/things", "--dry-run"},
		} {
			if got := invokeWith(false, plus(env, "WINK_ACCOUNT", value), args...); got.code != 0 {
				t.Errorf("%q %v: %+v", value, args, got)
			}
		}
	}
}

func TestCommandsThatUseTheAccountRefuseTheVariable(t *testing.T) {
	a := newAccounts(t)
	env := plus(a.loggedIn(t, "    account: "+hotelID+"\n"), "WINK_ACCOUNT", "   ")
	for _, args := range [][]string{
		{"account", "current"},
		{"account", "current", "--env", "staging"},
		{"account", "get"},
		{"api", "/api/managing-entity/{account}/widget/list"},
		{"api", "/api/managing-entity/{account}/widget/list", "--dry-run"},
		{"api", "/api/managing-entity/{account}/widget/list", "-H", "Authorization: Bearer x"},
	} {
		failsWith(t, invokeWith(false, env, args...), 2, refusedVariable)
	}
	if len(a.requests) != 0 {
		t.Errorf("sent %v", a.requests)
	}
}

func TestOperationsRefuseTheVariable(t *testing.T) {
	e := newEcho(t)
	env := plus(e.loggedIn(t, "    account: "+hotelID+"\n"), "WINK_ACCOUNT", "   ")
	refusedUnsent(t, e, env, refusedVariable, "widgets", "widget", "list")
	refusedUnsent(t, e, env, refusedVariable, "widgets", "widget", "list", "--dry-run")
}

func TestALoginIgnoresTheVariable(t *testing.T) {
	in := config.Inputs{Getenv: func(name string) string {
		if name == "WINK_ACCOUNT" {
			return "   "
		}
		return ""
	}}
	if _, err := planLogin(context.Background(), config.File{}, in, nil); err != nil {
		t.Fatal(err)
	}
}
