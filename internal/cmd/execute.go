package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
	updater "github.com/wink-travel/cli/internal/update"
	"github.com/wink-travel/cli/internal/version"
)

// Execute runs wink and returns its exit code.
func Execute(info version.Info, args []string, streams output.IO) int {
	return ExecuteContext(context.Background(), info, args, streams)
}

// ExecuteContext runs wink until it is done or ctx is cancelled.
func ExecuteContext(ctx context.Context, info version.Info, args []string, streams output.IO) int {
	if len(args) == 1 && args[0] == updater.Argument {
		return lookUpRelease(ctx, streams)
	}
	command, code := runCommand(ctx, NewRootCommand(info, streams), args, streams)
	afterCommand(ctx, info, command, args, streams)
	return code
}

func execute(ctx context.Context, root *cobra.Command, args []string, streams output.IO) int {
	_, code := runCommand(ctx, root, args, streams)
	return code
}

// runCommand runs the command that args name, reports its error, and returns it with the exit code.
func runCommand(ctx context.Context, root *cobra.Command, args []string, streams output.IO) (*cobra.Command, int) {
	// cobra adds "help" and "completion" only when it runs; add them now so that they are prepared too.
	root.InitDefaultHelpCmd()
	// The completion command keeps the writer it finds when it is added.
	root.SetOut(streams.Out)
	root.InitDefaultCompletionCmd()
	rejectUnknownHelpTopics(root)
	ran := false
	prepare(root, &ran)
	var unknown error
	rejectTopicArguments(root, &unknown)
	root.SetArgs(args)
	root.SetErr(streams.Err)

	command, err := root.ExecuteContextC(ctx)
	if err == nil {
		err = unknown
	}
	if err == nil {
		return command, clierr.OK
	}
	if errors.Is(err, context.Canceled) {
		err = &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "cancelled"}
	}
	// Whatever fails before a command starts is a mistake in how wink was called.
	var typed *clierr.Error
	if !ran && !errors.As(err, &typed) {
		err = clierr.Usagef("%s", err.Error())
	}
	// Only cobra's own messages, from before a command ran, are meant to span lines.
	report(streams, errorFormat(args, streams), command.CommandPath(), err, !ran)
	return command, clierr.CodeOf(err)
}

// prepare records when a command starts, and makes command groups reject unknown subcommands
// instead of printing help and succeeding.
func prepare(command *cobra.Command, ran *bool) {
	// How near a word is to a command for it to be called a typo; cobra sets this itself only when it
	// looks for suggestions, and noSuch looks for them too.
	command.SuggestionsMinimumDistance = 2
	if !command.Runnable() && command.HasSubCommands() {
		command.Args = noSuchCommand
		command.RunE = showHelp
	}
	if run := command.RunE; run != nil {
		command.RunE = func(c *cobra.Command, args []string) error {
			*ran = true
			return run(c, args)
		}
	}
	for _, child := range command.Commands() {
		prepare(child, ran)
	}
}

// rejectUnknownHelpTopics makes "wink help bogus" fail like any other unknown command.
func rejectUnknownHelpTopics(root *cobra.Command) {
	for _, command := range root.Commands() {
		if command.Name() != "help" {
			continue
		}
		command.Args = func(_ *cobra.Command, args []string) error {
			found, rest, err := root.Find(args)
			switch {
			case err != nil:
				return noSuch(root, args, "help topic")
			case len(rest) > 0:
				// The topic is found, and what follows it is not suggested for it.
				return noSuch(found, rest, "help topic")
			}
			return nil
		}
	}
}

// rejectTopicArguments makes "wink exit-codes bogus" fail. cobra validates no arguments for a help
// topic and goes straight to its help, which cannot return an error, so the error is left in unknown.
func rejectTopicArguments(command *cobra.Command, unknown *error) {
	for _, child := range command.Commands() {
		rejectTopicArguments(child, unknown)
		if child.Runnable() || child.HasSubCommands() {
			continue
		}
		help := child.HelpFunc()
		child.SetHelpFunc(func(c *cobra.Command, args []string) {
			if extra := c.Flags().Args(); len(extra) > 0 {
				*unknown = noSuch(c.Parent(), extra, "command")
				return
			}
			help(c, args)
		})
	}
}

// errorFormat is the format of the output the caller asked for. It reads the arguments itself
// because parsing may have stopped before reaching -o.
func errorFormat(args []string, streams output.IO) output.Format {
	scan := pflag.NewFlagSet("scan", pflag.ContinueOnError)
	scan.SetOutput(io.Discard)
	scan.ParseErrorsAllowlist.UnknownFlags = true
	format := scan.StringP("output", "o", "", "")
	jq := scan.String("jq", "", "")
	template := scan.String("template", "", "")
	columns := scan.String("columns", "", "")
	profile := scan.String("profile", "", "")
	// A parse error leaves what was read before it, which is the best there is.
	_ = scan.Parse(args)

	switch requested := output.Format(*format); requested {
	case output.JSON, output.YAML, output.Table, output.Text:
		return requested
	}
	switch {
	case *jq != "" || *template != "":
		return output.JSON
	case *columns == "":
		if configured := configuredFormat(*profile, streams); configured != "" {
			return configured
		}
	}
	if !streams.TTY {
		return output.JSON
	}
	return output.Text
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Status    int               `json:"status,omitempty"`
	Title     string            `json:"title"`
	Detail    string            `json:"detail"`
	Code      string            `json:"code,omitempty"`
	RequestID string            `json:"requestId,omitempty"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// report writes err to stderr. A failure to write there cannot be reported anywhere.
func report(streams output.IO, format output.Format, commandPath string, err error, multiline bool) {
	if format == output.JSON || format == output.YAML {
		body := errorDetail{Title: "Error", Detail: err.Error()}
		var typed *clierr.Error
		if errors.As(err, &typed) {
			body.Status, body.Title = typed.Status, typed.Title
			body.Code, body.RequestID, body.Fields = typed.Reason, typed.RequestID, typed.Fields
		}
		destination := output.IO{Out: streams.Err, Err: streams.Err, TTY: streams.ErrTTY, Getenv: streams.Getenv}
		_ = output.Render(destination, output.Options{Format: format}, output.Result{Data: errorBody{body}})
		return
	}
	lines := []string{strings.TrimRight(err.Error(), "\n")}
	if multiline {
		lines = strings.Split(lines[0], "\n")
	}
	for i, line := range lines {
		lines[i] = output.Sanitize(line)
	}
	_, _ = fmt.Fprintf(streams.Err, "Error: %s\n", strings.Join(lines, "\n"))
	for _, line := range errorDetails(err) {
		_, _ = fmt.Fprintf(streams.Err, "  %s\n", output.Sanitize(line))
	}
	if clierr.CodeOf(err) == clierr.Usage {
		_, _ = fmt.Fprintf(streams.Err, "Run '%s --help' for usage.\n", commandPath)
	}
}

// errorDetails are the further lines of a text error: each failing field, then the request id.
func errorDetails(err error) []string {
	var typed *clierr.Error
	if !errors.As(err, &typed) {
		return nil
	}
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(typed.Fields)) {
		lines = append(lines, name+": "+typed.Fields[name])
	}
	if typed.RequestID != "" {
		lines = append(lines, "request id: "+typed.RequestID)
	}
	return lines
}
