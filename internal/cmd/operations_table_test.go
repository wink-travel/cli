package cmd

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/generate"
	"github.com/wink-travel/cli/internal/operation"
)

func words(o operation.Operation) []string {
	return slices.DeleteFunc([]string{o.Group, o.Resource, o.Verb}, func(w string) bool { return w == "" })
}

func leaves(command *cobra.Command) int {
	if !command.HasSubCommands() {
		return 1
	}
	count := 0
	for _, child := range command.Commands() {
		count += leaves(child)
	}
	return count
}

func TestEveryOperationHasOneCommand(t *testing.T) {
	streams, _, _ := testIO(false)
	root := NewRootCommand(testInfo, streams)
	groups := map[string]*cobra.Command{}
	table := generated.Operations()
	for _, o := range table {
		path := words(o)
		command, rest, err := root.Find(path)
		if err != nil || len(rest) > 0 || command.CommandPath() != "wink "+strings.Join(path, " ") || command.RunE == nil || command.HasSubCommands() {
			t.Errorf("%v: no command of its own (%v)", path, err)
		}
		groups[o.Group], _, _ = root.Find([]string{o.Group})
	}
	count := 0
	for _, group := range groups {
		count += leaves(group)
	}
	if count != len(table) {
		t.Errorf("%d commands for %d operations", count, len(table))
	}
}

// Deleting an account, or answering for one, never falls to the account in force.
func TestAccountMustBeNamed(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	env["WINK_ACCOUNT"] = hotelID
	for _, command := range []string{"managing-entity remove", "manager accept-invite", "manager reject-invite"} {
		got := invokeWith(false, env, append([]string{"settings"}, strings.Fields(command)...)...)
		if got.code != 2 || len(e.seen) != 0 {
			t.Errorf("%s: %+v, %d sent", command, got, len(e.seen))
		}
	}
}

// The generator keeps its own list of the names that are taken, so it must be the true one.
func TestReservedNames(t *testing.T) {
	streams, _, _ := testIO(false)
	root := newRootCommand(testInfo, streams, nil)
	commands := []string{"completion", "help"}
	for _, c := range root.Commands() {
		commands = append(commands, c.Name())
	}
	// The shortcuts are made from the operations, so they come with a table.
	for _, c := range newShortcutCommands(testInfo, &session{streams: streams}, generated.Operations()) {
		commands = append(commands, c.Name())
	}
	flags := []string{"help", "version"}
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) { flags = append(flags, f.Name) })
	for _, c := range []struct{ got, want []string }{{generate.ReservedCommands(), commands}, {generate.ReservedFlags(), flags}} {
		slices.Sort(c.want)
		if !slices.Equal(c.got, c.want) {
			t.Errorf("the generator reserves %v, wink has %v", c.got, c.want)
		}
	}
}

// What the specs say of pages, If-Match and columns is counted, so that a spec update that changes it
// shows in the diff of the table and here: update the numbers on purpose, after reading that diff.
func TestCommittedCounts(t *testing.T) {
	paged, ifMatch, columns, withFields, fields, checked, uploads, lists := 0, 0, 0, 0, 0, 0, 0, 0
	for _, o := range generated.Operations() {
		if o.Upload {
			uploads++
			if o.Part == "" || len(o.Fields) != 0 || o.Body != operation.NoBody {
				t.Errorf("%s: an upload needs a part and has no body: %+v", o.ID, o)
			}
			if o.Parts {
				lists++
			}
		} else if o.Part != "" || o.Parts {
			t.Errorf("%s: a part without an upload", o.ID)
		}
		if o.Paged {
			paged++
		}
		if o.IfMatch {
			ifMatch++
		}
		if len(o.Columns) > 0 {
			columns++
		}
		if len(o.Fields) > 0 {
			withFields++
			fields += len(o.Fields)
		}
		if o.Checked {
			checked++
		}
		for _, f := range o.Fields {
			if f.Name == "" || f.Label == "" || f.Kind == "" {
				t.Errorf("%s: %+v", o.ID, f)
			}
		}
		if sorted := slices.Sorted(slices.Values(o.Columns)); len(o.Columns) > 8 || len(slices.Compact(sorted)) != len(o.Columns) {
			t.Errorf("%s: %v", o.ID, o.Columns)
		}
	}
	t.Logf("%d pages, %d with If-Match, %d with default columns, %d with field options (%d fields), %d checked", paged, ifMatch, columns, withFields, fields, checked)
	if uploads != 10 || lists != 9 {
		t.Errorf("%d uploads (10), %d of them lists of files (9)", uploads, lists)
	}
	if paged != 43 || ifMatch != 124 || columns != 90 || withFields != 228 || fields != 1273 || checked != 282 {
		t.Errorf("%d pages (43), %d with If-Match (124), %d with columns (90), %d with field options (228), %d fields (1273), %d checked (282): "+
			"read the diff of the table and update the numbers on purpose", paged, ifMatch, columns, withFields, fields, checked)
	}
}

