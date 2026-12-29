package generate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

// queryName is what a query parameter may be called: its option is made of its words.
var queryName = regexp.MustCompile(`^_?[A-Za-z][A-Za-z0-9]*$`)

// queryOptions are the query parameters of an operation. taken are the labels its path arguments
// have. A parameter that cannot be offered as an option is an error: the command would send a
// request without it, or send what the spec does not allow.
func queryOptions(raw rawOperation, taken []string) ([]operation.Query, error) {
	used := slices.Concat(reservedFlags, ownOptions, taken)
	var found []operation.Query
	for _, p := range raw.Parameters {
		if p.In != "query" {
			continue
		}
		q, err := queryOf(p)
		if err != nil {
			return nil, fmt.Errorf("the query parameter %q: %w", p.Name, err)
		}
		if slices.Contains(used, q.Label) {
			return nil, fmt.Errorf("the query parameter %q would be the option --%s, which is taken", p.Name, q.Label)
		}
		used = append(used, q.Label)
		found = append(found, q)
	}
	return found, nil
}

func queryOf(p parameter) (operation.Query, error) {
	if !queryName.MatchString(p.Name) {
		return operation.Query{}, errors.New("its name is not letters and digits")
	}
	if p.Style != "" && p.Style != "form" || p.Explode != nil && !*p.Explode || p.AllowReserved || p.Content != nil {
		return operation.Query{}, errors.New("it is written in a way other than name=value, which wink does not send")
	}
	kind, values, err := kindOf(p.Schema)
	if err != nil {
		return operation.Query{}, err
	}
	return operation.Query{Name: p.Name, Label: kebab(p.Name), Kind: kind, Required: p.Required, Values: values}, nil
}

// kindOf is the kind of a schema, and the values it allows.
func kindOf(s *schema) (operation.Kind, []string, error) {
	if s == nil || s.Ref != "" {
		return "", nil, errors.New("it has no schema of its own, which the generator does not follow")
	}
	kind := typeName(s.Type)
	if kind != "string" && len(s.Enum) > 0 {
		return "", nil, fmt.Errorf("allowed values of type %q are not supported", kind)
	}
	switch kind {
	case "string":
		return stringKind(s)
	case "integer":
		return operation.Integer, nil, nil
	case "boolean":
		return operation.Boolean, nil, nil
	case "array":
		if s.Items == nil || typeName(s.Items.Type) != "string" || len(s.Items.Enum) > 0 {
			return "", nil, errors.New("only a list of text without allowed values is supported")
		}
		return operation.List, nil, nil
	}
	return "", nil, fmt.Errorf("the type %q is not supported", kind)
}

func stringKind(s *schema) (operation.Kind, []string, error) {
	values, err := allowed(s.Enum)
	if err != nil {
		return "", nil, err
	}
	switch {
	case s.Format == "date" && len(values) == 0:
		return operation.Date, nil, nil
	case s.Format == "date-time" && len(values) == 0:
		return operation.DateTime, nil, nil
	}
	return operation.Text, values, nil
}

// allowed reads the allowed values: text, none of two that differ only by case. A JSON null is
// skipped: it says the value may be null (a nullable enum lists it), not that an empty text is allowed.
func allowed(enum []json.RawMessage) ([]string, error) {
	var values []string
	for _, raw := range enum {
		if string(bytes.TrimSpace(raw)) == "null" {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, errors.New("an allowed value is not text")
		}
		if slices.ContainsFunc(values, func(other string) bool { return strings.EqualFold(other, value) }) {
			return nil, fmt.Errorf("the allowed values %q differ only by case", value)
		}
		values = append(values, value)
	}
	return values, nil
}
