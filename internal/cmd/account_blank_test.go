package cmd

import "testing"

// A blank WINK_ACCOUNT stops only the commands that read it. #97 is about the rest: a stray variable
// must not make "account list", which is how the account id is found, unusable.
func TestABlankAccountVariableIsIgnored(t *testing.T) {
	e := newEcho(t)
	env := plus(e.loggedIn(t, "    account: "+hotelID+"\n"), "WINK_ACCOUNT", "   ")
	for _, args := range [][]string{
		{"account", "list"},
		{"auth", "status"},
		{"auth", "token"},
		{"version"},
		{"commands"},
		{"api", "/api/things", "--dry-run"},
	} {
		if got := invokeWith(false, env, args...); got.code != 0 {
			t.Errorf("%v: %d: %s", args, got.code, got.stderr)
		}
	}
}
