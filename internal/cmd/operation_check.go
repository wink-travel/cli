package cmd

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// mostFailures is the most that a check tells of at once.
const mostFailures = 5

// checkBody refuses a body that the schema of the operation says the platform would not take, so that
// nothing is sent: a required field that is missing or null, a plain field of another type, a text that
// is not one of the allowed values, and a field the schema does not know. It looks at the top level only.
// A body that is not an object is left to the platform. A message names the fields, never their values.
func checkBody(o operation.Operation, body []byte) error {
	if !o.Checked || body == nil {
		return nil
	}
	var given map[string]json.RawMessage
	if json.Unmarshal(body, &given) != nil {
		return nil
	}
	var failures []string
	unknown := false
	for _, name := range o.Required {
		if value, has := given[name]; !has || string(value) == "null" {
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
func mistakeIn(f operation.Field, value json.RawMessage) string {
	text := string(value)
	switch f.Kind {
	case operation.Integer:
		if _, err := strconv.ParseInt(text, 10, 64); err != nil {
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
