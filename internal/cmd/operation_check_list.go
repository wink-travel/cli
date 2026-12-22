package cmd

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// listSchema is the part of the JSON Schema of a list body that the check reads.
type listSchema struct {
	Type  string      `json:"type"`
	Items *itemSchema `json:"items"`
}

// itemSchema is the schema of one item of a list body.
type itemSchema struct {
	Type       string                    `json:"type"`
	Properties map[string]propertySchema `json:"properties"`
	Required   []string                  `json:"required"`
	AllOf      []json.RawMessage         `json:"allOf"`
	AnyOf      []json.RawMessage         `json:"anyOf"`
	OneOf      []json.RawMessage         `json:"oneOf"`
}

// propertySchema is the schema of one field of an item.
type propertySchema struct {
	Type string   `json:"type"`
	Enum []string `json:"enum"`
}

// composed says that the item is built from other schemas, which the check does not follow.
func (s itemSchema) composed() bool { return len(s.AllOf)+len(s.AnyOf)+len(s.OneOf) > 0 }

// checkListBody refuses a list body that the schema of the operation says the platform would not take:
// anything but a JSON array, and an item that has a required field missing or null, a plain field of
// another type, a text outside the allowed values, or a field the schema does not know. It looks at
// the top level of each item only. A message names the items and fields, never their values.
func checkListBody(o operation.Operation, body []byte) error {
	var schema listSchema
	if json.Unmarshal([]byte(o.BodySchema), &schema) != nil || schema.Type != "array" {
		return nil
	}
	var items []json.RawMessage
	if trimmed := bytes.TrimSpace(body); len(trimmed) == 0 || trimmed[0] != '[' || json.Unmarshal(trimmed, &items) != nil {
		return clierr.Usagef("the body is not what the platform takes: it must be a JSON array (wink api sends a body as it is)")
	}
	if schema.Items == nil {
		return nil
	}
	var failures []string
	unknown := false
	for i, raw := range items {
		found, isUnknown := mistakesInItem(*schema.Items, raw)
		unknown = unknown || isUnknown
		for _, f := range found {
			failures = append(failures, "item "+strconv.Itoa(i)+": "+f)
		}
	}
	return refusal(failures, unknown)
}

// mistakesInItem lists what is wrong with one item of a list body, and whether a field is not known.
func mistakesInItem(schema itemSchema, raw json.RawMessage) (failures []string, unknown bool) {
	if schema.composed() {
		return nil, false
	}
	var given map[string]json.RawMessage
	if schema.Type != "" && schema.Type != "object" || len(schema.Properties) == 0 {
		if wrong := mistakeInType(schema.Type, nil, raw); wrong != "" {
			failures = append(failures, "must be "+wrong)
		}
		return failures, false
	}
	if json.Unmarshal(raw, &given) != nil || given == nil {
		return []string{"must be an object"}, false
	}
	for _, name := range schema.Required {
		if value, has := given[name]; !has || string(value) == "null" {
			failures = append(failures, shownName(name)+" is required")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(schema.Properties)) {
		if value, has := given[name]; has && string(value) != "null" {
			if wrong := mistakeInType(schema.Properties[name].Type, schema.Properties[name].Enum, value); wrong != "" {
				failures = append(failures, shownName(name)+" must be "+wrong)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if _, known := schema.Properties[name]; !known {
			failures = append(failures, shownName(name)+" is not a field of this body")
			unknown = true
		}
	}
	return failures, unknown
}

// mistakeInType says what a value must be when it is not that, or is empty when it is fine. A type that
// is not plain (an object, a list) is left to the platform.
func mistakeInType(kind string, values []string, value json.RawMessage) string {
	field := operation.Field{Values: values}
	switch kind {
	case "integer":
		field.Kind = operation.Integer
	case "number":
		field.Kind = operation.Number
	case "boolean":
		field.Kind = operation.Boolean
	case "string":
		field.Kind = operation.Text
	default:
		return ""
	}
	return mistakeIn(field, bytes.TrimSpace(value))
}

// refusal is the usage error for the failures a check found, or nil when there are none.
func refusal(failures []string, unknown bool) error {
	if len(failures) == 0 {
		return nil
	}
	if more := len(failures) - mostFailures; more > 0 {
		failures = append(failures[:mostFailures], "and "+strconv.Itoa(more)+" more")
	}
	message := "the body is not what the platform takes: " + strings.Join(failures, "; ")
	if unknown {
		message += " (wink api sends a body as it is)"
	}
	return clierr.Usagef("%s", message)
}
