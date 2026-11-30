package specs

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// The committed copy is what the generator reads: it must be whole, unedited and of one version.
func TestCommittedSpecs(t *testing.T) {
	source, loaded, err := Load("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(loaded)); !slices.Equal(got, Groups) {
		t.Fatalf("groups: %v", got)
	}
	if source.Base != DefaultBase {
		t.Errorf("fetched from %q", source.Base)
	}
	// Nothing else may be there: "make specs" would remove it, and nothing would have checked it.
	entries, err := os.ReadDir("../../specs")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".json")
		if !slices.Contains(systemFiles, e.Name()) && e.Name() != sourceName && !slices.Contains(Groups, name) {
			t.Errorf("specs/ holds %s", e.Name())
		}
	}
	for group, spec := range loaded {
		if spec.Version != source.Version {
			t.Errorf("%s is of version %s, not %s", group, spec.Version, source.Version)
		}
	}
}
