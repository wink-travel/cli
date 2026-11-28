package output

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

// Every short combination of the pieces that make a YAML encoder choose a style.
func TestYAMLRoundTripsAwkwardStrings(t *testing.T) {
	pieces := []string{"\t", "\n", " ", "a", "-", ":", "'", "\"", "]", "#", "\u202e", "\r"}
	values := []string{""}
	for range 4 {
		for _, prefix := range values[:len(values):len(values)] {
			for _, piece := range pieces {
				values = append(values, prefix+piece)
			}
		}
	}
	failures := 0
	for _, tty := range []bool{false, true} {
		for _, value := range values {
			got := render(t, tty, Options{Format: YAML}, map[string]any{"k": value, "n": []any{value}})
			var decoded struct {
				K string
				N []string
			}
			err := yaml.Unmarshal([]byte(got), &decoded)
			if err == nil && decoded.K == value && len(decoded.N) == 1 && decoded.N[0] == value {
				continue
			}
			if failures++; failures <= 5 {
				t.Errorf("terminal %v: %q came back as %q (%v) from %q", tty, value, decoded.K, err, got)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d failures", failures)
	}
}
