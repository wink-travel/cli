package cmd

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/catalog"
	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/generate"
	"github.com/wink-travel/cli/internal/operation"
)

var update = flag.Bool("update", false, "rewrite the golden files of the catalog")

// commandLeaves are the paths of the commands that run something, the way a person types them.
func commandLeaves(command *cobra.Command) []string {
	var found []string
	for _, c := range command.Commands() {
		switch {
		case c.Hidden, slices.Contains([]string{"help", "completion"}, c.Name()):
		case c.HasSubCommands():
			found = append(found, commandLeaves(c)...)
		case c.Runnable():
			found = append(found, strings.TrimPrefix(c.CommandPath(), "wink "))
		}
	}
	return found
}

func catalogOf(t *testing.T, table []operation.Operation) (*cobra.Command, []catalog.Entry) {
	t.Helper()
	streams, _, _ := testIO(false)
	root := newRootCommand(testInfo, streams, table)
	return root, newCatalog(root, table).entries()
}

func TestCatalogCoversEveryCommand(t *testing.T) {
	root, entries := catalogOf(t, generated.Operations())
	want := commandLeaves(root)
	var got []string
	for _, e := range entries {
		got = append(got, e.Command)
		if e.Description == "" || e.Group != strings.Fields(e.Command)[0] {
			t.Errorf("%s: %+v", e.Command, e)
		}
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the catalog lists %d commands, wink has %d\n got: %v\nwant: %v", len(got), len(want), got, want)
	}
	for _, core := range []string{"api", "auth login", "account list", "config get", "version", "commands", "schema"} {
		if !slices.Contains(got, core) {
			t.Errorf("%s is not in the catalog", core)
		}
	}
}

func TestCatalogTellsWhatEveryOperationCalls(t *testing.T) {
	_, entries := catalogOf(t, generated.Operations())
	byCommand := map[string]catalog.Entry{}
	for _, e := range entries {
		byCommand[e.Command] = e
	}
	for _, o := range generated.Operations() {
		e, has := byCommand[commandWords(o)]
		scoped := o.Account != "" || o.PositionalIsAccount
		if !has || e.Method != o.Method || e.Path != o.Path || e.Destructive != o.Destructive || e.AccountScoped != scoped || e.Description != o.Short {
			t.Errorf("%s: %+v", o.ID, e)
		}
	}
}

func TestEverySchemaConforms(t *testing.T) {
	root, entries := catalogOf(t, generated.Operations())
	view := newCatalog(root, generated.Operations())
	for _, e := range entries {
		doc, err := view.schemaOf(strings.Fields(e.Command))
		if err != nil {
			t.Fatalf("%s: %v", e.Command, err)
		}
		if err := catalog.Conforms(doc.Input); err != nil {
			t.Errorf("%s: input: %v", e.Command, err)
		}
		if doc.Output != nil {
			if err := catalog.Conforms(doc.Output); err != nil {
				t.Errorf("%s: output: %v", e.Command, err)
			}
		}
	}
}

func fixtureTable(t *testing.T) []operation.Operation {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "generate", "testdata", "widgets.json"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := generate.Build(map[string][]byte{"widgets": body}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func assertGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path) //nolint:gosec // names come from the tests
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs: run the test with -update and read the diff\n got: %s\nwant: %s", name, got, want)
	}
}

func pretty(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

func TestCatalogOfTheFixtureSpec(t *testing.T) {
	table := fixtureTable(t)
	root, _ := catalogOf(t, table)
	view := newCatalog(root, table)
	assertGolden(t, "catalog_widgets", pretty(t, catalog.InGroup(view.entries(), "widgets")))
	docs := map[string]schemaDoc{}
	for _, o := range table {
		doc, err := view.schemaOf(strings.Fields(commandWords(o)))
		if err != nil {
			t.Fatal(err)
		}
		docs[commandWords(o)] = doc
	}
	assertGolden(t, "schema_widgets", pretty(t, docs))
}

func TestCommandsListsEveryCommandAsJSON(t *testing.T) {
	got := invoke(false, "commands", "--json")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(got.stdout), &entries); err != nil {
		t.Fatal(err, got.stdout)
	}
	if len(entries) < len(generated.Operations()) {
		t.Errorf("only %d commands", len(entries))
	}
}

