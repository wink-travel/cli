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

// The items of a list are held to its schema only where the schema is the whole truth about them: a plain
// type, or an object that lists its properties, is closed, is not composed and has none that the platform
// fills in.
func TestItemsChecked(t *testing.T) {
	components := `"Closed":{"type":"object","properties":{"a":{"type":"string"}}},
"Off":{"type":"object","additionalProperties":false,"properties":{"a":{"type":"string"}}},
"Open":{"type":"object","additionalProperties":true,"properties":{"a":{"type":"string"}}},
"Typed":{"type":"object","additionalProperties":{"type":"string"},"properties":{"a":{"type":"string"}}},
"Filled":{"type":"object","properties":{"a":{"type":"string"},"id":{"type":"string","readOnly":true}}},
"Composed":{"type":"object","allOf":[{"$ref":"#/components/schemas/Closed"}],"properties":{"b":{"type":"string"}}},
"NullableRequired":{"type":"object","required":["a"],"properties":{"a":{"type":["string","null"]}}},
"NullableRequired30":{"type":"object","required":["a"],"properties":{"a":{"type":"string","nullable":true}}},
"NullableOptional":{"type":"object","properties":{"a":{"type":["string","null"]}}},
"Empty":{"type":"object"}`
	for items, want := range map[string]bool{
		`{"type":"string"}`:                                  true,
		`{"type":["string","null"]}`:                         false,
		`{"type":"integer"}`:                                 true,
		`{"$ref":"#/components/schemas/Closed"}`:             true,
		`{"$ref":"#/components/schemas/Off"}`:                true,
		`{"$ref":"#/components/schemas/Open"}`:               false,
		`{"$ref":"#/components/schemas/Typed"}`:              false,
		`{"$ref":"#/components/schemas/Filled"}`:             false,
		`{"$ref":"#/components/schemas/Composed"}`:           false,
		`{"$ref":"#/components/schemas/NullableRequired"}`:   false,
		`{"$ref":"#/components/schemas/NullableRequired30"}`: false,
		`{"$ref":"#/components/schemas/NullableOptional"}`:   true,
		`{"$ref":"#/components/schemas/Empty"}`:              false,
		`{"type":"array","items":{"type":"string"}}`:         false,
		`{"oneOf":[{"type":"string"},{"type":"integer"}]}`:   false,
	} {
		got := sentBy(t, sending(`{"type":"array","items":`+items+`}`, components))
		if got.ItemsChecked != want || got.BodySchema == "" || got.Checked {
			t.Errorf("%s: items checked %v, want %v (schema %q, checked %v)", items, got.ItemsChecked, want, got.BodySchema, got.Checked)
		}
	}
	if got := sentBy(t, sending(`{"type":"array"}`, components)); got.ItemsChecked {
		t.Error("a list with no item schema has no items to check")
	}
	if got := sentBy(t, sending(`{"type":"object","properties":{"a":{"type":"string"}}}`, "")); got.ItemsChecked {
		t.Error("an object is not a list")
	}
	o := sentBy(t, sending(`{"type":"array","items":{"type":"string"}}`, ""))
	if got := entryOf(o); !strings.Contains(got, "ItemsChecked: true,") {
		t.Errorf("not rendered: %s", got)
	}
	o.ItemsChecked = false
	if got := entryOf(o); strings.Contains(got, "ItemsChecked") {
		t.Errorf("a false one is left out: %s", got)
	}
}
