package generate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/wink-travel/cli/internal/operation"
)

// body is what the generator reads of a JSON request body.
type body struct {
	fields []operation.Field
	others []string
	shapes []operation.Shape
	// schema is the shape of a body that is not an object.
	schema   string
	required []string
	checked  bool
}

// fieldKinds are the types of a field that an option can hold.
var fieldKinds = map[string]operation.Kind{
	"string": operation.Text, "integer": operation.Integer, "number": operation.Number, "boolean": operation.Boolean,
}

// bodyFieldsOf reads the JSON body of an operation: its plain top-level fields, which get an option
// unless their label is among taken, and the other names. A body that is not an object has none:
// its whole shape is kept instead. A $ref that cannot be followed is an error.
func bodyFieldsOf(schemas map[string]json.RawMessage, raw rawOperation, taken []string) (body, error) {
	if raw.Body == nil {
		return body{}, nil
	}
	var media struct{ Schema json.RawMessage }
	if content, has := raw.Body.Content["application/json"]; !has || json.Unmarshal(content, &media) != nil || len(media.Schema) == 0 {
		return body{}, nil
	}
	top, err := resolve(schemas, media.Schema)
	if err != nil {
		return body{}, fmt.Errorf("the request body: %w", err)
	}
	if kind := top.kind(); kind != "object" && kind != "" {
		whole, err := writtenShape(schemas, media.Schema)
		if err != nil {
			return body{}, fmt.Errorf("the request body: %w", err)
		}
		return body{schema: whole}, nil
	}
	properties, err := orderedProperties(top.Properties)
	if err != nil || len(properties) == 0 {
		return body{}, err
	}
	found := body{required: top.Required,
		checked: len(top.AllOf) == 0 && len(top.OneOf) == 0 && len(top.AnyOf) == 0 && closed(top)}
	used := slices.Clone(taken)
	for _, p := range properties {
		field, err := resolve(schemas, p.schema)
		if err != nil {
			return body{}, fmt.Errorf("the field %q: %w", p.name, err)
		}
		f, plain := fieldOf(p.name, field)
		if !plain || slices.Contains(used, f.Label) {
			found.others = append(found.others, p.name)
			s, known, err := shapeFieldOf(schemas, p.name, p.schema)
			if err != nil {
				return body{}, fmt.Errorf("the field %q: %w", p.name, err)
			}
			if known {
				found.shapes = append(found.shapes, s)
			}
			continue
		}
		used = append(used, f.Label)
		found.fields = append(found.fields, f)
	}
	return found, nil
}

// closed reports a schema that allows no key besides its properties.
func closed(n node) bool {
	return len(n.AdditionalProperties) == 0 || string(bytes.TrimSpace(n.AdditionalProperties)) == "false"
}

// fieldOf is a plain field of a body, or false when no option can hold it.
func fieldOf(name string, n node) (operation.Field, bool) {
	kind, plain := fieldKinds[n.kind()]
	f := operation.Field{Name: name, Label: kebab(name), Kind: kind}
	if !plain || !nameShape.MatchString(f.Label) {
		return f, false
	}
	if kind != operation.Text {
		return f, true
	}
	values, err := allowed(n.Enum)
	switch {
	case err != nil:
		return f, false
	case len(values) > 0:
		f.Values = values
	case n.Format == "date":
		f.Kind = operation.Date
	case n.Format == "date-time":
		f.Kind = operation.DateTime
	}
	return f, true
}

// takenLabels are the option names an operation has before its body: those wink has, and its path
// and query.
func takenLabels(o operation.Operation) []string {
	taken := slices.Concat(reservedFlags, ownOptions)
	if o.Positional.Label != "" {
		taken = append(taken, o.Positional.Label)
	}
	for _, p := range o.Flags {
		taken = append(taken, p.Label)
	}
	for _, q := range o.Query {
		taken = append(taken, q.Label)
	}
	return taken
}
