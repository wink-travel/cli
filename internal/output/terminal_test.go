package output

import (
	"encoding/json"
	"reflect"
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

func assertTerminalYAMLKeeps(t *testing.T, data map[string]any) {
	t.Helper()
	got := render(t, true, Options{Format: YAML}, data)
	if strings.ContainsAny(got, raw) {
		t.Errorf("raw characters on the terminal: %.200q", got)
	}
	var decoded map[string]any
	if err := yaml.Unmarshal([]byte(got), &decoded); err != nil {
		t.Errorf("%.80q: not YAML: %v: %.200q", data, err, got)
		return
	}
	if !reflect.DeepEqual(decoded, data) {
		t.Errorf("data changed: got %.200q, want %.200q", decoded, data)
	}
}

// Taking a character out after encoding would change what the rest means, so each of these has to
// survive as it is.
func TestYAMLOnATerminalEscapesUnsafeCharactersWithoutLosingThem(t *testing.T) {
	const u = "\u202e"
	for _, value := range []string{
		u + "[x", u + "- x", u + "*x", u + "@x", u + "'x", "x:" + u + " y", u + " a\nb", u + "true", u + "123",
		u + "null", u + "# c", u + "&x y", "x " + u, u + " x", u, "a\tb" + u, "a\\" + u + "\"q\"", hostile,
	} {
		assertTerminalYAMLKeeps(t, map[string]any{"v": value})
		assertTerminalYAMLKeeps(t, map[string]any{value: "v"})
	}
	assertTerminalYAMLKeeps(t, map[string]any{"a": "1", "a" + u: "2"})
	// Long enough that the encoder has to flush and fold more than once.
	assertTerminalYAMLKeeps(t, map[string]any{"long": strings.Repeat("é"+hostile+" ", 2000)})
	assertTerminalYAMLKeeps(t, map[string]any{"block": "tab\there\nsecond line", "nested": []any{map[string]any{"k": hostile}}})
}

func TestPipedJSONAndYAMLAreUnchanged(t *testing.T) {
	for _, f := range []Format{JSON, YAML} {
		if got := render(t, false, Options{Format: f}, hostile); !strings.Contains(got, "\u202e") {
			t.Errorf("%s piped = %q", f, got)
		}
	}
}
