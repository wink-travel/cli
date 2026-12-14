package generate

import (
	"regexp"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

func headerParam(name string, required bool) string {
	return `{"name":"` + name + `","in":"header","required":` + map[bool]string{true: "true", false: "false"}[required] + `,"schema":{"type":"string"}}`
}

func TestIfMatchRead(t *testing.T) {
	for name, c := range map[string]struct {
		parameters []string
		want       bool
	}{
		"optional":    {[]string{headerParam("If-Match", false)}, true},
		"other case":  {[]string{headerParam("if-match", false)}, true},
		"none":        {nil, false},
		"other":       {[]string{headerParam("X-Other", false)}, false},
		"a query one": {[]string{query("ifMatchX", `{"type":"string"}`)}, false},
	} {
		got, err := Build(withParameters("/api/a", c.parameters...), nil)
		if err != nil || len(got) != 1 || got[0].IfMatch != c.want {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

// --if-match is declared by the command itself, so nothing else can be called that.
func TestIfMatchNameIsTaken(t *testing.T) {
	for name, specs := range map[string]map[string][]byte{
		"query": withParameters("/api/a", query("ifMatch", `{"type":"string"}`)),
		"path":  withParameters("/api/a/{ifMatch}/b/{c}"),
	} {
		if _, err := Build(specs, nil); err == nil || !strings.Contains(err.Error(), "if-match") || !strings.Contains(err.Error(), "load-a") && name == "query" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestIfMatchRequiredStillFails(t *testing.T) {
	if _, err := Build(withParameters("/api/a", headerParam("If-Match", true)), nil); err == nil || !strings.Contains(err.Error(), "If-Match") {
		t.Errorf("%v", err)
	}
}

func TestPagedAndColumnsRendered(t *testing.T) {
	files := render(t, []operation.Operation{
		{Group: "widgets", Verb: "a", ID: "a", Method: "GET", Path: "/api/a", Host: operation.API, IfMatch: true, Paged: true, NestedPage: true, Columns: []string{"id", "name"}},
		{Group: "widgets", Verb: "b", ID: "b", Method: "GET", Path: "/api/b", Host: operation.API},
	})
	source := string(files["widgets_1.go"])
	for _, want := range []string{`IfMatch:\s+true,`, `Paged:\s+true,`, `NestedPage:\s+true,`, `Columns:\s+\[\]string\{"id", "name"\},`} {
		if len(regexp.MustCompile(want).FindAllString(source, -1)) != 1 {
			t.Errorf("%q is not written once:\n%s", want, source)
		}
	}
}
