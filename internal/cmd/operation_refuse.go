package cmd

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// moreThanAPath is where sending bodies, uploads and query parameters is tracked.
const moreThanAPath = "https://github.com/wink-travel/cli/issues/14"

// requiredQueries are the query parameters that must be given.
func requiredQueries(o operation.Operation) []operation.Query {
	return slices.DeleteFunc(slices.Clone(o.Query), func(q operation.Query) bool { return !q.Required })
}

// unsupported reports an operation that requires something wink cannot send yet.
func unsupported(o operation.Operation) bool {
	return o.Body == operation.RequiredBody || o.Upload || len(requiredQueries(o)) > 0
}

// lacking words what wink cannot send of an unsupported operation.
func lacking(o operation.Operation) string {
	var what []string
	switch {
	case o.Upload:
		what = append(what, "an upload")
	case o.Body == operation.RequiredBody:
		what = append(what, "a request body")
	}
	if len(requiredQueries(o)) > 0 {
		what = append(what, "query parameters")
	}
	return strings.Join(what, " and ")
}

// refusal says that nothing was sent and how to send it instead.
func refusal(cmd *cobra.Command, o operation.Operation, getenv func(string) string) error {
	return clierr.Usagef("wink cannot send %s yet (%s). Use, in a Unix-style shell: %s", lacking(o), moreThanAPath,
		apiCall(cmd, o, getenv))
}

// selections are the flags that say who acts and where, and the variables that stand in for them.
var selections = []struct{ flag, variable string }{
	{"account", "WINK_ACCOUNT"}, {"env", "WINK_ENV"}, {"profile", "WINK_PROFILE"},
}

// apiCall is the "wink api" command line that does what the operation does, with <names> for what a
// person fills in. It names the account, environment and profile that flags or variables chose, as
// it may be run where the variables are not set.
func apiCall(cmd *cobra.Command, o operation.Operation, getenv func(string) string) string {
	words := []string{"wink", "api", quoted(apiPath(o))}
	sends := o.Body == operation.RequiredBody || o.Upload
	// Without -X, "wink api" uses POST when there is something to send.
	if o.Method != "GET" || sends {
		words = append(words, "-X", o.Method)
	}
	switch {
	case o.Upload:
		words = append(words, "-H", quoted("Content-Type: multipart/form-data; boundary=<boundary>"), "--input", "form.txt")
	case o.Body == operation.RequiredBody:
		words = append(words, "--input", "body.json")
	}
	for _, s := range selections {
		value := ""
		switch flag := cmd.Flags().Lookup(s.flag); {
		case flag != nil && flag.Changed:
			value = flag.Value.String()
		// "wink api" refuses --account where there is no {account} for it.
		case s.flag != "account" || o.Account != "":
			value = getenv(s.variable)
		}
		if value != "" {
			words = append(words, "--"+s.flag, quoted(value))
		}
	}
	return strings.Join(words, " ")
}

// apiPath is the path as "wink api" takes it: it fills in {account} itself.
func apiPath(o operation.Operation) string {
	var names []string
	if o.Account != "" {
		names = append(names, "{"+o.Account+"}", "{account}")
	}
	for _, p := range append(o.Flags, o.Positional) {
		if p.Name != "" {
			names = append(names, "{"+p.Name+"}", "<"+p.Label+">")
		}
	}
	path := strings.NewReplacer(names...).Replace(o.Path)
	for i, q := range requiredQueries(o) {
		separator := "&"
		if i == 0 {
			separator = "?"
		}
		path += separator + q.Name + "=<" + q.Label + ">"
	}
	return path
}

// quoted is s as one word of a POSIX shell.
func quoted(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
