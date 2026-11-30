package specs

import (
	"maps"
	"slices"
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
	for group, spec := range loaded {
		if spec.Version != source.Version {
			t.Errorf("%s is of version %s, not %s", group, spec.Version, source.Version)
		}
	}
}
