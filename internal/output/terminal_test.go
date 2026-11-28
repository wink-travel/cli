package output

import (
	"encoding/json"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// DEL, a C1 control (CSI) and a bidirectional override: none is escaped by encoding/json.
const hostile = "a\u007f\u009b31m\u202eb\u2066"

const raw = "\u007f\u009b\u202e\u2066"

func TestJSONOnATerminalEscapesUnsafeCharactersWithoutLosingThem(t *testing.T) {
	data := map[string]any{hostile: []any{hostile, "line\nbreak"}}
	got := render(t, true, Options{Format: JSON}, data)
	if strings.ContainsAny(got, raw) {
		t.Errorf("raw characters on the terminal: %q", got)
	}
	var decoded map[string][]string
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("not JSON: %v: %q", err, got)
	}
	if values := decoded[hostile]; len(values) != 2 || values[0] != hostile || values[1] != "line\nbreak" {
		t.Errorf("data changed: %q", decoded)
	}
	if !strings.Contains(got, "\n  ") {
		t.Errorf("layout lost: %q", got)
	}
}

func TestYAMLOnATerminalHasNoUnsafeCharacters(t *testing.T) {
	// Long enough that the encoder has to flush more than once.
	data := []any{map[string]any{hostile: strings.Repeat("é"+hostile+" ", 2000)}}
	got := render(t, true, Options{Format: YAML}, data)
	if strings.ContainsAny(got, raw) || strings.ContainsRune(got, '\ufffd') {
		t.Errorf("unsafe or damaged output")
	}
	var decoded []map[string]string
	if err := yaml.Unmarshal([]byte(got), &decoded); err != nil || len(decoded) != 1 {
		t.Fatalf("not YAML: %v", err)
	}
}

func TestPipedJSONAndYAMLAreUnchanged(t *testing.T) {
	for _, f := range []Format{JSON, YAML} {
		if got := render(t, false, Options{Format: f}, hostile); !strings.Contains(got, "\u202e") {
			t.Errorf("%s piped = %q", f, got)
		}
	}
}
