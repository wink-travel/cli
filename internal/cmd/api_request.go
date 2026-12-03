package cmd

import (
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/apiargs"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/form"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/paginate"
	"github.com/wink-travel/cli/internal/version"
)

const apiAccept = "application/json, */*;q=0.8"

// preparedCall is a request that has passed every check, and who sends it.
type preparedCall struct {
	request api.Request
	client  *api.Client
	// meta is what a dry run shows besides the request.
	meta callMeta
	// shape is what the answer is shown with.
	shape answerShape
}

// arguments are what the command line says, read and checked without sending anything.
type arguments struct {
	// request holds only the query written in the path: placeholders are filled in there and
	// nowhere else. queryFields join it afterwards.
	request     api.Request
	queryFields []apiargs.Field
	// usedStdin says that standard input was read, so nobody can be asked anything on it.
	usedStdin bool
	// form says what the parts of a form are, which a dry run shows in place of its body.
	form []form.Summary
}

// prepareCall does everything up to sending. Only looking up an account by name sends anything, and
// that comes after every check.
func (s *session) prepareCall(cmd *cobra.Command, info version.Info, path string, f apiFlags) (preparedCall, error) {
	read, err := s.readArguments(cmd, path, f)
	if err != nil {
		return preparedCall{}, err
	}
	request := read.request
	needsAccount := apiargs.NeedsAccount(request.Path, request.Query)
	if !needsAccount && cmd.Flags().Changed("account") {
		return preparedCall{}, clierr.Usagef("--account has nowhere to go: write {account} in the path")
	}
	client, settings, err := s.platform(cmd, info)
	if err != nil {
		return preparedCall{}, err
	}
	if needsAccount {
		id, err := s.accountIDFor(cmd, client, settings, request.Header, read.usedStdin)
		if err != nil {
			return preparedCall{}, err
		}
		request.Path, request.Query = apiargs.Fill(request.Path, request.Query, id)
	}
	request.Query = apiargs.AddTo(request.Query, read.queryFields)
	call := preparedCall{request: request, client: client}
	call.meta.form = read.form
	if needsAccount {
		call.meta.account = settings.Account
	}
	return call, nil
}

// accountIDFor is placeholderID for a command that may have read standard input: nobody can be
// asked anything on it, so a choice between accounts is then an error.
func (s *session) accountIDFor(cmd *cobra.Command, client account.Doer, settings config.Settings, header http.Header, usedStdin bool) (string, error) {
	asking := *s
	asking.streams.InTTY = s.streams.InTTY && !usedStdin
	id, err := asking.placeholderID(cmd, client, settings, header)
	// In a dry run nothing is sent, so a name cannot be looked up: the URL says so.
	if _, dry := wouldSend(err); dry {
		return dryAccountMarker, nil
	}
	return id, err
}

// placeholderID is the account that placeholders stand for. With the caller's own credential it has
// to be an id: a name would be looked up as somebody else than the request is sent as.
func (s *session) placeholderID(cmd *cobra.Command, client account.Doer, settings config.Settings, header http.Header) (string, error) {
	if header.Get("Authorization") != "" && settings.Account != "" && !account.IsID(settings.Account) {
		return "", clierr.Usagef("with your own Authorization header, give the account by id")
	}
	return s.accountID(cmd, client, settings)
}

// stdin reads standard input, once.
type stdin struct {
	from io.Reader
	used bool
}

func (in *stdin) read(name string) ([]byte, error) {
	if name != "-" {
		return os.ReadFile(name) //nolint:gosec // The person names the file to send.
	}
	switch {
	case in.used:
		return nil, clierr.Usagef("standard input can be read only once")
	case in.from == nil:
		return nil, clierr.Usagef("there is no standard input to read")
	}
	in.used = true
	return io.ReadAll(in.from)
}

func (s *session) readArguments(cmd *cobra.Command, arg string, f apiFlags) (arguments, error) {
	var none arguments
	if err := output.Check(s.options(cmd)); err != nil {
		return none, err
	}
	in := &stdin{from: s.streams.In}
	fields, err := apiargs.ParseFields(f.raw, f.typed, in.read)
	if err != nil {
		return none, err
	}
	hasInput := cmd.Flags().Changed("input")
	var body []byte
	if hasInput {
		if body, err = in.read(f.input); err != nil {
			return none, clierr.Usagef("--input: %v", err)
		}
	}
	method, err := methodOf(cmd, f, hasInput || len(fields) > 0 || len(f.form) > 0)
	if err != nil {
		return none, err
	}
	request, err := target(cmd, arg, f)
	if err != nil {
		return none, err
	}
	built, err := formBody(f, method, hasInput || len(fields) > 0, request.Header)
	if err != nil {
		return none, err
	}
	request.Method, request.Body = method, body
	// Fields are the body, unless there is one already or the method only reads.
	var queryFields []apiargs.Field
	if hasInput || method == http.MethodGet || method == http.MethodHead {
		queryFields = fields
	} else {
		request.Body = apiargs.Body(fields)
	}
	if built.Body != nil {
		request.Body = built.Body
		request.Header.Set("Content-Type", built.ContentType)
	}
	whole := request
	whole.Query = apiargs.AddTo(request.Query, queryFields)
	if err := checkPaging(f, whole); err != nil {
		return none, err
	}
	return arguments{request: request, queryFields: queryFields, usedStdin: in.used, form: built.Summary}, nil
}

func checkPaging(f apiFlags, request api.Request) error {
	switch {
	case !f.paginate:
		return nil
	case f.include:
		return clierr.Usagef("--include cannot be used with --paginate, which has an answer per page")
	}
	return paginate.Check(request)
}

func methodOf(cmd *cobra.Command, f apiFlags, sends bool) (string, error) {
	if !cmd.Flags().Changed("method") {
		if sends {
			return http.MethodPost, nil
		}
		return http.MethodGet, nil
	}
	// The retry rules go by the exact name.
	method := strings.ToUpper(f.method)
	return method, api.CheckMethod(method)
}

// callHeaders are the headers of -H, with wink's Accept when none is given.
func callHeaders(values []string) (http.Header, error) {
	header, err := apiargs.ParseHeaders(values)
	if err != nil {
		return nil, err
	}
	// An empty one, as from an unset variable, would let the profile's login be sent instead.
	if slices.Contains(header.Values("Authorization"), "") {
		return nil, clierr.Usagef("the Authorization header is empty: give it a value, or leave it out to use your login")
	}
	if !slices.ContainsFunc(header.Values("Accept"), func(value string) bool { return value != "" }) {
		header.Set("Accept", apiAccept)
	}
	return header, nil
}

// target is where the request goes: path, query, headers and server.
func target(cmd *cobra.Command, arg string, f apiFlags) (api.Request, error) {
	var none api.Request
	path, query, err := apiargs.SplitPath(arg)
	if err != nil {
		return none, err
	}
	if err := apiargs.CheckPath(path, api.CheckPath); err != nil {
		return none, err
	}
	header, err := callHeaders(f.headers)
	if err != nil {
		return none, err
	}
	hosts := map[string]api.Host{"api": api.APIHost, "integrations": api.IntegrationsHost}
	host, known := hosts[f.host]
	if cmd.Flags().Changed("host") && !known {
		return none, clierr.Usagef("--host must be api or integrations")
	}
	return api.Request{Path: path, Query: query, Header: header, Host: host}, nil
}
