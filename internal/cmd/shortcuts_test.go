package cmd

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/cmd/generated"
)

const accountPath = "/api/managing-entity/" + hotelID

// Every shortcut stands for an operation of the table, and its help names the command it wraps.
func TestShortcutsWrapRealOperations(t *testing.T) {
	byWords := map[string]bool{}
	for _, o := range generated.Operations() {
		byWords[o.Words()] = true
	}
	for _, s := range shortcuts {
		if !byWords[s.wraps] {
			t.Errorf("wink %s wraps %q, which is no operation", strings.Join(s.path, " "), s.wraps)
		}
	}
	streams, _, _ := testIO(false)
	root := newRootCommand(testInfo, streams, generated.Operations())
	for _, s := range shortcuts {
		command, _, err := root.Find(s.path)
		if err != nil || command.Name() != s.path[len(s.path)-1] {
			t.Errorf("wink %s is not registered: %v", strings.Join(s.path, " "), err)
			continue
		}
		if !strings.Contains(command.Long, "wink "+s.wraps) {
			t.Errorf("wink %s does not name %q in its help", strings.Join(s.path, " "), s.wraps)
		}
	}
}

// Each shortcut sends the request of the command it wraps.
func TestShortcutRequests(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		method string
		path   string
		query  string
		body   string
	}{
		{"booking list", []string{"booking", "list", "--state", "active", "--search", "ann"}, "GET", accountPath + "/extranet/booking/list", "search=ann&state=ACTIVE", ""},
		{"booking get", []string{"booking", "get", "b-1"}, "GET", accountPath + "/extranet/booking/b-1", "", ""},
		{"booking cancel", []string{"booking", "cancel", "b-1", "--yes", "--cancellation-type", "no_show", "--reason", "gone"}, "PATCH", accountPath + "/extranet/booking/b-1/cancel", "", `{"cancellationType":"NO_SHOW","reason":"gone"}`},
		{"booking resend-confirmation", []string{"booking", "resend-confirmation", "b-1"}, "PATCH", accountPath + "/extranet/booking/b-1/resend", "", "{}"},
		{"property get", []string{"property", "get"}, "GET", accountPath + "/extranet/property", "", ""},
		{"property update services", []string{"property", "update", "services", "--data", "{}"}, "PATCH", accountPath + "/extranet/property/services", "", "{}"},
		{"rate grid", []string{"rate", "grid", "--from", "2027-01-01", "--to", "2027-01-03"}, "POST", accountPath + "/extranet/master-rate/rates/dates", "", `{"endDate":"2027-01-03","startDate":"2027-01-01"}`},
		{"webhook list", []string{"webhook", "list"}, "GET", accountPath + "/webhook/list", "", ""},
		{"webhook test", []string{"webhook", "test", "w-1"}, "POST", accountPath + "/webhook/w-1/test", "", ""},
		{"webhook redeliver", []string{"webhook", "redeliver", "d-1"}, "POST", accountPath + "/webhook/delivery/d-1/redeliver", "", ""},
		{"webhook rotate-secret", []string{"webhook", "rotate-secret", "w-1", "--yes"}, "POST", accountPath + "/webhook/w-1/rotate-secret", "", ""},
		{"analytics overview", []string{"analytics", "overview"}, "GET", accountPath + "/extranet/booking/overview", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEcho(t)
			env := e.loggedIn(t, "    account: "+hotelID+"\n")
			got := invokeWith(false, env, c.args...)
			if got.code != 0 || len(e.seen) != 1 {
				t.Fatalf("%+v, %d requests", got, len(e.seen))
			}
			r := e.seen[0]
			if r.Method != c.method || r.URL.Path != c.path {
				t.Errorf("sent %s %s, want %s %s", r.Method, r.URL.Path, c.method, c.path)
			}
			if r.URL.Query().Encode() != c.query {
				t.Errorf("query %q, want %q", r.URL.Query().Encode(), c.query)
			}
			if c.body != "" && !jsonEqual(e.body[0], c.body) {
				t.Errorf("body %s, want %s", e.body[0], c.body)
			}
		})
	}
}

func jsonEqual(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return string(xa) == string(ya)
}

// A shortcut keeps the question of the command it wraps.
func TestShortcutKeepsTheConfirmation(t *testing.T) {
	for _, args := range [][]string{
		{"booking", "cancel", "b-1", "--cancellation-type", "no_show", "--reason", "gone"},
		{"webhook", "rotate-secret", "w-1"},
	} {
		e := newEcho(t)
		env := e.loggedIn(t, "    account: "+hotelID+"\n")
		got := invokeWith(false, env, args...)
		if got.code != 2 || len(e.seen) != 0 {
			t.Errorf("%v: %+v, %d sent", args, got, len(e.seen))
		}
	}
}

func TestShortcutDryRunSendsNothing(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	got := invokeWith(false, env, "booking", "cancel", "b-1", "--cancellation-type", "no_show", "--reason", "gone", "--dry-run")
	if got.code != 0 || len(e.seen) != 0 || !strings.Contains(got.stdout+got.stderr, "/extranet/booking/b-1/cancel") {
		t.Errorf("%+v, %d sent", got, len(e.seen))
	}
}

