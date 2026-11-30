package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/version"
)

// apiFlags are the flags of "wink api".
type apiFlags struct {
	method, input, host string
	raw, typed, headers []string
	include             bool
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
	return command
}

func (s *session) callAPI(cmd *cobra.Command, info version.Info, path string, f apiFlags) error {
	call, err := s.prepareCall(cmd, info, path, f)
	if err != nil {
		return err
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
