package cmd

import (
	"net/http"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/paginate"
	"github.com/wink-travel/cli/internal/version"
)

// apiFlags are the flags of "wink api".
type apiFlags struct {
	method, input, host string
	raw, typed, headers []string
	include, paginate   bool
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
		RunE: func(cmd *cobra.Command, args []string) error { return s.callAPI(cmd, info, args[0], f) },
	}
	flags := command.Flags()
	flags.StringVarP(&f.method, "method", "X", "", "request method; GET, or POST when there is something to send")
	flags.StringArrayVarP(&f.raw, "raw-field", "f", nil, "a string field, key=value")
	flags.StringArrayVarP(&f.typed, "field", "F", nil, "a typed field: true, false, null, a number, @file or @-")
	flags.StringArrayVarP(&f.headers, "header", "H", nil, "a request header, 'Name: value'")
	flags.StringVar(&f.input, "input", "", "file holding the request body, or - for standard input")
	flags.StringVar(&f.host, "host", "", "server to call: api or integrations (by default it follows from the path)")
	flags.BoolVarP(&f.include, "include", "i", false, "show the status and headers of the answer")
	flags.BoolVar(&f.paginate, "paginate", false, "fetch every page of a list or grid and merge them into one")
	return command
}

func (s *session) callAPI(cmd *cobra.Command, info version.Info, path string, f apiFlags) error {
	call, err := s.prepareCall(cmd, info, path, f)
	if err != nil {
		return err
	}
	if f.paginate {
		return s.everyPage(cmd, call)
	}
	response, err := call.client.Do(cmd.Context(), call.request)
	if f.include && response != nil {
		if err := includeHead(cmd.OutOrStdout(), response); err != nil {
			return err
		}
	}
	if err != nil {
		return err
	}
	return s.showAnswer(cmd, response)
}

// everyPage shows the pages of a list as one answer, once the last has arrived.
func (s *session) everyPage(cmd *cobra.Command, call preparedCall) error {
	merged, status, err := paginate.All(cmd.Context(), call.client.Do, call.request)
	if err != nil {
		return err
	}
	header := http.Header{"Content-Type": {"application/json"}}
	return s.showAnswer(cmd, &api.Response{Status: status, Header: header, Body: merged})
}