func TestCommandsIsJSONWhenPiped(t *testing.T) {
	got := invoke(false, "commands")
	if got.code != 0 || !json.Valid([]byte(got.stdout)) {
		t.Errorf("%+v", got)
	}
}

func TestCommandsInOneGroup(t *testing.T) {
	got := invoke(false, "commands", "--group", "auth", "--json")
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(got.stdout), &entries); err != nil || got.code != 0 || len(entries) == 0 {
		t.Fatalf("%v %+v", err, got)
	}
	for _, e := range entries {
		if e.Group != "auth" {
			t.Errorf("%+v", e)
		}
	}
}

func TestCommandsRefusesAGroupThatIsNotOne(t *testing.T) {
	got := invoke(false, "commands", "--group", "nope")
	if got.code != 2 || !strings.Contains(parseError(t, got.stderr).Error.Detail, "extranet") {
		t.Errorf("%+v", got)
	}
}

func TestCommandsSearchFindsACommandWithoutKnowingTheTree(t *testing.T) {
	got := invoke(false, "commands", "--search", "cancel a booking", "--json")
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(got.stdout), &entries); err != nil || got.code != 0 || len(entries) == 0 {
		t.Fatalf("%v %+v", err, got)
	}
	first := entries[0]
	if !strings.Contains(first.Command, "cancel") || !strings.Contains(first.Command+first.Description, "booking") {
		t.Errorf("first is %+v", first)
	}
}

func TestCommandsCombinesGroupAndSearch(t *testing.T) {
	got := invoke(false, "commands", "--group", "auth", "--search", "log out", "--json")
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(got.stdout), &entries); err != nil || got.code != 0 {
		t.Fatalf("%v %+v", err, got)
	}
	for _, e := range entries {
		if e.Group != "auth" {
			t.Errorf("%+v", e)
		}
	}
}

func TestCommandsJSONConflictsWithAnotherFormat(t *testing.T) {
	if got := invoke(false, "commands", "--json", "-o", "yaml"); got.code != 2 {
		t.Errorf("%+v", got)
	}
}

func TestSchemaOfAnOperation(t *testing.T) {
	got := invoke(false, "schema", "extranet", "activity", "create")
	if got.code != 0 {
		t.Fatalf("%+v", got)
	}
	var doc struct {
		Command string         `json:"command"`
		Input   map[string]any `json:"input"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &doc); err != nil {
		t.Fatal(err, got.stdout)
	}
	props, _ := doc.Input["properties"].(map[string]any)
	if doc.Command != "extranet activity create" || props["body"] == nil || props["arguments"] != nil {
		t.Errorf("%s", got.stdout)
	}
}

func TestSchemaTakesTheCommandAsOneQuotedArgument(t *testing.T) {
	if got := invoke(false, "schema", "auth login"); got.code != 0 || !strings.Contains(got.stdout, `"command": "auth login"`) {
		t.Errorf("%+v", got)
	}
}

func TestSchemaOfAHandWrittenCommand(t *testing.T) {
	got := invoke(false, "schema", "api")
	if got.code != 0 || !strings.Contains(got.stdout, "method") {
		t.Errorf("%+v", got)
	}
}

func TestSchemaRefusesWhatIsNotACommand(t *testing.T) {
	for _, args := range [][]string{{"schema"}, {"schema", "nope"}, {"schema", "extranet"}, {"schema", "extranet", "activity"}} {
		got := invoke(false, args...)
		if got.code != 2 {
			t.Errorf("%v: %+v", args, got)
		}
	}
}
