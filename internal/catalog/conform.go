package catalog

import (
	"encoding/json"
	"fmt"
	"slices"
)

var (
	// stringKeywords hold a text.
	stringKeywords = []string{"title", "description", "format"}
	types          = []string{"object", "array", "string", "integer", "number", "boolean", "null"}
)

// Conforms checks a schema against the meta-schema of the dialect, for the keywords that the
// catalog writes: any other keyword is refused, so a misspelled one cannot slip through. It is a
// check of shape, not a validator of documents.
func Conforms(schema Schema) error {
	raw, err := json.Marshal(schema)
	if err != nil {
		return fmt.Errorf("the schema is not JSON: %w", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	if doc["$schema"] != Dialect {
		return fmt.Errorf("$schema must be %s", Dialect)
	}
	return conformsTo(doc, "#", true)
}

func conformsTo(schema map[string]any, at string, root bool) error {
	for key, value := range schema {
		here := at + "/" + key
		var err error
		switch {
		case key == "$schema":
			if !root {
				err = fmt.Errorf("only the root has $schema")
			}
		case slices.Contains(stringKeywords, key):
			if _, ok := value.(string); !ok {
				err = fmt.Errorf("must be a text")
			}
		case key == "type":
			if name, ok := value.(string); !ok || !slices.Contains(types, name) {
				err = fmt.Errorf("must be one of %v", types)
			}
		case key == "required":
			err = uniqueTexts(value, false)
		case key == "enum":
			err = uniqueTexts(value, true)
		case key == "properties":
			err = propertiesConform(value, here)
		case key == "items":
			err = subschemaConforms(value, here)
		case key == "additionalProperties":
			if _, isBool := value.(bool); !isBool {
				err = subschemaConforms(value, here)
			}
		default:
			err = fmt.Errorf("is not a keyword the catalog writes")
		}
		if err != nil {
			return fmt.Errorf("%s: %w", here, err)
		}
	}
	return nil
}

func subschemaConforms(value any, at string) error {
	schema, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("must be a schema")
	}
	return conformsTo(schema, at, false)
}

func propertiesConform(value any, at string) error {
	properties, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("must be an object")
	}
	for name, one := range properties {
		if err := subschemaConforms(one, at+"/"+name); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// uniqueTexts checks an array of texts with no repeats, which must not be empty when nonEmpty.
func uniqueTexts(value any, nonEmpty bool) error {
	list, ok := value.([]any)
	if !ok {
		return fmt.Errorf("must be a list of texts")
	}
	if nonEmpty && len(list) == 0 {
		return fmt.Errorf("must be a list of texts, at least one")
	}
	seen := map[string]bool{}
	for _, item := range list {
		text, ok := item.(string)
		if !ok || seen[text] {
			return fmt.Errorf("must be a list of different texts")
		}
		seen[text] = true
	}
	return nil
}
