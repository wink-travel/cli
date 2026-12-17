package cmd

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// kindWords is what an option holds, as the help says it.
// The word in back quotes is the type that pflag shows after the option.
var kindWords = map[operation.Kind]string{
	operation.Text: "`text`", operation.Integer: "a whole `number`", operation.Boolean: "true or false",
	operation.List: "`text`, may be repeated", operation.Date: "a `date`, YYYY-MM-DD",
	operation.DateTime: "a date and `time`, such as 2026-01-31T09:30:00Z", operation.Number: "a `number`",
}

// addQueryOptions makes an option of each query parameter.
func addQueryOptions(command *cobra.Command, queries []operation.Query) {
	flags := command.Flags()
	for _, q := range queries {
		usage := "query parameter " + q.Name + ": " + kindWords[q.Kind]
		if len(q.Values) > 0 {
			usage += "; one of " + strings.Join(q.Values, ", ")
		}
		if q.Required {
			usage += " (required)"
		}
		switch q.Kind {
		case operation.Boolean:
			flags.Bool(q.Label, false, usage)
		case operation.List:
			flags.StringArray(q.Label, nil, usage)
		default:
			flags.String(q.Label, "", usage)
		}
		if len(q.Values) > 0 {
			completeValues(command, q.Label, q.Values...)
		}
	}
}

// requireQueryOptions makes the options of the required query parameters required.
func requireQueryOptions(command *cobra.Command, queries []operation.Query) {
	for _, q := range queries {
		if q.Required {
			// The option was declared by addQueryOptions, so this cannot fail.
			_ = command.MarkFlagRequired(q.Label)
		}
	}
}

// queryValues are the query parameters that were given, checked. Nothing that was not given is
// there, and no default is: the platform applies those. A message names the option and never quotes
// its value, which may be a secret.
func queryValues(cmd *cobra.Command, queries []operation.Query) (url.Values, error) {
	values := url.Values{}
	for _, q := range queries {
		if !cmd.Flags().Changed(q.Label) {
			continue
		}
		given, err := optionValues(cmd, q)
		if err != nil {
			return nil, err
		}
		values[q.Name] = given
	}
	return values, nil
}

func optionValues(cmd *cobra.Command, q operation.Query) ([]string, error) {
	flags := cmd.Flags()
	switch q.Kind {
	case operation.Boolean:
		on, _ := flags.GetBool(q.Label)
		return []string{strconv.FormatBool(on)}, nil
	case operation.List:
		items, _ := flags.GetStringArray(q.Label)
		// pflag reads a single empty value back as no value at all.
		if len(items) == 0 || slices.Contains(items, "") {
			return nil, emptyOption(q)
		}
		return items, nil
	}
	text, _ := flags.GetString(q.Label)
	value, err := checkedText(q, text)
	return []string{value}, err
}

func emptyOption(q operation.Query) error {
	return clierr.Usagef("--%s is empty: give it a value, or leave it out", q.Label)
}

// checkedText is the value of a text, number or date option as it is sent.
func checkedText(q operation.Query, text string) (string, error) {
	if text == "" {
		return "", emptyOption(q)
	}
	mistake := func(what string) (string, error) {
		return "", clierr.Usagef("--%s must be %s", q.Label, what)
	}
	switch q.Kind {
	case operation.Integer:
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return mistake("a whole number")
		}
		return strconv.FormatInt(number, 10), nil
	case operation.Date:
		if _, err := time.Parse(time.DateOnly, text); err != nil {
			return mistake("a date, such as 2026-01-31")
		}
	case operation.DateTime:
		if _, err := time.Parse(time.RFC3339, text); err != nil {
			return mistake("a date and time, such as 2026-01-31T09:30:00Z")
		}
	}
	if len(q.Values) == 0 {
		return text, nil
	}
	for _, allowed := range q.Values {
		if strings.EqualFold(allowed, text) {
			return allowed, nil
		}
	}
	return mistake(fmt.Sprintf("one of %s", strings.Join(q.Values, ", ")))
}