// requiredBody is a body made of the fields the schema requires, and of the given pairs, each written
// as name:value. A name in both is given once.
func requiredBody(o operation.Operation, extra ...string) string {
	// A list body has no fields: an empty list is what the schema takes.
	if o.BodySchema != "" {
		return "[]"
	}
	pairs := map[string]string{}
	for _, name := range o.Required {
		pairs[name] = "{}"
	}
	for _, f := range o.Fields {
		if _, needed := pairs[f.Name]; !needed {
			continue
		}
		switch {
		case len(f.Values) > 0:
			pairs[f.Name] = strconv.Quote(f.Values[0])
		case f.Kind == operation.Integer || f.Kind == operation.Number:
			pairs[f.Name] = "1"
		case f.Kind == operation.Boolean:
			pairs[f.Name] = "true"
		default:
			pairs[f.Name] = `"x"`
		}
	}
	for _, pair := range extra {
		name, value, _ := strings.Cut(pair, ":")
		pairs[name] = value
	}
	written := make([]string, 0, len(pairs))
	for _, name := range slices.Sorted(maps.Keys(pairs)) {
		written = append(written, strconv.Quote(name)+":"+pairs[name])
	}
	return "{" + strings.Join(written, ",") + "}"
}

// pageExtras are the first page of a body that is asked for by page and size, or by skip and take.
func pageExtras(o operation.Operation) []string {
	if slices.ContainsFunc(o.Fields, func(f operation.Field) bool { return f.Name == "skip" }) {
		return []string{"skip:0", "take:2"}
	}
	return []string{"page:0", "size:2"}
}

// Over the whole table: the body of the required fields alone passes the check, and an empty object fails
// it where something is required. If a real operation fails this, the generator or the check is wrong.
func TestCheckOverTheTable(t *testing.T) {
	for _, o := range generated.Operations() {
		if !o.Checked {
			continue
		}
		if err := checkBody(o, []byte(requiredBody(o))); err != nil {
			t.Errorf("%s: the required fields alone are refused: %v", o.ID, err)
		}
		if err := checkBody(o, []byte("{}")); (err != nil) != (len(o.Required) > 0) {
			t.Errorf("%s: {} gives %v with %d required", o.ID, err, len(o.Required))
		}
	}
}

// Over the whole table: the schema of every list body is read by the check, an empty list passes it and
// an object does not. If a real operation fails this, the generator or the check is wrong.
func TestListCheckOverTheTable(t *testing.T) {
	lists := 0
	for _, o := range generated.Operations() {
		if o.BodySchema == "" {
			continue
		}
		lists++
		var kind listType
		var schema listSchema
		if err := json.Unmarshal([]byte(o.BodySchema), &kind); err != nil || kind.Type != "array" {
			t.Errorf("%s: the schema of the list is not an array: %v", o.ID, err)
		}
		if err := json.Unmarshal([]byte(o.BodySchema), &schema); o.ItemsChecked && (err != nil || schema.Items == nil) {
			t.Errorf("%s: the check cannot read the items of the list: %v", o.ID, err)
		}
		if err := checkBody(o, []byte("[]")); err != nil {
			t.Errorf("%s: an empty list is refused: %v", o.ID, err)
		}
		if err := checkBody(o, []byte("{}")); err == nil {
			t.Errorf("%s: an object is taken for a list", o.ID)
		}
	}
	if lists == 0 {
		t.Error("no operation has a list body: the check covers nothing")
	}
}

