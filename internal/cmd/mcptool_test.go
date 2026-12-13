package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/catalog"
	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/operation"
)

func toolTable() []operation.Operation {
	return []operation.Operation{{
		Group: "widgets", Resource: "part", Verb: "update", Method: "PUT", Path: "/w/{widget}/part/{part}",
		Short: "Updates a part", Body: operation.RequiredBody, Tools: []string{"part_update"},
		Flags:      []operation.Param{{Name: "widget", Label: "widget"}},
		Positional: operation.Param{Name: "part", Label: "part"},
		Query: []operation.Query{
			{Name: "mode", Label: "mode", Kind: operation.Text, Required: true},
			{Name: "force", Label: "force", Kind: operation.Boolean, Required: true},
			{Name: "size", Label: "size", Kind: operation.Integer},
		},
	}}
}

func TestExampleOfACommandShowsWhatItMustBeGiven(t *testing.T) {
	want := "wink widgets part update <part> --widget <widget> --mode <mode> --force --data @body.json"
	found, err := newCatalogView(t, toolTable()).ofTool("part_update")
	if err != nil {
		t.Fatal(err)
	}
	if got := found[0].Example; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func newCatalogView(t *testing.T, table []operation.Operation) catalogView {
	t.Helper()
	root, _ := catalogOf(t, table)
	return newCatalog(root, table)
}

func TestCommandsNamesTheCommandOfAnMCPTool(t *testing.T) {
	_, entries := catalogOf(t, toolTable())
	found := catalog.OfTool(entries, "part_update")
	if len(found) != 1 || found[0].Command != "widgets part update" {
		t.Fatalf("%+v", found)
	}
	written, err := json.Marshal(found[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), `"mcpTool":["part_update"]`) {
		t.Errorf("%s", written)
	}
}

func TestEveryMCPToolOfTheTableIsInTheCatalog(t *testing.T) {
	_, entries := catalogOf(t, generated.Operations())
	tools := 0
	for _, o := range generated.Operations() {
		for _, tool := range o.Tools {
			tools++
			if found := catalog.OfTool(entries, tool); len(found) != 1 || found[0].Command != commandWords(o) {
				t.Errorf("%s: %+v", tool, found)
			}
		}
	}
	if tools == 0 {
		t.Error("the table names no tool")
	}
}

func TestCommandsForAnMCPTool(t *testing.T) {
	got := invoke(false, "commands", "--mcp-tool", "shopping_cart_get", "--json")
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(got.stdout), &entries); err != nil || got.code != 0 || len(entries) != 1 {
		t.Fatalf("%v %+v", err, got)
	}
	if e := entries[0]; e.Method != "GET" || !strings.HasPrefix(e.Example, "wink "+e.Command+" <") {
		t.Errorf("%+v", e)
	}
	if all := invoke(false, "commands", "--json"); strings.Contains(all.stdout, `"example"`) {
		t.Error("the full list carries examples")
	}
}

// The tool was given the account or property to act on, and the example is not.
func TestCommandsForAnMCPToolSaysHowToNameTheAccount(t *testing.T) {
	scoped := invoke(false, "commands", "--mcp-tool", "managing_entity_get", "--json")
	if scoped.code != 0 || !strings.Contains(scoped.stderr, "--account <account-id>") {
		t.Errorf("%+v", scoped)
	}
	var entries []catalog.Entry
	if err := json.Unmarshal([]byte(scoped.stdout), &entries); err != nil {
		t.Errorf("the note is in the answer: %v", err)
	}
	// The second command takes its account as an argument, and refuses --account.
	for _, tool := range []string{"shopping_cart_get", "managing_entity_delete_my_account"} {
		if other := invoke(false, "commands", "--mcp-tool", tool, "--json"); other.code != 0 || other.stderr != "" {
			t.Errorf("%s: %+v", tool, other)
		}
	}
}

func TestCommandsRefusesAnMCPToolItCannotPlace(t *testing.T) {
	for _, args := range [][]string{
		{"--mcp-tool", "no_such_tool"},
		{"--mcp-tool", ""},
		{"--mcp-tool", "shopping_cart_get", "--group", "auth"},
		{"--mcp-tool", "shopping_cart_get", "--search", "cart"},
	} {
		if got := invoke(false, append([]string{"commands"}, args...)...); got.code != 2 || got.stdout != "" {
			t.Errorf("%v: %+v", args, got)
		}
	}
}
