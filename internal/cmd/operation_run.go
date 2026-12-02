package cmd

import (
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/version"
)

var operationHosts = map[operation.Host]api.Host{operation.API: api.APIHost, operation.Integrations: api.IntegrationsHost}

// runOperation sends the request of an operation. Everything given is checked before anything is
// sent; only looking up an account by name sends anything before the request itself.
func (s *session) runOperation(cmd *cobra.Command, info version.Info, o operation.Operation, args []string) error {
	if err := output.Check(s.options(cmd)); err != nil {
		return err
	}
	if err := checkAccountFlag(cmd, o); err != nil {
		return err
	}
	if unsupported(o) {
		return refusal(cmd, o, s.streams.Getenv)
	}
	values, err := givenValues(cmd, o, args)
	if err != nil {
		return err
	}
	query, err := queryValues(cmd, o.Query)
	if err != nil {
		return err
	}
	in := &stdin{from: s.streams.In}
	data, err := readData(cmd, in)
	if err != nil {
		return err
	}
	header, err := callHeaders(nil)
	if err != nil {
		return err
	}
	client, settings, err := s.platform(cmd, info)
	if err != nil {
		return err
	}
	if o.Account != "" {
		if values[o.Account], err = s.accountIDFor(cmd, client, settings, header, in.used); err != nil {
			return err
		}
	}
	path, err := operationPath(o, values)
	if err != nil {
		return err
	}
	request := api.Request{Method: o.Method, Path: path, Query: query, Body: data, Header: header, Host: operationHosts[o.Host]}
	call := preparedCall{request: request, client: client, meta: callMeta{destructive: &o.Destructive}}
	if o.Account != "" {
		call.meta.account = settings.Account
	}
	return s.sendAndShow(cmd, call, false)
}

// checkAccountFlag refuses --account where it would be passed over without a word.
func checkAccountFlag(cmd *cobra.Command, o operation.Operation) error {
	switch {
	case o.Account != "" || !cmd.Flags().Changed("account"):
		return nil
	case o.PositionalIsAccount:
		return clierr.Usagef("--account is not used here: give the account id as the argument")
	}
	return clierr.Usagef("--account has nowhere to go: this operation takes no account")
}

// givenValues are the values of the command line, by the name of their parameter.
func givenValues(cmd *cobra.Command, o operation.Operation, args []string) (map[string]string, error) {
	values := map[string]string{}
	for _, p := range o.Flags {
		// The command declares the flag, so reading it cannot fail.
		value, _ := cmd.Flags().GetString(p.Label)
		if err := checkValue("--"+p.Label, value); err != nil {
			return nil, err
		}
		values[p.Name] = value
	}
	if o.Positional.Name == "" {
		return values, nil
	}
	// The command takes exactly one argument.
	value := args[0]
	if err := checkValue("<"+o.Positional.Label+">", value); err != nil {
		return nil, err
	}
	if o.PositionalIsAccount && !account.IsID(value) {
		return nil, clierr.Usagef("<%s> must be the id of an account: see \"wink account list\"", o.Positional.Label)
	}
	values[o.Positional.Name] = value
	return values, nil
}

// checkValue refuses what cannot be one segment of a path.
func checkValue(what, value string) error {
	if value == "" || value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
		return clierr.Usagef("%s cannot be empty, . or .., or hold a slash or backslash", what)
	}
	return nil
}

// operationPath fills in the path, segment by segment, so that a value is never read as part of it.
func operationPath(o operation.Operation, values map[string]string) (string, error) {
	segments := strings.Split(o.Path, "/")
	for i, segment := range segments {
		name, opens := strings.CutPrefix(segment, "{")
		if !opens {
			continue
		}
		name = strings.TrimSuffix(name, "}")
		value, given := values[name]
		if !given {
			return "", clierr.Usagef("there is no value for {%s}", name)
		}
		segments[i] = url.PathEscape(value)
	}
	return strings.Join(segments, "/"), nil
}
