package generate

import (
	"strings"
	"testing"
)

// The specs nest well past a handful of levels, and a cut would read as a free-form value.
func TestBodyShapeKeepsDeepMembers(t *testing.T) {
	const levels = 20
	inner := strings.Repeat(`{"type":"object","properties":{"in":`, levels) + `{"type":"integer"}` + strings.Repeat("}}", levels)
	got := shapes(sentBy(t, sending(`{"type":"object","properties":{"deep":`+inner+`}}`, "")))["deep"]
	if !strings.Contains(got, `"in":{"type":"integer"}`) {
		t.Errorf("the innermost member is lost: %s", got)
	}
}

// What the platform computes is not something to write.
func TestBodyShapeLeavesReadOnlyMembersOut(t *testing.T) {
	body := `{"type":"object","properties":{"owner":{"type":"object","required":["id","name"],"properties":{"name":{"type":"string"},
"id":{"type":"string","readOnly":true},"seen":{"$ref":"#/components/schemas/Stamp"},"made":{"$ref":"#/components/schemas/Text","readOnly":true}}}}}`
	components := `"Stamp":{"type":"string","readOnly":true},"Text":{"type":"string"}`
	got := shapes(sentBy(t, sending(body, components)))["owner"]
	want := `{"properties":{"name":{"type":"string"}},"required":["name"],"type":"object"}`
	if got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}
