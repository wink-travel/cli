package generate

import (
	"encoding/json"
	"fmt"
)

// uploadOf reads the multipart body of an upload: exactly one part, which is a file or a list of files.
// Any other shape is an error, so that a change of a spec is noticed and not misread.
func uploadOf(schemas map[string]json.RawMessage, raw rawOperation) (part string, many bool, err error) {
	var media struct{ Schema json.RawMessage }
	content := raw.Body.Content["multipart/form-data"]
	if json.Unmarshal(content, &media) != nil || len(media.Schema) == 0 {
		return "", false, fmt.Errorf("its upload has no schema, so wink cannot tell which part holds the files")
	}
	top, err := resolve(schemas, media.Schema)
	if err != nil {
		return "", false, fmt.Errorf("the upload: %w", err)
	}
	properties, err := orderedProperties(top.Properties)
	if err != nil {
		return "", false, err
	}
	if len(properties) != 1 {
		return "", false, fmt.Errorf("its upload has %d parts, and wink sends exactly one file or list of files", len(properties))
	}
	p := properties[0]
	field, err := resolve(schemas, p.schema)
	if err != nil {
		return "", false, fmt.Errorf("the upload part %q: %w", p.name, err)
	}
	many = field.kind() == "array"
	if many {
		if field, err = resolve(schemas, field.Items); err != nil {
			return "", false, fmt.Errorf("the upload part %q: %w", p.name, err)
		}
	}
	if field.kind() != "string" || field.Format != "binary" {
		return "", false, fmt.Errorf("the upload part %q is not a file or a list of files", p.name)
	}
	return p.name, many, nil
}
