package catalog

import (
	"encoding/json"
	"maps"

	"github.com/wink-travel/cli/internal/operation"
)

// Dialect is the JSON Schema dialect of every schema here.
const Dialect = "https://json-schema.org/draft/2020-12/schema"

// Schema is a JSON Schema, or a part of one.
type Schema map[string]any

// Argument is a word that follows the command and is not an option.
type Argument struct {
	Name     string
	Required bool
	// Many says that the argument is a list of words.
	Many bool
}

// Flag is an option of the command, without the global ones that every command takes.
type Flag struct {
	Name, Description string
	Kind              operation.Kind
	// Values are the allowed values, or none when any is allowed.
	Values   []string
	Required bool
}

// Body is the JSON body of a command.
type Body struct {
	// Fields are the plain top-level fields, and Others the other names of the top level.
	Fields           []operation.Field
	Others, Required []string
	// Shapes are the structures of those of Others that are known.
	Shapes []operation.Shape
	// Whole is the JSON Schema of a body that is not an object, which has none of the above.
	Whole string
	// Closed says that Fields and Others are all the names the body may have.
	Closed bool
	// Must says that the body cannot be left out.
	Must bool
}

// Input is what a person gives to a command.
type Input struct {
	Command, Description string
	Arguments            []Argument
	Flags                []Flag
	Body                 *Body
}

// InputSchema describes the input as an object with up to three parts: the arguments, the flags
// by name, and the body. A part that the command does not take is left out.
func InputSchema(in Input) Schema {
	properties := Schema{}
	var required []string
	if len(in.Arguments) > 0 {
		args := Schema{}
		var must []string
		for _, a := range in.Arguments {
			args[a.Name] = Schema{"type": "string"}
			if a.Many {
				args[a.Name] = Schema{"type": "array", "items": Schema{"type": "string"}}
			}
			if a.Required {
				must = append(must, a.Name)
			}
		}
		properties["arguments"] = group(args, must, true)
		if len(must) > 0 {
			required = append(required, "arguments")
		}
	}
	if len(in.Flags) > 0 {
		flags := Schema{}
		var must []string
		for _, f := range in.Flags {
			value := valueSchema(f.Kind, f.Values)
			if f.Description != "" {
				value["description"] = f.Description
			}
			flags[f.Name] = value
			if f.Required {
				must = append(must, f.Name)
			}
		}
		properties["flags"] = group(flags, must, true)
		if len(must) > 0 {
			required = append(required, "flags")
		}
	}
	if in.Body != nil {
		properties["body"] = bodySchema(*in.Body)
		if in.Body.Must {
			required = append(required, "body")
		}
	}
	schema := Schema{"$schema": Dialect, "title": "wink " + in.Command, "description": in.Description,
		"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

// group is an object schema with the given properties.
func group(properties Schema, required []string, closed bool) Schema {
	schema := Schema{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	if closed {
		schema["additionalProperties"] = false
	}
	return schema
}

func bodySchema(b Body) Schema {
	if b.Whole != "" {
		return shapeSchema(b.Whole)
	}
	properties := Schema{}
	for _, f := range b.Fields {
		properties[f.Name] = valueSchema(f.Kind, f.Values)
	}
	for _, name := range b.Others {
		properties[name] = Schema{}
	}
	for _, s := range b.Shapes {
		properties[s.Name] = shapeSchema(s.Schema)
	}
	return group(properties, b.Required, b.Closed)
}

// shapeSchema reads the schema of a shape. The generator writes it, so it is JSON; one that is not
// says nothing, as a field without a shape does.
func shapeSchema(written string) Schema {
	var s Schema
	if err := json.Unmarshal([]byte(written), &s); err != nil {
		return Schema{}
	}
	return s
}

// valueSchema describes one value of a kind.
func valueSchema(kind operation.Kind, values []string) Schema {
	one := Schema{"type": "string"}
	switch kind {
	case operation.Integer:
		one["type"] = "integer"
	case operation.Number:
		one["type"] = "number"
	case operation.Boolean:
		one["type"] = "boolean"
	case operation.Date:
		one["format"] = "date"
	case operation.DateTime:
		one["format"] = "date-time"
	}
	if len(values) > 0 {
		one["enum"] = append([]string(nil), values...)
	}
	if kind == operation.List {
		return Schema{"type": "array", "items": one}
	}
	return one
}

// pageFields are the integers of a page, next to its content.
var pageFields = []string{"number", "size", "totalElements", "totalPages"}

// OutputSchema describes the answer of an operation as far as the spec says: the item of a list has
// the fields that a table shows by default, whose types the generator does not keep, and a page
// has the usual counts. Where the answer holds the page under "page", only that is described, not
// the members next to it, such as "list" or "funds". It returns nil when the spec says nothing about
// the answer.
func OutputSchema(o operation.Operation) Schema {
	if !o.Paged && len(o.Columns) == 0 {
		return nil
	}
	item := Schema{"type": "object"}
	if len(o.Columns) > 0 {
		columns := Schema{}
		for _, c := range o.Columns {
			columns[c] = Schema{}
		}
		item["properties"] = columns
	}
	list := Schema{"type": "array", "items": item}
	schema := Schema{"$schema": Dialect}
	if !o.Paged {
		schema["type"], schema["items"] = "array", item
		return schema
	}
	properties := Schema{"content": list}
	for _, name := range pageFields {
		properties[name] = Schema{"type": "integer"}
	}
	page := Schema{"type": "object", "properties": properties, "required": []string{"content"}}
	if o.NestedPage {
		page = Schema{"type": "object", "properties": Schema{"page": page}, "required": []string{"page"}}
	}
	maps.Copy(schema, page)
	return schema
}
