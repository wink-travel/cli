package generate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// mostColumns is the most that a table shows by default.
const mostColumns = 8

// schemaPrefix is where the schemas that a $ref may name are.
const schemaPrefix = "#/components/schemas/"

// followed is the most $refs that are followed one after the other: more is a loop.
const followed = 16

// pageFields are the integers that make an object a Spring page, next to its array content.
var pageFields = []string{"number", "size", "totalPages", "totalElements"}

// node is the part of a schema that the answer is read from.
type node struct {
	Ref      string `json:"$ref"`
	Type     json.RawMessage
	Format   string
	ReadOnly bool
	// Nullable is the OpenAPI 3.0 way to say that a value may be null.
	Nullable   bool
	Enum       []json.RawMessage
	Items      json.RawMessage
	Properties json.RawMessage
	Required   []string
	AllOf      json.RawMessage
	OneOf      json.RawMessage
	AnyOf      json.RawMessage
	// AdditionalProperties is present when a body may hold keys that Properties does not list.
	AdditionalProperties json.RawMessage
}

// kind is the type of a schema, as typeName reads it.
func (n node) kind() string { return typeName(n.Type) }

// typeName is the one type that a "type" keyword names: "" when it names none, or more than one besides
// null (OpenAPI 3.1 writes a nullable string as ["string", "null"]).
func typeName(written json.RawMessage) string {
	var one string
	if json.Unmarshal(written, &one) == nil {
		return one
	}
	var several []string
	if json.Unmarshal(written, &several) != nil {
		return ""
	}
	several = slices.DeleteFunc(several, func(t string) bool { return t == "null" })
	if len(several) != 1 {
		return ""
	}
	return several[0]
}

// nullable reports a value that may be null: a type written as a list that has null in it, or nullable.
func (n node) nullable() bool {
	var several []string
	return n.Nullable || json.Unmarshal(n.Type, &several) == nil && slices.Contains(several, "null")
}

// property is a member of a schema's properties, in the order of the document.
type property struct {
	name   string
	schema json.RawMessage
}

// answer is what the table keeps of the answer of an operation.
type answer struct {
	// paged is set when the answer is a page of a list, or holds one as "page".
	paged, nested bool
	// columns are the plain fields of one item, which a table shows by default.
	columns []string
}

// answerOf reads the answer of an operation, the 200 of application/json. An answer that is no list
// gives the zero value. A $ref that cannot be followed is an error: the table would quietly lack
// columns.
func answerOf(schemas map[string]json.RawMessage, raw rawOperation) (answer, error) {
	media, has := raw.Responses["200"].Content["application/json"]
	if !has || len(media.Schema) == 0 {
		return answer{}, nil
	}
	top, err := resolve(schemas, media.Schema)
	if err != nil {
		return answer{}, err
	}
	found, items, err := listOf(schemas, top)
	if err != nil || len(items) == 0 {
		// A page whose items are not described is still a page to follow, only without columns.
		return found, err
	}
	found.columns, err = plainFields(schemas, items)
	return found, err
}

// resolve follows $refs until a schema is reached.
func resolve(schemas map[string]json.RawMessage, raw json.RawMessage) (node, error) {
	for range followed {
		var n node
		if err := json.Unmarshal(raw, &n); err != nil {
			return node{}, fmt.Errorf("a schema cannot be read: %w", err)
		}
		if n.Ref == "" {
			return n, nil
		}
		name, local := strings.CutPrefix(n.Ref, schemaPrefix)
		next, found := schemas[name]
		switch {
		case !local:
			return node{}, fmt.Errorf("the schema %s is not in components, which the generator does not follow", n.Ref)
		case !found:
			return node{}, fmt.Errorf("the schema %s is not in the spec", n.Ref)
		}
		raw = next
	}
	return node{}, errors.New("a chain of $refs loops")
}

// listOf returns the schema of one item of a list answer, and whether the list is a page. A schema that
// is no list gives none.
func listOf(schemas map[string]json.RawMessage, top node) (answer, json.RawMessage, error) {
	if top.kind() == "array" {
		return answer{}, top.Items, nil
	}
	members, err := membersOf(top)
	if err != nil {
		return answer{}, nil, err
	}
	if _, has := members["content"]; has {
		paged, items, err := pageOfList(schemas, members)
		return answer{paged: paged}, items, err
	}
	// A grid holds its page as "page", next to members such as "list" or "funds".
	inner, has := members["page"]
	if !has {
		return answer{}, nil, nil
	}
	page, err := resolve(schemas, inner)
	if err != nil {
		return answer{}, nil, err
	}
	if members, err = membersOf(page); err != nil {
		return answer{}, nil, err
	}
	paged, items, err := pageOfList(schemas, members)
	return answer{paged: paged, nested: paged}, items, err
}

// membersOf are the properties of a schema by name.
func membersOf(n node) (map[string]json.RawMessage, error) {
	properties, err := orderedProperties(n.Properties)
	if err != nil {
		return nil, err
	}
	members := map[string]json.RawMessage{}
	for _, p := range properties {
		members[p.name] = p.schema
	}
	return members, nil
}

// pageOfList reports whether members are those of a page, and returns the schema of one of its items.
func pageOfList(schemas, members map[string]json.RawMessage) (bool, json.RawMessage, error) {
	content, has := members["content"]
	if !has {
		return false, nil, nil
	}
	list, err := resolve(schemas, content)
	if err != nil || list.kind() != "array" {
		return false, nil, err
	}
	for _, name := range pageFields {
		field, has := members[name]
		if !has {
			return false, nil, nil
		}
		n, err := resolve(schemas, field)
		if err != nil {
			return false, nil, err
		}
		if n.kind() != "integer" {
			return false, nil, nil
		}
	}
	return true, list.Items, nil
}

// identifying are the fields that tell one row from another, in the order a table puts them first.
var identifying = []string{"id", "identifier", "name", "title", "status"}

// plainFields are the fields of an item that hold one value, the identifying ones first, at most
// mostColumns. An item with no identifying field has none: its first fields, in the order of a
// generated schema, would not say what a row is.
func plainFields(schemas map[string]json.RawMessage, item json.RawMessage) ([]string, error) {
	n, err := resolve(schemas, item)
	if err != nil {
		return nil, err
	}
	properties, err := orderedProperties(n.Properties)
	if err != nil {
		return nil, err
	}
	var plain []string
	for _, p := range properties {
		field, err := resolve(schemas, p.schema)
		if err != nil {
			return nil, fmt.Errorf("the field %q: %w", p.name, err)
		}
		if slices.Contains([]string{"string", "integer", "number", "boolean"}, field.kind()) {
			plain = append(plain, p.name)
		}
	}
	var columns []string
	for _, first := range identifying {
		if i := slices.Index(plain, first); i >= 0 {
			columns = append(columns, first)
			plain = slices.Delete(plain, i, i+1)
		}
	}
	if len(columns) == 0 {
		return nil, nil
	}
	columns = append(columns, plain...)
	return columns[:min(len(columns), mostColumns)], nil
}

// orderedProperties reads the members of a "properties" object in the order the document has them,
// which a Go map would lose.
func orderedProperties(raw json.RawMessage) ([]property, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, errors.New("the properties of a schema are not an object")
	}
	var found []property
	for decoder.More() {
		key, err := decoder.Token()
		name, isName := key.(string)
		if err != nil || !isName {
			return nil, errors.New("the properties of a schema cannot be read")
		}
		var schema json.RawMessage
		if err := decoder.Decode(&schema); err != nil {
			return nil, err
		}
		found = append(found, property{name: name, schema: schema})
	}
	return found, nil
}
