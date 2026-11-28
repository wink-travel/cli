package output

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

var listFixture = json.RawMessage(`[
	{"id":9007199254740993,"name":"<a&b>","price":1.50,"active":true,"note":null},
	{"id":18446744073709551616,"name":"true","price":2,"active":false,"note":"x"}
]`)

var objectFixture = json.RawMessage(`{"id":9007199254740993,"name":"Hotel Example","tags":["a","b"],"owner":{"name":"o"}}`)

func testIO(tty bool, env map[string]string) (IO, *bytes.Buffer) {
	var out bytes.Buffer
	return IO{Out: &out, Err: &out, TTY: tty, Getenv: func(k string) string { return env[k] }}, &out
}

func render(t *testing.T, tty bool, o Options, data any) string {
	t.Helper()
	io, out := testIO(tty, nil)
	if err := Render(io, o, Result{Data: data}); err != nil {
		t.Fatalf("render: %v", err)
	}
	return out.String()
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join("testdata", name+".golden")) //nolint:gosec // names come from the tests
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s:\n got: %q\nwant: %q", name, got, want)
	}
}

func goldenFormats(t *testing.T, formats ...Format) {
	t.Helper()
	for _, f := range formats {
		assertGolden(t, "list_"+string(f), render(t, false, Options{Format: f}, listFixture))
		assertGolden(t, "object_"+string(f), render(t, false, Options{Format: f}, objectFixture))
	}
}

func TestRenderGoldenStructured(t *testing.T) { goldenFormats(t, JSON, YAML) }

func TestNilSliceIsEmptyList(t *testing.T) {
	var s []struct{ Name string }
	if got := render(t, false, Options{}, s); got != "[]\n" {
		t.Errorf("got %q", got)
	}
}
