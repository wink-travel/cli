package cmd

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/cmd/generated"
)

// confirmEnv is a logged-in profile with an account, against the fake that counts what it is sent.
func confirmEnv(t *testing.T, variables map[string]string) (*echo, map[string]string) {
	t.Helper()
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	for name, value := range variables {
		env[name] = value
	}
	return e, env
}

func TestConfirmMatrix(t *testing.T) {
	remove := []string{"widgets", "widget", "remove", "w1"}
	for name, c := range map[string]struct {
		input     string
		tty       bool
		variable  *string
		extra     []string
		code      int
		sent      int
		mentioned string
	}{
		"y":                        {"y\n", true, nil, nil, 0, 1, ""},
		"YES":                      {"YES\n", true, nil, nil, 0, 1, ""},
		"n":                        {"n\n", true, nil, nil, 1, 0, "Cancelled"},
		"empty line":               {"\n", true, nil, nil, 1, 0, "Cancelled"},
		"end of input":             {"", true, nil, nil, 1, 0, "Cancelled"},
		"yess":                     {"yess\n", true, nil, nil, 1, 0, ""},
		"no terminal":              {"", false, nil, nil, 2, 0, "--yes"},
		"no terminal, a yes typed": {"y\n", false, nil, nil, 2, 0, "WINK_ASSUME_YES"},
		"--yes":                    {"", false, nil, []string{"--yes"}, 0, 1, ""},
		"true":                     {"", false, ptr("true"), nil, 0, 1, ""},
		"1":                        {"", false, ptr("1"), nil, 0, 1, ""},
		"false":                    {"", false, ptr("false"), nil, 2, 0, "--yes"},
		"0":                        {"", false, ptr("0"), nil, 2, 0, "--yes"},
		"empty variable":           {"", false, ptr(""), nil, 2, 0, "--yes"},
		"garbage":                  {"", false, ptr("maybe"), nil, 2, 0, "WINK_ASSUME_YES"},
		"garbage with a y typed":   {"y\n", true, ptr("maybe"), nil, 2, 0, "WINK_ASSUME_YES"},
		"garbage with --yes":       {"", false, ptr("maybe"), []string{"--yes"}, 2, 0, "WINK_ASSUME_YES"},
	} {
		variables := map[string]string{}
		if c.variable != nil {
			variables["WINK_ASSUME_YES"] = *c.variable
		}
		e, env := confirmEnv(t, variables)
		got := runTableWith(env, c.input, c.tty, append(append([]string{}, remove...), c.extra...)...)
		if got.code != c.code || e.total != c.sent || !strings.Contains(got.stderr, c.mentioned) {
			t.Errorf("%s: %+v, %d requests; want exit %d, %d requests, mentioning %q", name, got, e.total, c.code, c.sent, c.mentioned)
		}
	}
}

// Neither a bad variable nor a missing terminal needs the account: they are found before it is looked
// up, so that nothing at all is asked of the platform.
func TestConfirmBeforeTheLookup(t *testing.T) {
	for name, c := range map[string]struct {
		variables map[string]string
		mentions  string
	}{
		"garbage":     {map[string]string{"WINK_ASSUME_YES": "maybe"}, "WINK_ASSUME_YES"},
		"no terminal": {nil, "--yes"},
	} {
		e, env := confirmEnv(t, c.variables)
		testKeyring.onGet = func() { t.Errorf("%s: the key of the login was read", name) }
		got := runTableWith(env, "", false, "widgets", "widget", "remove", "w1", "--account", "fake-one")
		testKeyring.onGet = nil
		if got.code != clierr.Usage || e.total != 0 || !strings.Contains(got.stderr, c.mentions) {
			t.Errorf("%s: %+v, %d requests", name, got, e.total)
		}
	}
}

// Standard input that holds the body leaves nobody to ask: that is no yes, whatever the terminal.
func TestConfirmWhenStdinIsTheBody(t *testing.T) {
	e, env := confirmEnv(t, nil)
	got := runTableWith(env, "{}", true, "widgets", "widget", "replace-all", "--data", "-")
	if got.code != clierr.Usage || e.total != 0 || !strings.Contains(got.stderr, "--yes") {
		t.Errorf("%+v, %d requests", got, e.total)
	}
	if yes := runTableWith(env, "{}", true, "widgets", "widget", "replace-all", "--data", "-", "--yes"); yes.code != 0 || e.total != 1 {
		t.Errorf("%+v, %d requests", yes, e.total)
	}
	// With the body given another way, a person can be asked.
	if asked := runTableWith(env, "y\n", true, "widgets", "widget", "replace-all", "--data", "{}"); asked.code != 0 || e.total != 2 {
		t.Errorf("%+v, %d requests", asked, e.total)
	}
}