// sampleValue is a value that the schema takes, as JSON: the first allowed text, or the simplest of its type.
func sampleValue(kind string, values []string) string {
	switch {
	case len(values) > 0:
		return strconv.Quote(values[0])
	case kind == "integer" || kind == "number":
		return "1"
	case kind == "boolean":
		return "true"
	case kind == "object":
		return "{}"
	case kind == "array":
		return "[]"
	}
	return `"x"`
}

// Over the whole table: an item made of what the schema of a list requires passes, and an item without one
// of those, with a field the schema does not know, or with a field of another type, does not. If a real
// operation fails this, the generated schema and the check that reads it do not agree.
func TestListItemsOverTheTable(t *testing.T) {
	checked := 0
	for _, o := range generated.Operations() {
		var schema struct {
			Items struct {
				Type       string
				Enum       []string
				Required   []string
				Properties map[string]struct {
					Type string
					Enum []string
				}
			}
		}
		if !o.ItemsChecked || json.Unmarshal([]byte(o.BodySchema), &schema) != nil {
			continue
		}
		checked++
		item := schema.Items
		if item.Type != "object" {
			if err := checkBody(o, []byte("["+sampleValue(item.Type, item.Enum)+"]")); err != nil {
				t.Errorf("%s: a plain item is refused: %v", o.ID, err)
			}
			if err := checkBody(o, []byte("[null]")); err == nil {
				t.Errorf("%s: a null item is taken", o.ID)
			}
			continue
		}
		build := func(skip, extra string) string {
			pairs := []string{}
			for _, name := range slices.Sorted(maps.Keys(item.Properties)) {
				if name != skip && (slices.Contains(item.Required, name) || extra == "all") {
					p := item.Properties[name]
					pairs = append(pairs, strconv.Quote(name)+":"+sampleValue(p.Type, p.Enum))
				}
			}
			if extra == "unknown" {
				pairs = append(pairs, `"zzUnknown":1`)
			}
			return "[{" + strings.Join(pairs, ",") + "}]"
		}
		for _, all := range []string{"", "all"} {
			if err := checkBody(o, []byte(build("", all))); err != nil {
				t.Errorf("%s: a valid item is refused: %v", o.ID, err)
			}
		}
		for _, name := range item.Required {
			if err := checkBody(o, []byte(build(name, ""))); err == nil {
				t.Errorf("%s: an item without %s is taken", o.ID, name)
			}
		}
		if err := checkBody(o, []byte(build("", "unknown"))); err == nil {
			t.Errorf("%s: an item with a field that the schema does not know is taken", o.ID)
		}
	}
	if checked == 0 {
		t.Error("no operation has items that are checked: the test covers nothing")
	}
}

// --paginate is where the answer is a page, --if-match where the operation takes the header, and
// nowhere else. A dry run of every page shows the first request and sends nothing.
func TestPaginateAndIfMatchOverTheTable(t *testing.T) {
	streams, _, _ := testIO(false)
	root := NewRootCommand(testInfo, streams)
	e := newEcho(t)
	out := e.loggedOut(t, "")
	for _, o := range generated.Operations() {
		command, _, err := root.Find(words(o))
		if err != nil {
			t.Fatal(err)
		}
		if has := command.Flags().Lookup("paginate") != nil; has != followsPages(o) {
			t.Errorf("%s: --paginate is %v, the operation can be followed: %v", o.ID, has, followsPages(o))
		}
		if o.Paged && o.Method == "GET" && followsPages(o) && !slices.ContainsFunc(o.Query, func(q operation.Query) bool { return q.Name == "page" }) {
			t.Errorf("%s offers --paginate and does not take page", o.ID)
		}
		if has := command.Flags().Lookup("if-match") != nil; has != o.IfMatch {
			t.Errorf("%s: --if-match is %v, the operation takes it: %v", o.ID, has, o.IfMatch)
		}
		if !followsPages(o) || o.Upload {
			continue
		}
		args := append(commandArgs(o, hotelID), "--paginate", "--dry-run")
		if o.Method == "POST" {
			args = append(args, "--data", requiredBody(o, pageExtras(o)...))
		}
		got := invokeWith(false, out, args...)
		if got.code != 0 || e.total != 0 || !strings.Contains(got.stdout, "--paginate") {
			t.Errorf("%s: %+v, %d requests", o.ID, got, e.total)
		}
	}
}
