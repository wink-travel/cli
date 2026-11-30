package specs

import (
	"slices"
	"strings"
	"testing"
)

// document is a minimal spec of version with these paths.
func document(version, paths string) string {
	return `{"openapi":"3.1.0","info":{"version":"` + version + `"},"paths":{` + paths + `},` +
		`"components":{"schemas":{"A":{"type":"object"}}}}`
}

const twoPaths = `"/b":{"post":{"operationId":"make"},"get":{"operationId":"show"},"parameters":[],"x-note":{}},` +
	`"/a":{"delete":{"operationId":"drop","requestBody":{"$ref":"#/components/schemas/A"}}}`

func TestRead(t *testing.T) {
	got, err := Read([]byte(document("1.2.3", twoPaths)))
	want := []Operation{{"DELETE", "/a", "drop"}, {"GET", "/b", "show"}, {"POST", "/b", "make"}}
	if err != nil || got.Version != "1.2.3" || !slices.Equal(got.Operations, want) {
		t.Errorf("%+v %v", got, err)
	}
}

func TestReadRefuses(t *testing.T) {
	one := `"/a":{"get":{"operationId":"x"}}`
	for part, body := range map[string]string{
		"JSON":        "<html>maintenance</html>",
		"end":         document("1", one) + "x",
		"openapi":     strings.Replace(document("1", one), "3.1.0", "2.0", 1),
		"version":     document("", one),
		"paths":       `{"openapi":"3.0.1","info":{"version":"1"}}`,
		"operationId": document("1", `"/a":{"get":{}}`),
		"twice":       document("1", one+`,"/b":{"get":{"operationId":"x"}}`),
		"Missing":     document("1", `"/a":{"get":{"operationId":"x","a":[{"$ref":"#/components/schemas/Missing"}]}}`),
		"other.json":  document("1", `"/a":{"get":{"operationId":"x","a":{"$ref":"other.json#/x"}}}`),
	} {
		_, err := Read([]byte(body))
		if err == nil {
			t.Errorf("%s: accepted", part)
		} else if part != "end" && !strings.Contains(err.Error(), part) {
			t.Errorf("%s: %v", part, err)
		}
	}
}

func TestReadFollowsEscapedRefs(t *testing.T) {
	paths := `"/a~b":{"get":{"operationId":"x","list":[{"n":1}]}},` +
		`"/c":{"get":{"operationId":"y","a":{"$ref":"#/paths/~1a~0b/get"},"b":{"$ref":"#/paths/~1a~0b/get/list/0"}}}`
	if _, err := Read([]byte(document("1", paths))); err != nil {
		t.Error(err)
	}
}