func TestConfirmPrompt(t *testing.T) {
	e, env := confirmEnv(t, nil)
	got := runTableWith(env, "y\n", true, "widgets", "widget", "remove", "w1")
	for _, part := range []string{"widgets widget remove", "DELETE", "/api/managing-entity/" + hotelID + "/widget/w1", hotelID, "[y/N]"} {
		if got.code != 0 || !strings.Contains(got.stderr, part) {
			t.Errorf("the prompt does not show %q: %+v", part, got)
		}
	}
	if strings.Contains(got.stdout, "[y/N]") || e.total != 1 {
		t.Errorf("the prompt went to standard output, or nothing was sent: %+v", got)
	}
	named := runTableWith(env, "n\n", true, "widgets", "widget", "remove", "w1", "--account", "fake-one")
	if !strings.Contains(named.stderr, hotelID) || !strings.Contains(named.stderr, "fake-one") {
		t.Errorf("a name and the id it resolved to are both shown: %+v", named)
	}
}

// What does not ask: a command that is not destructive, wink api, and a dry run, which does not even
// read the variable.
func TestNoAskingElsewhere(t *testing.T) {
	e, env := confirmEnv(t, map[string]string{"WINK_ASSUME_YES": "maybe"})
	for name, got := range map[string]outcome{
		"not destructive": runTableWith(env, "", false, "widgets", "widget", "update", "w1"),
		"wink api":        invokeWith(false, env, "api", "/api/managing-entity/{account}/x", "-X", "DELETE"),
		"a dry run":       runTableWith(env, "", false, "widgets", "widget", "remove", "w1", "--dry-run"),
		"a dry run, api":  invokeWith(false, env, "api", "/api/x", "-X", "DELETE", "--dry-run"),
	} {
		if got.code != 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if e.total != 2 {
		t.Errorf("%d requests, want the two that are sent", e.total)
	}
}

func TestTranscriptLine(t *testing.T) {
	e, env := confirmEnv(t, nil)
	got := runTableWith(env, "", false, "widgets", "widget", "update", "w1")
	line := "PATCH /api/managing-entity/" + hotelID + "/widget/w1 answered 200"
	if got.code != 0 || !strings.Contains(got.stderr, line) || !strings.Contains(got.stderr, hotelID) {
		t.Errorf("%+v", got)
	}
	// Standard output holds the answer and nothing else.
	if strings.Contains(got.stdout, "answered") {
		t.Errorf("the line is on standard output: %s", got.stdout)
	}
	// A search that is a POST gets the same neutral line.
	if find := runTableWith(env, "", false, "widgets", "widget", "find"); !strings.Contains(find.stderr, "POST") || !strings.Contains(find.stderr, "answered 200") {
		t.Errorf("%+v", find)
	}
	for name, got := range map[string]outcome{
		"a read":    runTableWith(env, "", false, "widgets", "widget", "list"),
		"wink api":  invokeWith(false, env, "api", "/api/x", "-X", "PATCH"),
		"a dry run": runTableWith(env, "", false, "widgets", "widget", "update", "w1", "--dry-run"),
	} {
		if got.code != 0 || strings.Contains(got.stderr, "answered") {
			t.Errorf("%s: %+v", name, got)
		}
	}
	e.answers(404, "application/problem+json", `{"title":"Nothing there"}`)
	if failed := runTableWith(env, "", false, "widgets", "widget", "update", "w1"); failed.code == 0 || strings.Contains(failed.stderr, "answered") {
		t.Errorf("an error is no line: %+v", failed)
	}
}

// Over the platform's whole table, with no terminal and no yes.
func TestConfirmTable(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	asking := 0
	for _, o := range generated.Operations() {
		if o.Path == "/api/managing-entity/list" {
			continue
		}
		before := len(e.seen)
		got := invokeWith(false, env, append(commandArgs(o, hotelID), uploadArgs(t, o)...)...)
		sent := len(e.seen) - before
		switch {
		case o.Destructive && (got.code != clierr.Usage || sent != 0):
			t.Errorf("%s %s asked nothing: %+v, %d sent", o.Group, o.ID, got, sent)
		case !o.Destructive && (got.code != 0 || sent != 1):
			t.Errorf("%s %s: %+v, %d sent", o.Group, o.ID, got, sent)
		}
		if o.Destructive {
			asking++
		}
	}
	if asking < 50 {
		t.Errorf("only %d commands ask", asking)
	}
}

// A change that was made leaves its line even when the answer cannot be shown.
func TestTranscriptWhenTheAnswerCannotBeShown(t *testing.T) {
	e, env := confirmEnv(t, nil)
	got := runTableWith(env, "", false, "widgets", "widget", "update", "w1", "--jq", "error(\"nope\")")
	if got.code == 0 || e.total != 1 || !strings.Contains(got.stderr, "PATCH /api/managing-entity/"+hotelID+"/widget/w1 answered 200") {
		t.Errorf("%+v, %d requests", got, e.total)
	}
}

// The prompt does not show the body: it says where to see it.
func TestConfirmPromptPointsToDryRun(t *testing.T) {
	_, env := confirmEnv(t, nil)
	got := runTableWith(env, "n\n", true, "widgets", "widget", "remove", "w1")
	if !strings.Contains(got.stderr, "--dry-run") {
		t.Errorf("%+v", got)
	}
}

func ptr(s string) *string { return &s }
