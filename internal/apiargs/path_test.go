package apiargs

import (
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/clierr"
)

func contains(s, part string) bool { return strings.Contains(s, part) }

func sameQuery(a, b url.Values) bool { return maps.EqualFunc(a, b, slices.Equal[[]string]) }

func TestSplitPath(t *testing.T) {
	path, query, err := SplitPath("/a?x=1&x=2&y=a+b&z=%20&f=%7Bq%7D&g={r}")
	want := url.Values{"x": {"1", "2"}, "y": {"a b"}, "z": {" "}, "f": {"{q}"}, "g": {"{r}"}}
	if err != nil || path != "/a" || !sameQuery(query, want) {
		t.Errorf("%q %v %v", path, query, err)
	}
	for _, bad := range []string{"https://api.wink.travel/a", "a", "", "/a?x=secret%zz", "/a#secret", "/a?x=1#secret"} {
		_, _, err := SplitPath(bad)
		if clierr.CodeOf(err) != clierr.Usage || contains(err.Error(), "secret") {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestPlaceholders(t *testing.T) {
	query := url.Values{"a": {"{account}", "kept"}, "b": {"x-{managingEntityIdentifier}"}}
	for path, needs := range map[string]bool{
		"/api/{account}/x": true, "/api/{managingEntityIdentifier}": true, "/api/{acount}": false, "/api": false,
	} {
		if NeedsAccount(path, nil) != needs {
			t.Errorf("%q", path)
		}
	}
	if !NeedsAccount("/api", query) {
		t.Error("the query was not looked at")
	}
	path, filled := Fill("/api/{account}/{managingEntityIdentifier}", query, "ID")
	if path != "/api/ID/ID" || !sameQuery(filled, url.Values{"a": {"ID", "kept"}, "b": {"x-ID"}}) {
		t.Errorf("%q %v", path, filled)
	}
	if query["a"][0] != "{account}" {
		t.Error("the query given was changed")
	}
}

func TestCheckPathPutsThePlaceholdersBack(t *testing.T) {
	var checked string
	err := CheckPath("/{account}/{managingEntityIdentifier}", func(path string) error {
		checked = path
		return clierr.Usagef("bad path %q", path)
	})
	if contains(checked, "{") || err.Error() != `bad path "/{account}/{managingEntityIdentifier}"` || clierr.CodeOf(err) != clierr.Usage {
		t.Errorf("%q, %v", checked, err)
	}
	if err := CheckPath("/x", func(string) error { return nil }); err != nil {
		t.Error(err)
	}
}

func TestParseHeaders(t *testing.T) {
	header, err := ParseHeaders([]string{"X-A: 1", "x-a:2", "X-B:", "Accept: text/csv"})
	if err != nil || !slices.Equal(header["X-A"], []string{"1", "2"}) || !slices.Equal(header["X-B"], []string{""}) ||
		header.Get("Accept") != "text/csv" {
		t.Errorf("%v %v", header, err)
	}
	for _, bad := range []string{"X-A", "Host: secret", "bad name: secret", "X: secret\nb", ": secret"} {
		_, err := ParseHeaders([]string{bad})
		if clierr.CodeOf(err) != clierr.Usage || contains(err.Error(), "secret") {
			t.Errorf("%q: %v", bad, err)
		}
	}
}
