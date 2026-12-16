package generate

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

func shapes(o operation.Operation) map[string]string {
	out := map[string]string{}
	for _, s := range o.Shapes {
		out[s.Name] = s.Schema
	}
	return out
}

// A field that no option can hold keeps the structure the spec gives it, so "wink schema" can show it.
func TestBodyShapes(t *testing.T) {
	body := `{"type":"object","properties":{"name":{"type":"string"},"entity":{"$ref":"#/components/schemas/Entity","description":"owner"},
"events":{"type":"array","items":{"type":"string","description":"one event"}},"labels":{"type":"object","additionalProperties":{"type":"string"}},
"rooms":{"type":"array","items":{"$ref":"#/components/schemas/Room"}},"either":{"type":["string","integer"]},"size":{"type":"integer"}}}`
	components := `"Entity":{"type":"object","required":["identifier","name"],"properties":{"name":{"type":"string"},"identifier":{"type":"string","format":"uuid"}}},
"Room":{"type":"object","properties":{"kind":{"type":"string","enum":["A","B"]},"inside":{"$ref":"#/components/schemas/Room"}}}`
	got := shapes(sentBy(t, sending(body, components)))
	for name, want := range map[string]string{
		"entity": `{"properties":{"identifier":{"format":"uuid","type":"string"},"name":{"type":"string"}},"required":["identifier","name"],"type":"object"}`,
		"events": `{"items":{"type":"string"},"type":"array"}`,
		"labels": `{"additionalProperties":{"type":"string"},"type":"object"}`,
		// A schema that holds itself stops where it comes round again.
		"rooms": `{"items":{"properties":{"inside":{"type":"object"},"kind":{"enum":["A","B"],"type":"string"}},"type":"object"},"type":"array"}`,
		// A plain field whose option name is taken has a shape too.
		"size": `{"type":"integer"}`,
	} {
		if got[name] != want {
			t.Errorf("%s:\n got %s\nwant %s", name, got[name], want)
		}
	}
	if _, has := got["either"]; has {
		t.Errorf("a schema that says nothing certain has no shape: %s", got["either"])
	}
	if _, has := got["name"]; has {
		t.Error("a field with an option has no shape")
	}
}

func TestBodyShapeWithAMissingRef(t *testing.T) {
	body := `{"type":"object","properties":{"list":{"type":"array","items":{"$ref":"#/components/schemas/Gone"}}}}`
	if _, err := Build(sending(body, ""), nil); err == nil {
		t.Error("want an error")
	}
}

// A body that is not an object has no fields, so its whole shape is kept, by the rules of a nested field.
func TestBodySchemaOfAList(t *testing.T) {
	components := `"Days":{"type":"array","items":{"$ref":"#/components/schemas/Day"}},
"Day":{"type":"object","required":["id","on"],"properties":{"id":{"type":"string","readOnly":true},"on":{"type":"string","format":"date"},
"kind":{"type":"string","enum":["A","B"]},"next":{"$ref":"#/components/schemas/Day"}}}`
	days := `{"items":{"properties":{"kind":{"enum":["A","B"],"type":"string"},"next":{"type":"object"},"on":{"format":"date","type":"string"}},` +
		`"required":["on"],"type":"object"},"type":"array"}`
	for body, want := range map[string]string{
		`{"type":"array","items":{"$ref":"#/components/schemas/Day"}}`: days,
		`{"$ref":"#/components/schemas/Days"}`:                         days,
		`{"type":["array","null"],"items":{"type":"string"}}`:          `{"items":{"type":"string"},"type":"array"}`,
		`{"type":"string"}`:                              `{"type":"string"}`,
		`{"$ref":"#/components/schemas/Day"}`:            "",
		`{"type":"object"}`:                              "",
		`{"oneOf":[{"type":"array"},{"type":"object"}]}`: "",
	} {
		if got := sentBy(t, sending(body, components)).BodySchema; got != want {
			t.Errorf("%s:\n got %s\nwant %s", body, got, want)
		}
	}
	if _, err := Build(sending(`{"type":"array","items":{"$ref":"#/components/schemas/Gone"}}`, ""), nil); err == nil {
		t.Error("a $ref that cannot be followed: want an error")
	}
}

func TestRenderBodySchema(t *testing.T) {
	o := sentBy(t, sending(`{"type":"array","items":{"type":"string"}}`, ""))
	want := "BodySchema: `{\"items\":{\"type\":\"string\"},\"type\":\"array\"}`,\n"
	if got := entryOf(o); !strings.Contains(got, want) {
		t.Errorf("missing %s in %s", want, got)
	}
	o.BodySchema = ""
	if got := entryOf(o); strings.Contains(got, "BodySchema") {
		t.Errorf("an empty one is left out: %s", got)
	}
}
