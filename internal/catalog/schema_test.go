package catalog

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func sampleInput() Input {
	return Input{
		Command:     "widgets widget create",
		Description: "Creates a widget",
		Arguments:   []Argument{{Name: "widget", Required: true}},
		Flags: []Flag{
			{Name: "size", Description: "how big", Kind: operation.Integer, Required: true},
			{Name: "mode", Description: "how", Kind: operation.Text, Values: []string{"A", "B"}},
			{Name: "tag", Description: "tags", Kind: operation.List},
			{Name: "since", Description: "from", Kind: operation.Date},
		},
		Body: &Body{
			Fields:   []operation.Field{{Name: "name", Kind: operation.Text}, {Name: "price", Kind: operation.Number}},
			Others:   []string{"address", "owner"},
			Shapes:   []operation.Shape{{Name: "owner", Schema: `{"properties":{"id":{"type":"string"}},"required":["id"],"type":"object"}`}},
			Required: []string{"name"},
			Closed:   true,
			Must:     true,
		},
	}
}

func TestInputSchemaDescribesArgumentsFlagsAndBody(t *testing.T) {
	schema := InputSchema(sampleInput())
	if err := Conforms(schema); err != nil {
		t.Fatal(err)
	}
	got := asJSON(t, schema)
	for _, want := range []string{
		`"$schema":"https://json-schema.org/draft/2020-12/schema"`,
		`"title":"wink widgets widget create"`,
		`"arguments":{"additionalProperties":false,"properties":{"widget":{"type":"string"}},"required":["widget"],"type":"object"}`,
		`"size":{"description":"how big","type":"integer"}`,
		`"mode":{"description":"how","enum":["A","B"],"type":"string"}`,
		`"tag":{"description":"tags","items":{"type":"string"},"type":"array"}`,
		`"since":{"description":"from","format":"date","type":"string"}`,
		`"price":{"type":"number"}`,
		`"address":{}`,
		`"owner":{"properties":{"id":{"type":"string"}},"required":["id"],"type":"object"}`,
		`"required":["arguments","flags","body"]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestAVariadicArgumentIsAList(t *testing.T) {
	got := asJSON(t, InputSchema(Input{Command: "schema", Arguments: []Argument{{Name: "command", Required: true, Many: true}}}))
	if !strings.Contains(got, `"command":{"items":{"type":"string"},"type":"array"}`) {
		t.Errorf("got %s", got)
	}
}

func TestInputSchemaWithNothingToGiveHasNoParts(t *testing.T) {
	schema := InputSchema(Input{Command: "version", Description: "Prints the version"})
	got := asJSON(t, schema)
	if err := Conforms(schema); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "required") || strings.Contains(got, "arguments") || strings.Contains(got, "body") {
		t.Errorf("got %s", got)
	}
}

func TestAnOptionalBodyIsNotRequired(t *testing.T) {
	in := sampleInput()
	in.Body.Must = false
	in.Arguments = nil
	in.Flags = []Flag{{Name: "mode", Kind: operation.Text}}
	got := asJSON(t, InputSchema(in))
	if strings.Contains(got, `"required":["body"]`) || strings.Contains(got, `"required":["flags"`) {
		t.Errorf("got %s", got)
	}
}

func TestAnOpenBodyAllowsOtherNames(t *testing.T) {
	in := sampleInput()
	in.Body.Closed = false
	if got := asJSON(t, InputSchema(in)); strings.Contains(got, `"body":{"additionalProperties":false`) {
		t.Errorf("got %s", got)
	}
}

func TestABodyThatIsNotAnObjectIsItsOwnSchema(t *testing.T) {
	in := Input{Command: "widgets widget sort", Body: &Body{Must: true, Whole: `{"items":{"type":"string"},"type":"array"}`}}
	schema := InputSchema(in)
	if err := Conforms(schema); err != nil {
		t.Fatal(err)
	}
	got := asJSON(t, schema)
	for _, want := range []string{`"body":{"items":{"type":"string"},"type":"array"}`, `"required":["body"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestOutputSchemaOfAPage(t *testing.T) {
	schema := OutputSchema(operation.Operation{Paged: true, Columns: []string{"id", "name"}})
	if err := Conforms(schema); err != nil {
		t.Fatal(err)
	}
	got := asJSON(t, schema)
	for _, want := range []string{`"content":{"items":{"properties":{"id":{},"name":{}},"type":"object"},"type":"array"}`, `"totalPages":{"type":"integer"}`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestOutputSchemaOfANestedPage(t *testing.T) {
	schema := OutputSchema(operation.Operation{Paged: true, NestedPage: true, Columns: []string{"id"}})
	if err := Conforms(schema); err != nil {
		t.Fatal(err)
	}
	got := asJSON(t, schema)
	for _, want := range []string{`"page":{"properties":{"content":{`, `"required":["page"]`, `"required":["content"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

func TestOutputSchemaOfAList(t *testing.T) {
	got := asJSON(t, OutputSchema(operation.Operation{Columns: []string{"id"}}))
	if !strings.Contains(got, `"type":"array"`) || strings.Contains(got, "totalPages") {
		t.Errorf("got %s", got)
	}
}

func TestOutputSchemaIsLeftOutWhenTheSpecSaysNothing(t *testing.T) {
	if got := OutputSchema(operation.Operation{}); got != nil {
		t.Errorf("got %v", got)
	}
}

func TestConformsRefusesWhatTheMetaSchemaRefuses(t *testing.T) {
	for name, bad := range map[string]Schema{
		"unknown keyword":        {"$schema": Dialect, "require": []string{"a"}},
		"unknown type":           {"$schema": Dialect, "type": "str"},
		"required not strings":   {"$schema": Dialect, "type": "object", "required": []any{1}},
		"repeated required":      {"$schema": Dialect, "type": "object", "required": []string{"a", "a"}},
		"empty enum":             {"$schema": Dialect, "enum": []string{}},
		"no dialect":             {"type": "object"},
		"properties of a string": {"$schema": Dialect, "properties": "x"},
		"nested bad schema":      {"$schema": Dialect, "properties": Schema{"a": Schema{"type": "nope"}}},
	} {
		if Conforms(bad) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
