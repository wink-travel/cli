package generate

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

// shape is the part of a schema that says how to write a value, in the keywords of the catalog.
type shape struct {
	AdditionalProperties *shape            `json:"additionalProperties,omitempty"`
	Enum                 []string          `json:"enum,omitempty"`
	Format               string            `json:"format,omitempty"`
	Items                *shape            `json:"items,omitempty"`
	Properties           map[string]*shape `json:"properties,omitempty"`
	Required             []string          `json:"required,omitempty"`
	Type                 string            `json:"type,omitempty"`
}

// shapeFieldOf is the shape of the body field name as the table records it, or false when the spec
// says nothing certain about it.
func shapeFieldOf(schemas map[string]json.RawMessage, name string, raw json.RawMessage) (operation.Shape, bool, error) {
	written, err := writtenShape(schemas, raw)
	if err != nil || written == "" {
		return operation.Shape{}, false, err
	}
	return operation.Shape{Name: name, Schema: written}, true, nil
}

// writtenShape is the shape of raw as JSON, or empty when the spec says nothing certain about it.
func writtenShape(schemas map[string]json.RawMessage, raw json.RawMessage) (string, error) {
	s, err := shapeOf(schemas, raw, nil)
	if err != nil {
		return "", err
	}
	written, err := json.Marshal(s)
	if err != nil || string(written) == "{}" {
		return "", err
	}
	return string(written), nil
}

// shapeOf reads raw, following $refs. seen are the $refs above it: one that comes round again is
// given by its type alone, which is what ends the walk.
func shapeOf(schemas map[string]json.RawMessage, raw json.RawMessage, seen []string) (*shape, error) {
	var ref struct {
		Ref string `json:"$ref"`
	}
	if err := json.Unmarshal(raw, &ref); err != nil {
		return nil, fmt.Errorf("a schema cannot be read: %w", err)
	}
	n, err := resolve(schemas, raw)
	if err != nil {
		return nil, err
	}
	s := &shape{Type: n.kind()}
	if s.Type == "string" {
		s.Format = n.Format
		if values, err := allowed(n.Enum); err == nil {
			s.Enum = values
		}
	}
	name := strings.TrimPrefix(ref.Ref, schemaPrefix)
	if name != "" && slices.Contains(seen, name) {
		return s, nil
	}
	return s, s.fill(schemas, n, append(slices.Clip(seen), name))
}

// readOnly reports a member the platform fills in, said beside its $ref or by the schema it names.
func readOnly(schemas map[string]json.RawMessage, raw json.RawMessage) (bool, error) {
	var beside struct {
		ReadOnly bool `json:"readOnly"`
	}
	if err := json.Unmarshal(raw, &beside); err != nil {
		return false, fmt.Errorf("a schema cannot be read: %w", err)
	}
	n, err := resolve(schemas, raw)
	return beside.ReadOnly || n.ReadOnly, err
}

// fill adds to s what n says about the items and the members of a value.
func (s *shape) fill(schemas map[string]json.RawMessage, n node, seen []string) error {
	var err error
	if len(n.Items) > 0 {
		if s.Items, err = shapeOf(schemas, n.Items, seen); err != nil {
			return err
		}
	}
	// A boolean says only whether there may be other keys, which is no structure.
	if len(n.AdditionalProperties) > 0 && n.AdditionalProperties[0] == '{' {
		if s.AdditionalProperties, err = shapeOf(schemas, n.AdditionalProperties, seen); err != nil {
			return err
		}
	}
	properties, err := orderedProperties(n.Properties)
	if err != nil || len(properties) == 0 {
		return err
	}
	s.Properties = map[string]*shape{}
	for _, p := range properties {
		computed, err := readOnly(schemas, p.schema)
		if err != nil {
			return err
		}
		if computed {
			continue
		}
		if s.Properties[p.name], err = shapeOf(schemas, p.schema, seen); err != nil {
			return err
		}
	}
	for _, name := range n.Required {
		if s.Properties[name] != nil && !slices.Contains(s.Required, name) {
			s.Required = append(s.Required, name)
		}
	}
	return nil
}