const ratesAnswer = `[
 {"year":2027,"month":1,"day":2,"guestRoomIdentifier":"room-b","ratePlanIdentifier":"plan-1","rate":120.5,"currencyCode":"USD","quantity":3,"available":true},
 {"year":2027,"month":1,"day":1,"guestRoomIdentifier":"room-b","ratePlanIdentifier":"plan-2","rate":99,"currencyCode":"USD","quantity":0,"available":false},
 {"year":2027,"month":1,"day":1,"guestRoomIdentifier":"room-a","ratePlanIdentifier":"plan-1","rate":100,"currencyCode":"USD","quantity":5,"available":true}
]`

func rateGrid(t *testing.T, extra ...string) outcome {
	t.Helper()
	e := newEcho(t)
	e.answers(200, "application/json", ratesAnswer)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	args := append([]string{"rate", "grid", "--from", "2027-01-01", "--to", "2027-01-02"}, extra...)
	return wink(t, env, args...)
}

func TestRateGridAddsADateAndSortsTheRows(t *testing.T) {
	rows := decode[[]map[string]any](t, rateGrid(t, "-o", "json"))
	var got []string
	for _, r := range rows {
		got = append(got, r["date"].(string)+" "+r["guestRoomIdentifier"].(string)+" "+r["ratePlanIdentifier"].(string))
	}
	want := []string{"2027-01-01 room-a plan-1", "2027-01-01 room-b plan-2", "2027-01-02 room-b plan-1"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("rows %v, want %v", got, want)
	}
	if rows[0]["rate"].(float64) != 100 {
		t.Errorf("the platform's fields must stay as they were: %v", rows[0])
	}
}

func TestRateGridFilters(t *testing.T) {
	rows := decode[[]map[string]any](t, rateGrid(t, "-o", "json", "--room-type", "room-b", "--rate-plan", "plan-1"))
	if len(rows) != 1 || rows[0]["day"].(float64) != 2 {
		t.Errorf("rows %v", rows)
	}
	both := decode[[]map[string]any](t, rateGrid(t, "-o", "json", "--room-type", "room-a", "--room-type", "room-b"))
	if len(both) != 3 {
		t.Errorf("a repeated --room-type keeps both rooms: %v", both)
	}
}

func TestRateGridTable(t *testing.T) {
	got := strings.ToLower(rateGrid(t, "-o", "table").stdout)
	for _, want := range []string{"date", "guestroomidentifier", "rateplanidentifier", "rate", "2027-01-01", "room-a"} {
		if !strings.Contains(got, want) {
			t.Errorf("the table lacks %q:\n%s", want, got)
		}
	}
}

func TestRateGridNeedsItsDates(t *testing.T) {
	for _, c := range []struct {
		args []string
		say  string
	}{
		{[]string{"rate", "grid"}, "required flag(s)"},
		{[]string{"rate", "grid", "--from", "2027-01-01"}, `\"to\" not set`},
		{[]string{"rate", "grid", "--from", "2027-02-01", "--to", "2027-01-01"}, "--to is before --from"},
		{[]string{"rate", "grid", "--from", "soon", "--to", "2027-01-01"}, "--from must be a date"},
	} {
		e := newEcho(t)
		env := e.loggedIn(t, "    account: "+hotelID+"\n")
		got := invokeWith(false, env, c.args...)
		if got.code != 2 || len(e.seen) != 0 || !strings.Contains(got.stderr, c.say) {
			t.Errorf("%v: %+v, %d sent", c.args, got, len(e.seen))
		}
	}
}

// What wink schema says of a shortcut is what the shortcut takes, not what the operation it wraps takes.
func TestShortcutSchemasAreTheShortcutsOwn(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	type object struct {
		Required   []string
		Properties map[string]struct{ Required []string }
	}
	grid := decode[struct{ Input object }](t, wink(t, env, "schema", "rate", "grid"))
	if _, hasBody := grid.Input.Properties["body"]; hasBody || !slices.Contains(grid.Input.Required, "flags") ||
		!slices.Equal(grid.Input.Properties["flags"].Required, []string{"from", "to"}) {
		t.Errorf("rate grid: %+v", grid.Input)
	}
	resend := decode[struct{ Input object }](t, wink(t, env, "schema", "booking", "resend-confirmation"))
	if slices.Contains(resend.Input.Required, "body") {
		t.Errorf("resend-confirmation needs no body: %+v", resend.Input)
	}
}

func TestShortcutsAreInTheCatalog(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "")
	type entry struct {
		Command       string
		AccountScoped bool
		Destructive   bool
		Description   string
	}
	found := map[string]entry{}
	for _, c := range decode[[]entry](t, wink(t, env, "commands", "--json")) {
		found[c.Command] = c
	}
	for _, s := range shortcuts {
		words := strings.Join(s.path, " ")
		c, ok := found[words]
		if !ok || c.Description != s.short {
			t.Errorf("wink commands lacks %q or describes it as %q", words, c.Description)
		}
	}
	if !found["booking cancel"].Destructive || !found["booking cancel"].AccountScoped {
		t.Errorf("booking cancel: %+v", found["booking cancel"])
	}
	if found["booking list"].Destructive {
		t.Errorf("booking list: %+v", found["booking list"])
	}
	// A tool of the MCP servers stands for one command, not for the shortcut as well.
	for words, c := range found {
		if strings.HasPrefix(words, "booking ") && c.Command != words {
			t.Errorf("%+v", c)
		}
	}
	schema := wink(t, env, "schema", "booking", "cancel").stdout
	if !strings.Contains(schema, "cancellationType") {
		t.Errorf("wink schema booking cancel: %s", schema)
	}
}
