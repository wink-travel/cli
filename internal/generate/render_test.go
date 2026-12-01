package generate

import (
	"bytes"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wink-travel/cli/internal/operation"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func render(t *testing.T, operations []operation.Operation) map[string][]byte {
	t.Helper()
	files, err := Render(operations)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestRenderGolden(t *testing.T) {
	files := render(t, fixtureOperations())
	golden := func(name string) string { return filepath.Join("testdata", "golden", name+".txt") }
	want, err := filepath.Glob(golden("*"))
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		for name, content := range files {
			if err := os.WriteFile(golden(name), content, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	if len(want) != len(files) {
		t.Errorf("%d files, %d golden ones", len(files), len(want))
	}
	for name, content := range files {
		expected, err := os.ReadFile(golden(name))
		if err != nil || !bytes.Equal(content, expected) {
			t.Errorf("%s differs from its golden file (%v):\n%s", name, err, content)
		}
	}
}

// many is operations of two groups, enough for several files each.
func many() []operation.Operation {
	var operations []operation.Operation
	for _, group := range []string{"one-group", "two"} {
		for i := range 100 {
			o := fixtureOperations()[6]
			o.Group, o.Verb = group, fmt.Sprintf("v%03d", i)
			o.Long = "A \"quoted\" line\nand another ` one."
			operations = append(operations, o)
		}
	}
	return operations
}

func TestRenderSplits(t *testing.T) {
	files := render(t, many())
	if len(files) < 6 || files["one_group_1.go"] == nil || files["one_group_2.go"] == nil || files["two_1.go"] == nil {
		t.Fatalf("%v", slices.Sorted(maps.Keys(files)))
	}
	entries := 0
	for name, content := range files {
		if lines := bytes.Count(content, []byte("\n")); lines >= 400 {
			t.Errorf("%s has %d lines", name, lines)
		}
		if !bytes.HasPrefix(content, []byte(header)) {
			t.Errorf("%s is not marked as generated", name)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), name, content, parser.AllErrors); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		entries += bytes.Count(content, []byte("Group:"))
	}
	if entries != 200 {
		t.Errorf("%d entries", entries)
	}
}

func TestRenderIsStable(t *testing.T) {
	first, second := render(t, many()), render(t, many())
	if !maps.EqualFunc(first, second, bytes.Equal) {
		t.Error("two renders differ")
	}
}
