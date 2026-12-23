package cmd

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/paginate"
	"github.com/wink-travel/cli/internal/version"
)

var operationHosts = map[operation.Host]api.Host{operation.API: api.APIHost, operation.Integrations: api.IntegrationsHost}

// runOperation sends the request of an operation. Everything given is checked before anything is
// sent; only looking up an account by name sends anything before the request itself. A destructive
// command is asked about first.
func (s *session) runOperation(cmd *cobra.Command, info version.Info, o operation.Operation, args []string) error {
	return s.runOperationShaped(cmd, info, o, args, answerShape{columns: o.Columns, paged: o.Paged})
}

// runOperationShaped is runOperation with the shape that the answer is shown in.
func (s *session) runOperationShaped(cmd *cobra.Command, info version.Info, o operation.Operation, args []string, shape answerShape) error {
	if err := output.Check(s.options(cmd)); err != nil {
		return err
	}
	if err := checkAccountFlag(cmd, o); err != nil {
		return err
	}
	call, mustAsk, err := s.operationCall(cmd, info, o, args)
	if err != nil {
		return err
	}
	call.shape = shape
	every := wantsEveryPage(cmd)
	if every {
		if err := paginate.Check(call.request); err != nil {
			return err
		}
	}
	if mustAsk {
		if err := s.ask(cmd, confirmation(cmd, call)); err != nil {
			return err
		}
	}
	send := func() (int, error) { return s.sendAndShow(cmd, call, false) }
	if every {
		send = func() (int, error) { return s.sendEveryPage(cmd, call) }
	}
	status, err := send()
	err = adviseOnConflict(call, err)
	if status != 0 && changes(o.Method) {
		transcript(cmd, call, status)
	}
	return err
}

// operationCall is the request of an operation, with everything it needs checked, and whether a person
// has to be asked before it is sent. That is settled before the account is looked up.
func (s *session) operationCall(cmd *cobra.Command, info version.Info, o operation.Operation, args []string) (preparedCall, bool, error) {
	values, err := givenValues(cmd, o, args)
	if err != nil {
		return preparedCall{}, false, err
	}
	query, err := queryValues(cmd, o.Query)
	if err != nil {
		return preparedCall{}, false, err
	}
	in := &stdin{from: s.streams.In}
	body, err := callBody(cmd, o, in)
	if err != nil {
		return preparedCall{}, false, err
	}
	mustAsk := false
	if o.Destructive && !dryRunOn(cmd) {
		if mustAsk, err = s.mustAsk(cmd, in); err != nil {
			return preparedCall{}, false, err
		}
	}
	header, err := operationHeader(cmd, body)
	if err != nil {
		return preparedCall{}, false, err
	}
	client, settings, err := s.platform(cmd, info)
	if err != nil {
		return preparedCall{}, false, err
	}
	meta := callMeta{destructive: &o.Destructive, form: body.parts}
	if o.Account != "" {
		if values[o.Account], err = s.accountIDFor(cmd, client, settings, header, in.used); err != nil {
			return preparedCall{}, false, err
		}
		meta.account, meta.accountID = settings.Account, values[o.Account]
	} else if o.PositionalIsAccount {
		meta.account, meta.accountID = values[o.Positional.Name], values[o.Positional.Name]
	}
	path, err := operationPath(o, values)
	if err != nil {
		return preparedCall{}, false, err
	}
	request := api.Request{Method: o.Method, Path: path, Query: query, Body: body.data, Header: header, Host: operationHosts[o.Host]}
	return preparedCall{request: request, client: client, meta: meta}, mustAsk, nil
}

// operationHeader is what the request carries besides wink's own headers: the type of a form, and If-Match.
func operationHeader(cmd *cobra.Command, body payload) (http.Header, error) {
	header, err := callHeaders(nil)
	if err != nil {
		return nil, err
	}
	if body.contentType != "" {
		header.Set("Content-Type", body.contentType)
	}
	matched, given, err := ifMatchValue(cmd)
	if given {
		header.Set("If-Match", matched)
	}
	return header, err
}

// callBody is the body of the request: the files of an upload, or what --data and the field options
// give, checked against the schema.
func callBody(cmd *cobra.Command, o operation.Operation, in *stdin) (payload, error) {
	if o.Upload {
		return uploadPayload(cmd, o)
	}
	data, err := readData(cmd, in)
	if err != nil {
		return payload{}, err
	}
	if data, err = mergedBody(cmd, o, data); err != nil {
		return payload{}, err
	}
	return payload{data: data}, checkBody(o, data)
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
