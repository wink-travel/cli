package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

// normalize turns data into maps, slices, strings, bools, nil and json.Number, so that every format
// sees the same field names and numbers keep all their digits.
func normalize(data any) (any, error) {
	if v := reflect.ValueOf(data); v.Kind() == reflect.Slice && v.IsNil() {
		return []any{}, nil
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encoding the result: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var normalized any
	if err := decoder.Decode(&normalized); err != nil {
		return nil, fmt.Errorf("decoding the result: %w", err)
	}
	return normalized, nil
}
