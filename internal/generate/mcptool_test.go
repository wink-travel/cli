package generate

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/specs"
)

func TestBuildTakesTheMCPToolsOfAnOperation(t *testing.T) {
	got, err := Build(map[string][]byte{"widgets": doc(`"/w": {"get": {"operationId": "show-widgets", "tags": ["Widget"],
		"x-wink-mcp-tool": ["widget_search", "widget_list"]}}`)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"widget_list", "widget_search"}; !slices.Equal(got[0].Tools, want) {
		t.Errorf("tools %v, want %v", got[0].Tools, want)
	}
}

func TestBuildTakesAToolNamedTwiceOnce(t *testing.T) {
	got, err := Build(map[string][]byte{"widgets": doc(`"/w": {"get": {"operationId": "show-widgets", "tags": ["Widget"],
		"x-wink-mcp-tool": ["widget_list", "widget_list"]}}`)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"widget_list"}; !slices.Equal(got[0].Tools, want) {
		t.Errorf("tools %v, want %v", got[0].Tools, want)
	}
}

func TestBuildRefusesAToolOfTwoOperations(t *testing.T) {
	_, err := Build(map[string][]byte{"widgets": doc(`
		"/w": {"get": {"operationId": "show-widgets", "tags": ["Widget"], "x-wink-mcp-tool": ["widget_list"]}},
		"/g": {"get": {"operationId": "show-gadgets", "tags": ["Gadget"], "x-wink-mcp-tool": ["widget_list"]}}`)}, nil)
	if err == nil || !strings.Contains(err.Error(), "widget_list") {
		t.Errorf("%v", err)
	}
}

// Read from the specs without the generator's reader, so that a tool it drops is noticed.
func TestEveryMCPToolOfTheSpecsHasItsCommand(t *testing.T) {
	var want, got []string
	for _, group := range specs.Groups {
		body, err := os.ReadFile(filepath.Join("..", "..", "specs", group+".json")) //nolint:gosec // The committed specs.
		if err != nil {
			t.Fatal(err)
		}
		var spec struct {
			Paths map[string]map[string]json.RawMessage
		}
		if err := json.Unmarshal(body, &spec); err != nil {
			t.Fatal(err)
		}
		for path, item := range spec.Paths {
			for method, raw := range item {
				var o struct {
					Tools []string `json:"x-wink-mcp-tool"`
				}
				if !slices.Contains(methods, method) {
					continue
				}
				if err := json.Unmarshal(raw, &o); err != nil {
					t.Fatal(err)
				}
				for _, tool := range o.Tools {
					want = append(want, tool+" "+strings.ToUpper(method)+" "+path)
				}
			}
		}
	}
	files, err := Operations("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range files {
		for _, tool := range o.Tools {
			got = append(got, tool+" "+o.Method+" "+o.Path)
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("the specs name %d tools, the commands %d", len(want), len(got))
	}
}

func TestMigrationTable(t *testing.T) {
	table, err := Migration([]operation.Operation{
		{Group: "widgets", Verb: "list", Tools: []string{"widget_search", "widget_list"}},
		{Group: "widgets", Resource: "part", Verb: "show", Tools: []string{"part_get"}},
		{Group: "widgets", Verb: "create"},
	}, []string{"ping", "gadget_book"})
	if err != nil {
		t.Fatal(err)
	}
	got := string(table)
	want := "| `part_get` | `wink widgets part show` |\n" +
		"| `widget_list` | `wink widgets list` |\n" +
		"| `widget_search` | `wink widgets list` |\n\n## Tools without a command\n"
	if !strings.Contains(got, want) || !strings.HasSuffix(got, "- `gadget_book`\n- `ping`\n") || strings.Contains(got, "create") {
		t.Errorf("%s", got)
	}
}

func TestMigrationRefusesAWrongListOfToolsWithoutACommand(t *testing.T) {
	operations := []operation.Operation{{Group: "widgets", Verb: "list", Tools: []string{"widget_list"}}}
	for name, unmapped := range map[string][]string{
		"widget_list": {"widget_list"},
		"ping":        {"ping", "ping"},
	} {
		if _, err := Migration(operations, unmapped); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%v: %v", unmapped, err)
		}
	}
}

// The table of docs/ is what the specs give, as the Go table is.
func TestCommittedMigrationTable(t *testing.T) {
	operations, err := Operations("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	unmapped, err := Unmapped()
	if err != nil {
		t.Fatal(err)
	}
	want, err := Migration(operations, unmapped)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../docs/mcp-migration.md")
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("run \"make generate\": %v", err)
	}
}
