package generate

import (
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

// sending is a spec of the group "widgets" whose operation save-a (POST /api/a/{aId}/{bId}, with the
// query parameter "size") sends the JSON body schema (written as JSON), next to the named schemas.
func sending(schema, components string) map[string][]byte {
	body := `{"openapi":"3.1.0","servers":[{"url":"https://api.wink.travel"}],"paths":{"/api/a/{aId}/{bId}":{"post":{"tags":["Widget"],"operationId":"save-a",` +
		`"parameters":[{"name":"size","in":"query","schema":{"type":"integer"}}],` +
		`"requestBody":{"required":true,"content":{"application/json":{"schema":` + schema + `}}}}}},` +
		`"components":{"schemas":{` + components + `}}}`
	return map[string][]byte{"widgets": []byte(body)}
}

func sentBy(t *testing.T, specs map[string][]byte) operation.Operation {
	t.Helper()
	got, err := Build(specs, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	return got[0]
}

func labels(fields []operation.Field) []string {
	var out []string
	for _, f := range fields {
		out = append(out, f.Label)
	}
	return out
}

const mixedBody = `{"type":"object","required":["name","owner"],"properties":{"name":{"type":"string"},"roomCount":{"type":"integer"},
"price":{"type":"number"},"on":{"type":"boolean"},"since":{"type":"string","format":"date"},"at":{"type":"string","format":"date-time"},
"kind":{"$ref":"#/components/schemas/Kind"},"owner":{"$ref":"#/components/schemas/Owner"},"tags":{"type":"array","items":{"type":"string"}},
"maybe":{"type":["string","null"]},"either":{"type":["string","integer"]}}}`

const mixedParts = `"Kind":{"type":"string","enum":["A","B"]},"Owner":{"type":"object","properties":{"id":{"type":"string"}}}`

func TestBodyFields(t *testing.T) {
	o := sentBy(t, sending(mixedBody, mixedParts))
	if want := []string{"name", "room-count", "price", "on", "since", "at", "kind", "maybe"}; !slices.Equal(labels(o.Fields), want) {
		t.Errorf("%v, want %v", labels(o.Fields), want)
	}
	kinds := map[string]operation.Kind{}
	for _, f := range o.Fields {
		kinds[f.Label] = f.Kind
	}
	for label, kind := range map[string]operation.Kind{"name": operation.Text, "room-count": operation.Integer, "price": operation.Number,
		"on": operation.Boolean, "since": operation.Date, "at": operation.DateTime, "kind": operation.Text, "maybe": operation.Text} {
		if kinds[label] != kind {
			t.Errorf("%s is %q, want %q", label, kinds[label], kind)
		}
	}
	for _, f := range o.Fields {
		if f.Label == "kind" && !slices.Equal(f.Values, []string{"A", "B"}) {
			t.Errorf("the allowed values: %v", f.Values)
		}
	}
	if !slices.Equal(o.Others, []string{"owner", "tags", "either"}) || !slices.Equal(o.Required, []string{"name", "owner"}) || !o.Checked {
		t.Errorf("others %v, required %v, checked %v", o.Others, o.Required, o.Checked)
	}
}

// A field whose option would be named like something else stays reachable through --data.
func TestBodyFieldClashes(t *testing.T) {
	body := `{"type":"object","properties":{"a":{"type":"string"},"b":{"type":"string"},"size":{"type":"integer"},"data":{"type":"string"},
"dryRun":{"type":"boolean"},"account":{"type":"string"},"fine":{"type":"string"},"Fine":{"type":"string"}}}`
	o := sentBy(t, sending(body, ""))
	if !slices.Equal(labels(o.Fields), []string{"fine"}) || !slices.Equal(o.Others, []string{"a", "b", "size", "data", "dryRun", "account", "Fine"}) {
		t.Errorf("%v, %v", labels(o.Fields), o.Others)
	}
}

func TestBodyRefsAndComposites(t *testing.T) {
	o := sentBy(t, sending(`{"$ref":"#/components/schemas/Again"}`, `"Again":{"$ref":"#/components/schemas/Top"},"Top":`+mixedBody+","+mixedParts))
	if len(o.Fields) != 8 || !o.Checked {
		t.Errorf("through refs: %v %v", labels(o.Fields), o.Checked)
	}
	for _, kind := range []string{"allOf", "oneOf", "anyOf"} {
		composed := strings.Replace(mixedBody, `"type":"object",`, `"type":"object","`+kind+`":[{"type":"object"}],`, 1)
		if o := sentBy(t, sending(composed, mixedParts)); o.Checked || len(o.Fields) != 8 {
			t.Errorf("%s: %v checked %v", kind, labels(o.Fields), o.Checked)
		}
	}
	_, err := Build(sending(`{"$ref":"#/components/schemas/Gone"}`, ""), nil)
	if err == nil || !strings.Contains(err.Error(), "save-a") {
		t.Errorf("a missing ref names the operation: %v", err)
	}
	_, err = Build(sending(`{"type":"object","properties":{"x":{"$ref":"#/components/schemas/Gone"}}}`, ""), nil)
	if err == nil || !strings.Contains(err.Error(), "save-a") || !strings.Contains(err.Error(), "x") {
		t.Errorf("a missing ref of a field: %v", err)
	}
}

// A body that allows other keys is not checked as a closed one.
func TestBodyAdditionalProperties(t *testing.T) {
	for name, extra := range map[string]string{"true": `"additionalProperties":true,`, "a schema": `"additionalProperties":{"type":"string"},`} {
		open := strings.Replace(mixedBody, `"type":"object",`, `"type":"object",`+extra, 1)
		if o := sentBy(t, sending(open, mixedParts)); o.Checked || len(o.Fields) != 8 {
			t.Errorf("%s: %v checked %v", name, labels(o.Fields), o.Checked)
		}
	}
	closed := strings.Replace(mixedBody, `"type":"object",`, `"type":"object","additionalProperties":false,`, 1)
	if o := sentBy(t, sending(closed, mixedParts)); !o.Checked {
		t.Error("additionalProperties false is still checked")
	}
}

// forming is a spec whose one operation takes the given multipart schema.
func forming(schema, components string) map[string][]byte {
	body := string(sending(`{}`, components)["widgets"])
	body = strings.Replace(body, `"application/json":{"schema":{}}`, `"multipart/form-data":{"schema":`+schema+`}`, 1)
	return map[string][]byte{"widgets": []byte(body)}
}

const (
	binary = `{"type":"string","format":"binary"}`
	// files is a list of binary files.
	files = `{"type":"array","items":` + binary + `}`
)

func TestUploadPart(t *testing.T) {
	for name, c := range map[string]struct {
		schema, components, part string
		many                     bool
	}{
		"one file":    {`{"type":"object","properties":{"file":` + binary + `}}`, "", "file", false},
		"a list":      {`{"type":"object","properties":{"files":` + files + `}}`, "", "files", true},
		"refs":        {`{"$ref":"#/components/schemas/Form"}`, `"Form":{"type":"object","properties":{"files":{"$ref":"#/components/schemas/Many"}}},"Many":` + files, "files", true},
		"ref to item": {`{"type":"object","properties":{"files":{"type":"array","items":{"$ref":"#/components/schemas/Bin"}}}}`, `"Bin":` + binary, "files", true},
	} {
		o := sentBy(t, forming(c.schema, c.components))
		if !o.Upload || o.Part != c.part || o.Parts != c.many || len(o.Fields) != 0 || o.Checked {
			t.Errorf("%s: %+v", name, o)
		}
	}
}

func TestUploadOfAnotherShapeFailsTheGeneration(t *testing.T) {
	for name, schema := range map[string]string{
		"no schema":       `{}`,
		"no properties":   `{"type":"object"}`,
		"two parts":       `{"type":"object","properties":{"a":` + binary + `,"b":` + binary + `}}`,
		"a text part":     `{"type":"object","properties":{"note":{"type":"string"}}}`,
		"list of text":    `{"type":"object","properties":{"files":{"type":"array","items":{"type":"string"}}}}`,
		"a list of lists": `{"type":"object","properties":{"files":{"type":"array","items":` + files + `}}}`,
		"missing ref":     `{"$ref":"#/components/schemas/Gone"}`,
	} {
		_, err := Build(forming(schema, ""), nil)
		if err == nil || !strings.Contains(err.Error(), "save-a") {
			t.Errorf("%s: want an error naming the operation, got %v", name, err)
		}
	}
}

func TestBodyWithoutFields(t *testing.T) {
	for name, schema := range map[string]string{
		"array":         `{"type":"array","items":{"type":"string"}}`,
		"text":          `{"type":"string"}`,
		"no properties": `{"type":"object"}`,
	} {
		if o := sentBy(t, sending(schema, "")); len(o.Fields) != 0 || len(o.Others) != 0 || o.Checked {
			t.Errorf("%s: %+v", name, o)
		}
	}
}

// A JSON null among the allowed values says the value may be null: the option and the shape offer only the text.
func TestBodyEnumWithNull(t *testing.T) {
	nullable := `{"type":["string","null"],"enum":["a",null]}`
	o := sentBy(t, sending(`{"type":"object","properties":{"kind":`+nullable+`,"kinds":{"type":"array","items":`+nullable+`}}}`, ""))
	if len(o.Fields) != 1 || o.Fields[0].Label != "kind" || !slices.Equal(o.Fields[0].Values, []string{"a"}) {
		t.Errorf("fields %+v", o.Fields)
	}
	if got, want := shapes(o)["kinds"], `{"items":{"enum":["a"],"type":"string"},"type":"array"}`; got != want {
		t.Errorf("shape:\n got %s\nwant %s", got, want)
	}
	list := sentBy(t, sending(`{"type":"array","items":`+nullable+`}`, ""))
	if want := `{"items":{"enum":["a"],"type":"string"},"type":"array"}`; list.BodySchema != want {
		t.Errorf("body schema:\n got %s\nwant %s", list.BodySchema, want)
	}
}

// A required field that may be null is recorded, so that the check does not take its null for a missing value.
func TestBodyRequiredNullable(t *testing.T) {
	properties := `{"a":{"type":["string","null"]},"b":{"type":"string","nullable":true},"c":{"$ref":"#/components/schemas/Maybe"},` +
		`"d":{"type":"string"},"e":{"type":["string","null"]}}`
	o := sentBy(t, sending(`{"type":"object","required":["a","b","c","d"],"properties":`+properties+`}`,
		`"Maybe":{"type":["object","null"]}`))
	if want := []string{"a", "b", "c"}; !slices.Equal(o.Nullable, want) {
		t.Errorf("nullable %v, want %v", o.Nullable, want)
	}
	// The table says it, so that the command knows.
	if got, want := entryOf(o), `Nullable: []string{"a", "b", "c"},`; !strings.Contains(got, want) {
		t.Errorf("entry has no %s:\n%s", want, got)
	}
}
