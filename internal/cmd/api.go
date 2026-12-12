package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/paginate"
	"github.com/wink-travel/cli/internal/version"
)

// apiFlags are the flags of "wink api".
type apiFlags struct {
	method, input, host       string
	raw, typed, headers, form []string
	include, paginate         bool
}

// newAPICommand returns "wink api".
func newAPICommand(info version.Info, s *session) *cobra.Command {
	var f apiFlags
	command := &cobra.Command{
		Use:   "api <path>",
		Short: "Call any platform operation",
		Long: "Call any platform operation, such as /api/managing-entity/{account}/webhook/list.\n" +
			"{account} and {managingEntityIdentifier} stand for the account in force.\n" +
			"Nothing asks for confirmation before a request that changes data.",
		Args: cobra.ExactArgs(1),
		// A path that names no account has nowhere to put the variable, so it is not read (#97).
		Annotations: map[string]string{accountAnnotation: accountFromPath},
		RunE:        func(cmd *cobra.Command, args []string) error { return s.callAPI(cmd, info, args[0], f) },
	}
	flags := command.Flags()
	flags.StringVarP(&f.method, "method", "X", "", "request method; GET, or POST when there is something to send")
	flags.StringArrayVarP(&f.raw, "raw-field", "f", nil, "a string field, key=value")
	flags.StringArrayVarP(&f.typed, "field", "F", nil, "a typed field: true, false, null, a number, @file or @-")
	flags.StringArrayVar(&f.form, "form", nil, "a part of a multipart form: name=text, or name=@file to upload a file")
	flags.StringArrayVarP(&f.headers, "header", "H", nil, "a request header, 'Name: value'")
	flags.StringVar(&f.input, "input", "", "file holding the request body, or - for standard input")
	flags.StringVar(&f.host, "host", "", "server to call: api or integrations (by default it follows from the path)")
	flags.BoolVarP(&f.include, "include", "i", false, "show the status and headers of the answer")
	flags.BoolVar(&f.paginate, "paginate", false, "fetch every page of a list or grid and merge them into one")
	addDryRunOption(command)
	return command
}

func (s *session) callAPI(cmd *cobra.Command, info version.Info, path string, f apiFlags) error {
	if f.include && dryRunOn(cmd) {
		return clierr.Usagef("--include cannot be used with --dry-run, which sends nothing")
	}
	call, err := s.prepareCall(cmd, info, path, f)
	if err != nil {
		return err
	}
	if f.paginate {
		_, err := s.sendEveryPage(cmd, call)
		return err
	}
	_, err = s.sendAndShow(cmd, call, f.include)
	return err
}

// sendAndShow sends one request and shows its answer, with the status and headers when include says.
// It returns the status of the answer, or 0 when nothing was sent (a dry run) or no answer came. A failure to show an answer comes back with its status.
func (s *session) sendAndShow(cmd *cobra.Command, call preparedCall, include bool) (int, error) {
	response, err := call.client.Do(cmd.Context(), call.request)
	if would, dry := wouldSend(err); dry {
		return 0, s.showDryRun(cmd, would, call.meta)
	}
	var unwritten error
	if include && response != nil {
		unwritten = includeHead(cmd.OutOrStdout(), response)
	}
	switch {
	// The platform's refusal says more than a failure to print its headers.
	case err != nil:
		return 0, unfinishedWrite(call, err)
	case unwritten != nil:
		return 0, notShown(response.Status, unwritten)
	}
	// The status goes with a failure to show the answer: the request was answered all the same.
	return response.Status, s.showAnswer(cmd, response, call.shape)
}

// unfinishedWrite says of a request that changes data, and that got no answer or was answered by a
// gateway that gave up, that it may have been carried out all the same. A gateway (502, 504) can give
// up after the platform has the request. The platform's own failures (500, 503) are its answer about
// itself, so they are not told so. Any other error that tells what was answered is kept as it is.
func unfinishedWrite(call preparedCall, err error) error {
	method := call.request.Method
	if method == http.MethodGet || method == http.MethodHead {
		return err
	}
	warning := fmt.Sprintf("the %s may have reached the platform, so check what it did before sending it again", method)
	if errors.Is(err, context.Canceled) && !api.NeverSent(err) {
		return &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "cancelled: " + warning}
	}
	var typed *clierr.Error
	if !errors.As(err, &typed) || !mayHaveBeenCarriedOut(err, typed.Status) {
		return err
	}
	warned := *typed
	warned.Detail = typed.Error() + "; " + warning
	return &warned
}

// mayHaveBeenCarriedOut reports a failure after which the platform may have the request: no answer came,
// or a gateway (502, 504) answered for the platform. A request that never left, or was refused before it
// could be sent, as when the login could not be refreshed, was not carried out, whatever the status of
// the failure that stopped it.
func mayHaveBeenCarriedOut(err error, status int) bool {
	if api.NeverSent(err) {
		return false
	}
	return api.MayHaveArrived(err) || status == http.StatusBadGateway || status == http.StatusGatewayTimeout
}

// sendEveryPage shows the pages of a list as one answer, once the last has arrived, and returns the
// status of the first. In a dry run it shows the first request, and says so.
func (s *session) sendEveryPage(cmd *cobra.Command, call preparedCall) (int, error) {
	merged, status, err := paginate.All(cmd.Context(), call.client.Do, call.request)
	if would, dry := wouldSend(err); dry {
		call.meta.note = "--paginate follows the pages of the answer: only the first request is shown"
		return 0, s.showDryRun(cmd, would, call.meta)
	}
	if err != nil {
		return 0, unfinishedWrite(call, err)
	}
	header := http.Header{"Content-Type": {"application/json"}}
	call.shape.merged = true
	// The status goes with a failure to show the answer, as it does for one request.
	return status, s.showAnswer(cmd, &api.Response{Status: status, Header: header, Body: merged}, call.shape)
}
