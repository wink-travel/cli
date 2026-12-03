package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/version"
)

// newOperationCommands returns the commands of a table of operations: one for each group, holding
// its resources and their verbs.
func newOperationCommands(info version.Info, s *session, table []operation.Operation) []*cobra.Command {
	parents := map[string]*cobra.Command{}
	var groups []*cobra.Command
	for _, o := range table {
		group := parents[o.Group]
		if group == nil {
			group = newParent(o.Group)
			parents[o.Group] = group
			groups = append(groups, group)
		}
		parent := group
		if o.Resource != "" {
			key := o.Group + " " + o.Resource
			if parents[key] == nil {
				parents[key] = newParent(o.Resource)
				group.AddCommand(parents[key])
			}
			parent = parents[key]
		}
		parent.AddCommand(newOperationCommand(info, s, o))
	}
	return groups
}

// newParent is a command that only holds others.
func newParent(name string) *cobra.Command {
	words := strings.ReplaceAll(name, "-", " ")
	return &cobra.Command{Use: name, Short: strings.ToUpper(words[:1]) + words[1:] + " operations"}
}

func newOperationCommand(info version.Info, s *session, o operation.Operation) *cobra.Command {
	command := &cobra.Command{
		Use:   o.Verb,
		Short: o.Short,
		Long:  strings.TrimSpace(o.Long + "\n\n" + o.Method + " " + o.Path),
		Args:  takes(0, 0),
		RunE:  func(cmd *cobra.Command, args []string) error { return s.runOperation(cmd, info, o, args) },
	}
	if o.Positional.Name != "" {
		command.Use += " <" + o.Positional.Label + ">"
		command.Args = takes(1, 1)
	}
	for _, p := range o.Flags {
		command.Flags().String(p.Label, "", p.Label+" of the path")
	}
	addQueryOptions(command, o.Query)
	addDataOption(command, o.Body)
	addFieldOptions(command, o)
	addDryRunOption(command)
	addPaginateOption(command, o)
	addIfMatchOption(command, o)
	command.Example = example(o)
	if unsupported(o) {
		// The refusal is what there is to say, so nothing is asked for first.
		command.Long += "\n\nNot usable yet: wink cannot send " + lacking + " (" + moreThanAPath + ")."
		if o.Positional.Name != "" {
			command.Args = takes(0, 1)
		}
		return command
	}
	for _, p := range o.Flags {
		// The flag was declared above, so this cannot fail.
		_ = command.MarkFlagRequired(p.Label)
	}
	requireQueryOptions(command, o.Query)
	requireDataOption(command, o)
	return command
}

// example is the command line of an operation, with <labels> for what a person gives.
func example(o operation.Operation) string {
	words := []string{"  wink", o.Group}
	if o.Resource != "" {
		words = append(words, o.Resource)
	}
	words = append(words, o.Verb)
	if o.Positional.Name != "" {
		words = append(words, "<"+o.Positional.Label+">")
	}
	for _, p := range o.Flags {
		words = append(words, "--"+p.Label, "<"+p.Label+">")
	}
	for _, q := range o.Query {
		switch {
		case !q.Required:
		case q.Kind == operation.Boolean:
			words = append(words, "--"+q.Label)
		default:
			words = append(words, "--"+q.Label, "<"+q.Label+">")
		}
	}
	if o.Body != operation.NoBody {
		words = append(words, "--data", "@body.json")
	}
	return strings.Join(words, " ")
}
