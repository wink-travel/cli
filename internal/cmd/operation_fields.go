package cmd

import (
	"bytes"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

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
		case operation.Boolean:
			flags.Bool(f.Label, false, usage)
		default:
			flags.String(f.Label, "", usage)
		}
		if len(f.Values) > 0 {
			completeValues(command, f.Label, f.Values...)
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
		// Merging writes the object again, which would silently replace what is not text in its keys.
		if !utf8.Valid(data) {
			return nil, clierr.Usagef("--%s is not UTF-8 text: it must be when it is given with options for the fields", dataOption)
		}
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
	case operation.Integer, operation.Number:
		number, err := decimal(f, flags)
		if err != nil {
			return nil, err
		}
		value = number
	case operation.Boolean:
		value, _ = flags.GetBool(f.Label)
	default:
		text, _ := flags.GetString(f.Label)
		// Encoding would silently replace what is not text.
		if !utf8.ValidString(text) {
			return nil, clierr.Usagef("--%s is not UTF-8 text", f.Label)
		}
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

var (
	wholeNumber = regexp.MustCompile(`^-?[0-9]+$`)
	fractional  = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
)

// decimal is the value of an integer or number option. Only plain decimals are read, as in the query
// options and the check of --data: 0x10 and 010 are not another base.
func decimal(f operation.Field, flags *pflag.FlagSet) (any, error) {
	text, _ := flags.GetString(f.Label)
	if text == "" {
		return nil, clierr.Usagef("--%s is empty: give it a value, or leave it out", f.Label)
	}
	if f.Kind == operation.Integer {
		number, err := strconv.ParseInt(text, 10, 64)
		if !wholeNumber.MatchString(text) || err != nil {
			return nil, clierr.Usagef("--%s must be a whole number", f.Label)
		}
		return number, nil
	}
	number, err := strconv.ParseFloat(text, 64)
	if !fractional.MatchString(text) || err != nil || math.IsInf(number, 0) {
		return nil, clierr.Usagef("--%s must be a number", f.Label)
	}
	// What was typed is sent, so that no digit is lost to a float; leading zeros are not JSON, so those
	// are written as the number they are.
	if json.Valid([]byte(text)) {
		return json.RawMessage(text), nil
	}
	return number, nil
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
