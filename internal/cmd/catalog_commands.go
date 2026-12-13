package cmd

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/catalog"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/output"
)

// commandWords is the words that run the command of an operation, such as "extranet activity create".
func commandWords(o operation.Operation) string {
	return o.Words()
}

// ofTool is the command that replaces an MCP tool, with an example of it.
func (v catalogView) ofTool(tool string) ([]catalog.Entry, error) {
	found := catalog.OfTool(v.entries(), tool)
	if len(found) == 0 {
		return nil, clierr.Usagef("no command stands for the MCP tool %q: find one with \"wink commands --search <words>\"", tool)
	}
	for i := range found {
		found[i].Example = strings.TrimSpace(example(v.operations[found[i].Command]))
	}
	return found, nil
}

// newCatalogCommands returns "wink commands" and "wink schema", which describe the commands for a program.
// Neither needs a login, and a broken configuration file does not stop them.
func newCatalogCommands(s *session, table []operation.Operation) []*cobra.Command {
	return []*cobra.Command{newCommandsCommand(s, table), newSchemaCommand(s, table)}
}

func newCommandsCommand(s *session, table []operation.Operation) *cobra.Command {
	command := &cobra.Command{
		Use:   "commands",
		Short: "List every command, for a program to read",
		Long: "List every command with what it does, whether it acts on an account, whether it asks before it\n" +
			"runs, and the HTTP method and path it calls. Piped, the list is JSON. --search ranks the commands\n" +
			"on their names and descriptions, so a command can be found without knowing the tree. --mcp-tool\n" +
			"gives the command that replaces a tool of the Wink MCP servers, with an example.",
		Example: "  wink commands --json\n  wink commands --group extranet\n  wink commands --search \"cancel a booking\"\n  wink commands --mcp-tool shopping_cart_get",
		Args:    takes(0, 0),
		// It must work for someone whose config file is broken.
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
	}
	flags := command.Flags()
	group := flags.String("group", "", "only the commands of this group, such as extranet")
	search := flags.String("search", "", "only the commands that match these words, best first")
	tool := flags.String("mcp-tool", "", "only the command that replaces this MCP tool, with an example")
	asJSON := flags.Bool("json", false, "write JSON, whatever the destination")
	command.RunE = func(cmd *cobra.Command, _ []string) error {
		options, err := catalogOptions(s, cmd, *asJSON, false)
		if err != nil {
			return err
		}
		options.DefaultColumns = []string{"command", "description", "accountScoped", "destructive"}
		view := newCatalog(cmd.Root(), table)
		if cmd.Flags().Changed("mcp-tool") {
			if cmd.Flags().Changed("group") || cmd.Flags().Changed("search") {
				return clierr.Usagef("--mcp-tool cannot be combined with --group or --search")
			}
			found, err := view.ofTool(*tool)
			if err != nil {
				return err
			}
			options.DefaultColumns = []string{"command", "example"}
			// A command that takes its account as an argument shows it in the example.
			if slices.ContainsFunc(found, func(e catalog.Entry) bool {
				return e.AccountScoped && !view.operations[e.Command].PositionalIsAccount
			}) {
				say(cmd, "The command runs under the account in force: --account <account-id> names another one. "+
					"Give any other ID that the command asks for as that argument, option or body field.")
			}
			return s.renderWith(cmd, options, output.Result{Data: found})
		}
		entries := view.entries()
		if cmd.Flags().Changed("group") {
			if !slices.Contains(catalog.Groups(entries), *group) {
				return clierr.Usagef("unknown group %q: use one of %s", *group, strings.Join(catalog.Groups(entries), ", "))
			}
			entries = catalog.InGroup(entries, *group)
		}
		if cmd.Flags().Changed("search") {
			entries = catalog.Search(entries, *search)
		}
		return s.renderWith(cmd, options, output.Result{Data: entries})
	}
	return command
}

func newSchemaCommand(s *session, table []operation.Operation) *cobra.Command {
	return &cobra.Command{
		Use:   "schema <command>...",
		Short: "Show the JSON Schema of what a command takes and answers",
		Long: "Show a JSON Schema (2020-12) for the arguments, options and body of one command and, where the\n" +
			"spec describes it, for its answer. Name the command as you would run it. The options that every\n" +
			"command takes (--profile, --account, -o and so on) are not repeated.",
		Example:     "  wink schema extranet activity create",
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return clierr.Usagef("wink schema takes the command to describe, such as: wink schema extranet activity create")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			doc, err := newCatalog(cmd.Root(), table).schemaOf(strings.Fields(strings.Join(args, " ")))
			if err != nil {
				return err
			}
			options, err := catalogOptions(s, cmd, false, true)
			if err != nil {
				return err
			}
			return s.renderWith(cmd, options, output.Result{Data: doc})
		},
	}
}

// catalogOptions are the output options of one of these commands. --json, and for a schema the lack of
// any other choice, means JSON.
func catalogOptions(s *session, cmd *cobra.Command, asJSON, jsonByDefault bool) (output.Options, error) {
	asked := outputOptions(cmd)
	options := s.options(cmd)
	switch {
	case asJSON && asked.Format != "" && asked.Format != output.JSON:
		return options, clierr.Usagef("--json cannot be combined with -o %s", asked.Format)
	case asJSON && asked.Template != "":
		return options, clierr.Usagef("--json cannot be combined with --template")
	case asJSON && len(asked.Columns) > 0:
		return options, clierr.Usagef("--json cannot be combined with --columns")
	case asJSON:
		options.Format = output.JSON
	case jsonByDefault && options.Format == "" && options.JQ == "" && options.Template == "" && len(options.Columns) == 0:
		options.Format = output.JSON
	}
	return options, output.Validate(options)
}
