package generate

import (
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

// withParameters is the spec of a group "widgets" holding one operation, load-a, with these parameters.
func withParameters(path string, parameters ...string) map[string][]byte {
	more := `,"parameters":[` + strings.Join(parameters, ",") + `]`
	return map[string][]byte{"widgets": doc(get(path, "load-a", more))}
}

func query(name, schema string) string {
	return `{"name":"` + name + `","in":"query","schema":` + schema + `}`
}

func TestQueryRefuses(t *testing.T) {
	text := `{"type":"string"}`
	for name, c := range map[string]struct {
		path       string
		parameters []string
		mentions   string
	}{
		"number":           {"/api/a", []string{query("p", `{"type":"number"}`)}, "p"},
		"object":           {"/api/a", []string{query("p", `{"type":"object"}`)}, "p"},
		"no type":          {"/api/a", []string{query("p", `{}`)}, "p"},
		"no schema":        {"/api/a", []string{`{"name":"p","in":"query"}`}, "p"},
		"schema ref":       {"/api/a", []string{query("p", `{"$ref":"#/x"}`)}, "p"},
		"integers":         {"/api/a", []string{query("p", `{"type":"array","items":{"type":"integer"}}`)}, "p"},
		"list of objects":  {"/api/a", []string{query("p", `{"type":"array","items":{"type":"object"}}`)}, "p"},
		"list with values": {"/api/a", []string{query("p", `{"type":"array","items":{"type":"string","enum":["A"]}}`)}, "p"},
		"enum of integers": {"/api/a", []string{query("p", `{"type":"integer","enum":[1]}`)}, "p"},
		"enum with number": {"/api/a", []string{query("p", `{"type":"string","enum":["A",1]}`)}, "p"},
		"enum with bool":   {"/api/a", []string{query("p", `{"type":"string","enum":["A",null,true]}`)}, "p"},
		"two types":        {"/api/a", []string{query("p", `{"type":["string","integer"]}`)}, "p"},
		"enum by case":     {"/api/a", []string{query("p", `{"type":"string","enum":["A","a"]}`)}, "p"},
		"dot":              {"/api/a", []string{query("a.b", text)}, "a.b"},
		"bracket":          {"/api/a", []string{query("a[b]", text)}, "a[b]"},
		"digit first":      {"/api/a", []string{query("1a", text)}, "1a"},
		"global option":    {"/api/a", []string{query("env", text)}, "env"},
		"output":           {"/api/a", []string{query("output", text)}, "output"},
		"dry run":          {"/api/a", []string{query("dryRun", text)}, "dry-run"},
		"yes":              {"/api/a", []string{query("yes", text)}, "yes"},
		"path dry run":     {"/api/a/{dryRun}/b/{c}", nil, "dry-run"},
		"data":             {"/api/a", []string{query("data", text)}, "data"},
		"help":             {"/api/a", []string{query("help", text)}, "help"},
		"path argument":    {"/api/a/{roomIdentifier}", []string{query("room", text)}, "room"},
		"path flag":        {"/api/a/{roomIdentifier}/b/{c}", []string{query("room", text)}, "room"},
		"style":            {"/api/a", []string{`{"name":"p","in":"query","style":"pipeDelimited","schema":{"type":"array","items":{"type":"string"}}}`}, "p"},
		"not exploded":     {"/api/a", []string{`{"name":"p","in":"query","explode":false,"schema":{"type":"array","items":{"type":"string"}}}`}, "p"},
		"allow reserved":   {"/api/a", []string{`{"name":"p","in":"query","allowReserved":true,"schema":{"type":"string"}}`}, "p"},
		"content":          {"/api/a", []string{`{"name":"p","in":"query","content":{"application/json":{}}}`}, "p"},
		"one label twice":  {"/api/a", []string{query("FooBar", text), query("fooBar", text)}, "foo-bar"},
	} {
		_, err := Build(withParameters(c.path, c.parameters...), nil)
		if err == nil || !strings.Contains(err.Error(), "load-a") || !strings.Contains(err.Error(), c.mentions) {
			t.Errorf("%s: %v does not mention load-a and %q", name, err, c.mentions)
		}
	}
	for name, body := range map[string]string{
		"xml":           `,"requestBody":{"content":{"application/xml":{}}}`,
		"json and form": `,"requestBody":{"content":{"application/json":{},"multipart/form-data":{}}}`,
	} {
		_, err := Build(map[string][]byte{"widgets": doc(get("/api/a", "load-a", body))}, nil)
		if err == nil || !strings.Contains(err.Error(), "load-a") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestQueryKinds(t *testing.T) {
	required := `{"name":"n","in":"query","required":true,"schema":{"type":"integer","format":"int32"}}`
	got, err := Build(withParameters("/api/a/{hotelIdentifier}",
		query("_gl", `{"type":"string"}`), query("hotelIdentifier", `{"type":"string"}`), query("ref", `{"type":"string","format":"uuid"}`),
		required, query("d", `{"type":"string","format":"date"}`), query("t", `{"type":"string","format":"date-time"}`),
		query("b", `{"type":"boolean","default":true}`), query("l", `{"type":"array","items":{"type":"string"}}`),
		query("e", `{"type":"string","enum":["Up","DOWN"]}`), query("z", `{"type":"string","nullable":true,"enum":["a",null]}`),
		query("o", `{"type":"string","nullable":true,"enum":[null]}`),
		query("ns", `{"type":["string","null"],"enum":["a",null]}`), query("ni", `{"type":["integer","null"]}`),
		query("nl", `{"type":["array","null"],"items":{"type":["string","null"]}}`)), nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	want := []operation.Query{
		{Name: "_gl", Label: "gl", Kind: operation.Text},
		{Name: "hotelIdentifier", Label: "hotel-identifier", Kind: operation.Text},
		{Name: "ref", Label: "ref", Kind: operation.Text},
		{Name: "n", Label: "n", Kind: operation.Integer, Required: true},
		{Name: "d", Label: "d", Kind: operation.Date},
		{Name: "t", Label: "t", Kind: operation.DateTime},
		{Name: "b", Label: "b", Kind: operation.Boolean},
		{Name: "l", Label: "l", Kind: operation.List},
		{Name: "e", Label: "e", Kind: operation.Text, Values: []string{"Up", "DOWN"}},
		// A JSON null among the allowed values says the value may be null: it is not an empty text.
		{Name: "z", Label: "z", Kind: operation.Text, Values: []string{"a"}},
		{Name: "o", Label: "o", Kind: operation.Text},
		// OpenAPI 3.1 writes a nullable type as a list with null in it.
		{Name: "ns", Label: "ns", Kind: operation.Text, Values: []string{"a"}},
		{Name: "ni", Label: "ni", Kind: operation.Integer},
		{Name: "nl", Label: "nl", Kind: operation.List},
	}
	if len(got[0].Query) != len(want) {
		t.Fatalf("%+v", got[0].Query)
	}
	for i, q := range want {
		if g := got[0].Query[i]; g.Name != q.Name || g.Label != q.Label || g.Kind != q.Kind || g.Required != q.Required || strings.Join(g.Values, ",") != strings.Join(q.Values, ",") {
			t.Errorf("%d: %+v, want %+v", i, g, q)
		}
	}
}

const oneFile = `{"type":"object","properties":{"file":{"type":"string","format":"binary"}}}`

func TestBodyKinds(t *testing.T) {
	for body, want := range map[string]struct {
		body   operation.Body
		upload bool
	}{
		``: {operation.NoBody, false},
		`,"requestBody":{"content":{"application/json":{}}}`:                                            {operation.OptionalBody, false},
		`,"requestBody":{"required":true,"content":{"application/json":{}}}`:                            {operation.RequiredBody, false},
		`,"requestBody":{"content":{"multipart/form-data":{"schema":` + oneFile + `}}}`:                 {operation.NoBody, true},
		`,"requestBody":{"required":true,"content":{"multipart/form-data":{"schema":` + oneFile + `}}}`: {operation.NoBody, true},
	} {
		got, err := Build(map[string][]byte{"widgets": doc(get("/api/a", "load-a", body))}, nil)
		if err != nil || len(got) != 1 || got[0].Body != want.body || got[0].Upload != want.upload {
			t.Errorf("%s: %+v, %v", body, got, err)
		}
	}
}
