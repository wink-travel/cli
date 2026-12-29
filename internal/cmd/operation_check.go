package cmd

import (
	"encoding/json"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

// mostFailures is the most that a check tells of at once.
const mostFailures = 5

// checkBody refuses a body that the schema of the operation says the platform would not take, so that
// nothing is sent: a required field that is missing, or null where it may not be, a plain field of another type, a text that
// is not one of the allowed values, and a field the schema does not know. It looks at the top level only.
// A body that has a BodySchema (a list) goes to checkListBody, which wants a JSON array and, where the
// generator allows it, checks the items too. Any other body that is not an object is left to the platform.
// A message names the fields, never their values.
func checkBody(o operation.Operation, body []byte) error {
	if body == nil {
		return nil
	}
	if o.BodySchema != "" {
		return checkListBody(o, body)
	}
	if !o.Checked {
		return nil
	}
	var given map[string]json.RawMessage
	if json.Unmarshal(body, &given) != nil {
		return nil
	}
	var failures []string
	unknown := false
	for _, name := range o.Required {
		if value, has := given[name]; !has || string(value) == "null" && !slices.Contains(o.Nullable, name) {
			failures = append(failures, name+" is required"+optionOf(o, name))
		}
	}
	for _, f := range o.Fields {
		if value, has := given[f.Name]; has && string(value) != "null" {
			if wrong := mistakeIn(f, value); wrong != "" {
				failures = append(failures, f.Name+" must be "+wrong+" (--"+f.Label+")")
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !knownField(o, name) {
			failures = append(failures, shownName(name)+" is not a field of this body")
			unknown = true
		}
	}
	return refusal(failures, unknown)
}

// optionOf is the option that gives a field, as a suffix of a message, or nothing.
func optionOf(o operation.Operation, name string) string {
	for _, f := range o.Fields {
		if f.Name == name {
			return " (--" + f.Label + ")"
		}
	}
	return ""
}

func knownField(o operation.Operation, name string) bool {
	return slices.Contains(o.Others, name) || slices.Contains(o.Required, name) ||
		slices.ContainsFunc(o.Fields, func(f operation.Field) bool { return f.Name == name })
}

// plainName is what a field of a body is called: a key like password=secret is not shown, as it may hold
// what a person put in the wrong place.
var plainName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,39}$`)

// shownName is a field name for a message.
func shownName(name string) string {
	if !plainName.MatchString(name) {
		return "a field with an unusual name"
	}
	return strconv.Quote(name)
}

// mistakeIn says what a field must be when its value is not that, or is empty when it is fine.
// isWholeNumber reports a JSON number with no fractional part, however it is written: 7, 2.0 and 1e3 are
// whole, as the platform reads them, and 1.5 is not. A number beyond what a float holds exactly is not
// taken for whole.
func isWholeNumber(text string) bool {
	if _, err := strconv.ParseInt(text, 10, 64); err == nil {
		return true
	}
	f, err := strconv.ParseFloat(text, 64)
	return err == nil && !math.IsInf(f, 0) && f == math.Trunc(f) && math.Abs(f) <= 1<<53
}

func mistakeIn(f operation.Field, value json.RawMessage) string {
	text := string(value)
	switch f.Kind {
	case operation.Integer:
		if !isWholeNumber(text) {
			return "a whole number"
		}
	case operation.Number:
		var number float64
		if json.Unmarshal(value, &number) != nil || text[0] == '"' {
			return "a number"
		}
	case operation.Boolean:
		if text != "true" && text != "false" {
			return "true or false"
		}
	default:
		var s string
		switch {
		case json.Unmarshal(value, &s) != nil:
			return "text"
		// The platform may read the allowed values in any case, as the options do, so a body is not refused
		// for that.
		case len(f.Values) > 0 && !slices.ContainsFunc(f.Values, func(v string) bool { return strings.EqualFold(v, s) }):
			return "one of " + strings.Join(f.Values, ", ")
		}
	}
	return ""
}
