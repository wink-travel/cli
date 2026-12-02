package cmd

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// addFieldOptions makes an option of each plain field of the body. None is required for cobra: what the
// schema requires is checked on the body that --data and the options make together.
func addFieldOptions(command *cobra.Command, o operation.Operation) {
	flags := command.Flags()
	for _, f := range o.Fields {
		usage := "field " + f.Name + " of the body: " + kindWords[f.Kind]
		if len(f.Values) > 0 {
			usage += "; one of " + strings.Join(f.Values, ", ")
		}
		if slices.Contains(o.Required, f.Name) {
			usage += " (required)"
		}
		switch f.Kind {
		case operation.Integer:
			flags.Int64(f.Label, 0, usage)
		case operation.Number:
			flags.Float64(f.Label, 0, usage)
		case operation.Boolean:
			flags.Bool(f.Label, false, usage)
		default:
			flags.String(f.Label, "", usage)
		}
	}
}

// mergedBody is the body of the request: what --data gives, with the fields given as options set over
// it. Without an option it is what --data gave, untouched. A message never quotes a value.
func mergedBody(cmd *cobra.Command, o operation.Operation, data []byte) ([]byte, error) {
	var given []operation.Field
	for _, f := range o.Fields {
		if cmd.Flags().Changed(f.Label) {
			given = append(given, f)
		}
	}
	switch {
	case len(given) == 0 && data == nil && o.Body == operation.RequiredBody && len(o.Fields) > 0:
		return nil, clierr.Usagef("this command needs a body: give --%s, or options for its fields (see --help)", dataOption)
	case len(given) == 0:
		return data, nil
	}
	body := map[string]json.RawMessage{}
	if data != nil {
		if trimmed := bytes.TrimSpace(data); trimmed[0] != '{' || json.Unmarshal(trimmed, &body) != nil {
			return nil, clierr.Usagef("--%s must be a JSON object when it is given with options for the fields", dataOption)
		}
	}
	for _, f := range given {
		value, err := fieldValue(cmd, f)
		if err != nil {
			return nil, err
		}
		body[f.Name] = value
	}
	return encoded(body)
}

// encoded writes an object with its keys in order and without the escapes that HTML would want.
func encoded(body map[string]json.RawMessage) ([]byte, error) {
	out, err := plainJSON(body)
	if err != nil {
		return nil, clierr.Usagef("--%s does not hold a body that can be sent", dataOption)
	}
	return out, nil
}

// fieldValue is the value of a field option as JSON.
func fieldValue(cmd *cobra.Command, f operation.Field) (json.RawMessage, error) {
	flags := cmd.Flags()
	var value any
	switch f.Kind {
	case operation.Integer:
		value, _ = flags.GetInt64(f.Label)
	case operation.Number:
		number, _ := flags.GetFloat64(f.Label)
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, clierr.Usagef("--%s must be a number", f.Label)
		}
		value = number
	case operation.Boolean:
		value, _ = flags.GetBool(f.Label)
	default:
		text, _ := flags.GetString(f.Label)
		// An empty text is a value too: it can clear a field, unlike an empty query parameter.
		if text == "" && f.Kind == operation.Text && len(f.Values) == 0 {
			value = text
			break
		}
		checked, err := checkedText(operation.Query{Label: f.Label, Kind: f.Kind, Values: f.Values}, text)
		if err != nil {
			return nil, err
		}
		value = checked
	}
	return plainJSON(value)
}

// plainJSON writes a value as JSON without the escapes that HTML would want.
func plainJSON(value any) (json.RawMessage, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, clierr.Usagef("a value cannot be sent as JSON")
	}
	return bytes.TrimSpace(out.Bytes()), nil
}
