package specs

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func withMember(member string) []byte {
	return []byte(document("1", `"/a":{"get":{"operationId":"x",`+member+`}}`))
}

// A property name that looks like a keyword is still a name.
func TestReadChecksDependentSchemas(t *testing.T) {
	for _, name := range []string{"default", "enum", "example", "examples", "properties", "const", "x-a"} {
		member := `"dependentSchemas":{"` + name + `":{"$ref":"#/components/schemas/Missing"}}`
		if _, err := Read(withMember(member)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// "x-" is an extension under paths, and an ordinary name under webhooks.
func TestReadKeepsWebhooksNamedLikeExtensions(t *testing.T) {
	got, err := Read([]byte(hooked(`"x-ping":{"post":{"operationId":"ping"}}`)))
	if err != nil || len(got.Events) != 1 {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := Read([]byte(hooked(`"x-ping":{"post":{}}`))); err == nil {
		t.Error("an event without an operationId was accepted")
	}
	if _, err := Read([]byte(hooked(`"x-ping":{"post":{"operationId":"p","a":{"$ref":"#/components/schemas/Missing"}}}`))); err == nil {
		t.Error("a dangling reference in an event was accepted")
	}
}

func TestReadLeavesFreeFormValuesAlone(t *testing.T) {
	sample := `{"$ref":"abc"}`
	for _, body := range [][]byte{
		withMember(`"x-sample":` + sample),
		withMember(`"links":{"L":{"operationId":"x","requestBody":` + sample + `}}`),
		withMember(`"links":{"L":{"operationId":"x","parameters":{"body":` + sample + `}}}`),
		[]byte(document("1", `"x-sample":`+sample+`,"/a":{"get":{"operationId":"x"}}`)),
		[]byte(strings.Replace(document("1", `"/a":{"get":{"operationId":"x"}}`), `"paths":`, `"x-top":`+sample+`,"paths":`, 1)),
	} {
		if _, err := Read(body); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
	// A link may itself be a reference, which counts.
	if _, err := Read(withMember(`"links":{"L":{"$ref":"#/components/links/Missing"}}`)); err == nil {
		t.Error("a dangling link was accepted")
	}
}

// Once the new copy is in place it has changed, whatever happens to the leftovers.
func TestWriteSaysItChangedWhenTidyingFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "specs")
	written(t, dir, "1.0.0", monday)
	original := removeAll
	t.Cleanup(func() { removeAll = original })
	removeAll = func(string) error { return errors.New("locked") }
	changed, err := Write(dir, "https://example.test/d", fetched(t, "2.0.0", monday))
	if !changed || err == nil || !strings.Contains(err.Error(), "locked") {
		t.Errorf("%v %v", changed, err)
	}
	if source, _, err := Load(dir); err != nil || source.Version != "2.0.0" {
		t.Errorf("%+v %v", source, err)
	}
}
