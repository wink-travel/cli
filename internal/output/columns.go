package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// leading are the fields shown first; the rest are alphabetical.
var leading = []string{"id", "name"}

func orderKeys(keys map[string]bool) []string {
	var ordered []string
	for _, key := range leading {
		if keys[key] {
			ordered = append(ordered, key)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		if !slices.Contains(leading, key) {
			ordered = append(ordered, key)
		}
	}
	return ordered
}

// objects returns the items as objects, or false when any item is something else.
func objects(items []any) ([]map[string]any, bool) {
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			return nil, false
		}
		result = append(result, object)
	}
	return result, true
}

func isNested(value any) bool {
	switch value.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

// selectColumns returns the requested columns, or else the defaults that some row has, or else the
// fields that hold a plain value in any row.
func selectColumns(rows []map[string]any, requested, defaults []string) ([]string, error) {
	all, scalar := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		for key, value := range row {
			all[key] = true
			if !isNested(value) {
				scalar[key] = true
			}
		}
	}
	if len(requested) == 0 {
		if shown := slices.DeleteFunc(slices.Clone(defaults), func(name string) bool { return !all[name] }); len(shown) > 0 {
			return shown, nil
		}
		// Nested fields are hidden to keep rows short, unless there is nothing else to show.
		if len(scalar) == 0 {
			return orderKeys(all), nil
		}
		return orderKeys(scalar), nil
	}
	for _, name := range requested {
		if !all[name] {
			return nil, unknownColumn(name, orderKeys(all))
		}
	}
	return requested, nil
}

func unknownColumn(name string, available []string) error {
	return clierr.Usagef("unknown column %q: available columns are %s", name, Sanitize(strings.Join(available, ", ")))
}

// cell is the one-line, terminal-safe form of a value.
func cell(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return Sanitize(v)
	case map[string]any, []any:
		var encoded bytes.Buffer
		// The value came from decoding JSON, so encoding it cannot fail.
		_ = writeJSON(&encoded, v, false)
		return Sanitize(strings.TrimSuffix(encoded.String(), "\n"))
	case json.Number:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

// grid lays data out as a header and rows. An empty header means data is a single value.
func grid(data any, requested, defaults []string) (header []string, rows [][]string, err error) {
	switch v := data.(type) {
	case []any:
		return listGrid(v, requested, defaults)
	case map[string]any:
		return objectGrid(v, requested)
	default:
		return nil, [][]string{{cell(v)}}, nil
	}
}

func listGrid(items []any, requested, defaults []string) ([]string, [][]string, error) {
	if len(items) == 0 {
		return nil, nil, nil
	}
	records, ok := objects(items)
	if !ok {
		if len(requested) > 0 {
			return nil, nil, clierr.Usagef("--columns needs a list of objects")
		}
		rows := make([][]string, len(items))
		for i, item := range items {
			rows[i] = []string{cell(item)}
		}
		return []string{"VALUE"}, rows, nil
	}
	columns, err := selectColumns(records, requested, defaults)
	if err != nil || len(columns) == 0 {
		return nil, nil, err
	}
	header := make([]string, len(columns))
	for i, column := range columns {
		header[i] = strings.ToUpper(Sanitize(column))
	}
	rows := make([][]string, len(records))
	for i, record := range records {
		row := make([]string, len(columns))
		for j, column := range columns {
			row[j] = cell(record[column])
		}
		rows[i] = row
	}
	return header, rows, nil
}

// objectGrid has one row per field, nested ones included.
func objectGrid(object map[string]any, requested []string) ([]string, [][]string, error) {
	if len(object) == 0 {
		return nil, nil, nil
	}
	all := map[string]bool{}
	for key := range object {
		all[key] = true
	}
	keys := orderKeys(all)
	if len(requested) > 0 {
		for _, name := range requested {
			if !all[name] {
				return nil, nil, unknownColumn(name, keys)
			}
		}
		keys = requested
	}
	rows := make([][]string, len(keys))
	for i, key := range keys {
		rows[i] = []string{Sanitize(key), cell(object[key])}
	}
	return []string{"KEY", "VALUE"}, rows, nil
}
