package generate

import (
	"slices"
	"strings"
	"testing"
)

const pageOf = `{"type":"object","properties":{"content":{"type":"array","items":{"$ref":"#/components/schemas/Item"}},
"number":{"type":"integer"},"size":{"type":"integer"},"totalPages":{"type":"integer"},"totalElements":{"type":"integer"}}}`

// answering is a spec of the group "widgets" whose operation load-a answers with schema (written as
// JSON), next to the named schemas of components.
func answering(schema, components string) map[string][]byte {
	body := `{"openapi":"3.1.0","servers":[{"url":"https://api.wink.travel"}],"paths":{"/api/a":{"get":{"tags":["Widget"],"operationId":"load-a",` +
		`"responses":{"200":{"description":"ok","content":{"application/json":{"schema":` + schema + `}}}}}}},` +
		`"components":{"schemas":{` + components + `}}}`
	return map[string][]byte{"widgets": []byte(body)}
}

func answerOfBuilt(t *testing.T, specs map[string][]byte) (bool, []string) {
	t.Helper()
	got, err := Build(specs, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	return got[0].Paged, got[0].Columns
}

const item = `"Item":{"type":"object","properties":{"zeta":{"type":"string"},"name":{"type":"string"},"tags":{"type":"array","items":{"type":"string"}},
"id":{"type":"string"},"owner":{"$ref":"#/components/schemas/Owner"},"count":{"type":"integer"},"price":{"type":"number"},"on":{"type":"boolean"},
"kind":{"$ref":"#/components/schemas/Kind"},"later":{"type":"string"},"last":{"type":"string"}}},
"Owner":{"type":"object","properties":{"id":{"type":"string"}}},"Kind":{"type":"string","enum":["A","B"]}`

func TestAnswerPaged(t *testing.T) {
	for name, c := range map[string]struct {
		schema, components string
		paged              bool
	}{
		"a page":       {`{"$ref":"#/components/schemas/Page"}`, `"Page":` + pageOf + "," + item, true},
		"through refs": {`{"$ref":"#/components/schemas/Again"}`, `"Again":{"$ref":"#/components/schemas/Page"},"Page":` + pageOf + "," + item, true},
		"an array":     {`{"type":"array","items":{"$ref":"#/components/schemas/Item"}}`, item, false},
		"not a page":   {`{"type":"object","properties":{"content":{"type":"array","items":{"type":"string"}}}}`, item, false},
		"page of nums": {`{"type":"object","properties":{"content":{"type":"array","items":{"type":"string"}},"number":{"type":"string"},"size":{"type":"integer"},"totalPages":{"type":"integer"},"totalElements":{"type":"integer"}}}`, item, false},
		"one object":   {`{"$ref":"#/components/schemas/Item"}`, item, false},
	} {
		if paged, _ := answerOfBuilt(t, answering(c.schema, c.components)); paged != c.paged {
			t.Errorf("%s: paged is %v", name, paged)
		}
	}
}

// The columns are the plain fields of an item in the order of the document, id and then name first, at
// most 8.
func TestAnswerColumns(t *testing.T) {
	want := []string{"id", "name", "zeta", "count", "price", "on", "kind", "later"}
	for name, schema := range map[string]string{
		"array": `{"type":"array","items":{"$ref":"#/components/schemas/Item"}}`,
		"page":  `{"$ref":"#/components/schemas/Page"}`,
	} {
		_, columns := answerOfBuilt(t, answering(schema, `"Page":`+pageOf+","+item))
		if !slices.Equal(columns, want) {
			t.Errorf("%s: %v, want %v", name, columns, want)
		}
	}
	short := `"Item":{"type":"object","properties":{"b":{"type":"string"},"a":{"type":"string"},"id":{"type":"string"}}}`
	if _, columns := answerOfBuilt(t, answering(`{"type":"array","items":{"$ref":"#/components/schemas/Item"}}`, short)); !slices.Equal(columns, []string{"id", "b", "a"}) {
		t.Errorf("document order: %v", columns)
	}
}

// OpenAPI 3.1 writes a nullable type as a list: the null does not make a field less plain.
func TestAnswerNullableTypes(t *testing.T) {
	items := `"Item":{"type":"object","properties":{"a":{"type":["string","null"]},"b":{"type":["null","integer"]},"c":{"type":["string","integer"]},"d":{"type":["object","null"]},"id":{"type":"string"}}}`
	_, columns := answerOfBuilt(t, answering(`{"type":"array","items":{"$ref":"#/components/schemas/Item"}}`, items))
	if !slices.Equal(columns, []string{"id", "a", "b"}) {
		t.Errorf("%v", columns)
	}
	page := strings.Replace(pageOf, `"number":{"type":"integer"}`, `"number":{"type":["integer","null"]}`, 1)
	if paged, _ := answerOfBuilt(t, answering(`{"$ref":"#/components/schemas/Page"}`, `"Page":`+page+","+item)); !paged {
		t.Error("a nullable count is still a page")
	}
}

// Rows that nothing in the item identifies get no default columns: alphabetical ones would mislead.
func TestAnswerIdentifyingColumns(t *testing.T) {
	array := func(props string) map[string][]byte {
		return answering(`{"type":"array","items":{"type":"object","properties":{`+props+`}}}`, "")
	}
	_, columns := answerOfBuilt(t, array(`"available":{"type":"boolean"},"status":{"type":"string"},"title":{"type":"string"},"identifier":{"type":"string"},"name":{"type":"string"},"zip":{"type":"string"}`))
	if want := []string{"identifier", "name", "title", "status", "available", "zip"}; !slices.Equal(columns, want) {
		t.Errorf("%v, want %v", columns, want)
	}
	if _, columns := answerOfBuilt(t, array(`"available":{"type":"boolean"},"distance":{"type":"number"}`)); len(columns) != 0 {
		t.Errorf("no identifying field: %v", columns)
	}
}

// A page whose items are not described is still a page that --paginate can follow.
func TestAnswerPageWithoutItems(t *testing.T) {
	page := strings.Replace(pageOf, `"items":{"$ref":"#/components/schemas/Item"}`, "", 1)
	paged, columns := answerOfBuilt(t, answering(`{"$ref":"#/components/schemas/Page"}`, `"Page":`+strings.Replace(page, `"type":"array",}`, `"type":"array"}`, 1)))
	if !paged || len(columns) != 0 {
		t.Errorf("%v %v", paged, columns)
	}
}

func TestAnswerNoColumns(t *testing.T) {
	for name, specs := range map[string]map[string][]byte{
		"no plain field": answering(`{"type":"array","items":{"type":"object","properties":{"o":{"type":"object"},"l":{"type":"array","items":{"type":"string"}}}}}`, ""),
		"array of text":  answering(`{"type":"array","items":{"type":"string"}}`, ""),
		"one object":     answering(`{"type":"object","properties":{"a":{"type":"string"}}}`, ""),
		"no response":    {"widgets": doc(get("/api/a", "load-a", ""))},
		"not json":       {"widgets": []byte(strings.Replace(string(answering(`{"type":"array","items":{"type":"object","properties":{"a":{"type":"string"}}}}`, "")["widgets"]), "application/json", "text/csv", 1))},
		"no schema":      {"widgets": []byte(`{"openapi":"3.1.0","servers":[{"url":"https://api.wink.travel"}],"paths":{"/api/a":{"get":{"tags":["Widget"],"operationId":"load-a","responses":{"204":{"description":"none"}}}}}}`)},
	} {
		if paged, columns := answerOfBuilt(t, specs); paged || len(columns) != 0 {
			t.Errorf("%s: %v %v", name, paged, columns)
		}
	}
}

func TestAnswerBrokenRef(t *testing.T) {
	for name, c := range map[string]struct{ schema, components, mentions string }{
		"missing":   {`{"$ref":"#/components/schemas/Gone"}`, "", "Gone"},
		"in items":  {`{"type":"array","items":{"$ref":"#/components/schemas/Gone"}}`, "", "Gone"},
		"in a prop": {`{"type":"array","items":{"type":"object","properties":{"a":{"$ref":"#/components/schemas/Gone"}}}}`, "", "Gone"},
		"elsewhere": {`{"$ref":"#/paths/x"}`, "", "#/paths/x"},
		"a loop":    {`{"$ref":"#/components/schemas/A"}`, `"A":{"$ref":"#/components/schemas/B"},"B":{"$ref":"#/components/schemas/A"}`, "loops"},
	} {
		_, err := Build(answering(c.schema, c.components), nil)
		if err == nil || !strings.Contains(err.Error(), "load-a") || !strings.Contains(err.Error(), c.mentions) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A grid holds its page as "page", next to other members: it is a page, and its columns are those of
// page.content.
func TestAnswerNestedPage(t *testing.T) {
	components := `"Page":` + pageOf + "," + item
	for name, c := range map[string]struct {
		schema string
		paged  bool
	}{
		"with a list":  {`{"type":"object","properties":{"list":{"type":"object"},"page":{"$ref":"#/components/schemas/Page"}}}`, true},
		"with funds":   {`{"type":"object","properties":{"funds":{"type":"array"},"page":{"$ref":"#/components/schemas/Page"}}}`, true},
		"page number":  {`{"type":"object","properties":{"page":{"type":"integer"}}}`, false},
		"two deep":     {`{"type":"object","properties":{"page":{"type":"object","properties":{"page":{"$ref":"#/components/schemas/Page"}}}}}`, false},
		"its own page": {`{"$ref":"#/components/schemas/Page"}`, false},
	} {
		got, err := Build(answering(c.schema, components), nil)
		if err != nil || len(got) != 1 {
			t.Fatalf("%s: %+v, %v", name, got, err)
		}
		if got[0].NestedPage != c.paged || c.paged && (!got[0].Paged || !slices.Contains(got[0].Columns, "id")) {
			t.Errorf("%s: paged %v, nested %v, %v", name, got[0].Paged, got[0].NestedPage, got[0].Columns)
		}
	}
	broken := `{"type":"object","properties":{"page":{"$ref":"#/components/schemas/Gone"}}}`
	if _, err := Build(answering(broken, ""), nil); err == nil {
		t.Error("a $ref that cannot be followed is an error")
	}
}
