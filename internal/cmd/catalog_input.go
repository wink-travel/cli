package cmd

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/wink-travel/cli/internal/catalog"
	"github.com/wink-travel/cli/internal/operation"
)

// inputOf is what a person gives to a command: its arguments from its usage line, its options, and for
// an operation its body. An operation's own options for the fields of the body are left to the body.
func inputOf(name string, c *cobra.Command, o *operation.Operation) catalog.Input {
	in := catalog.Input{Command: name, Description: c.Short, Arguments: argumentsOf(c.Use)}
	var skip []string
	if o != nil {
		in.Description = o.Short
		skip = append(skip, "data")
		for _, f := range o.Fields {
			skip = append(skip, f.Label)
		}
		if o.Body != operation.NoBody {
			in.Body = &catalog.Body{Fields: o.Fields, Others: o.Others, Shapes: o.Shapes, Whole: o.BodySchema,
				Required: o.Required, Closed: o.Checked, Must: o.Body == operation.RequiredBody}
		}
	}
	c.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || slices.Contains(append(skip, "help", "version"), f.Name) {
			return
		}
		in.Flags = append(in.Flags, flagOf(f, o))
	})
	return in
}

// argumentsOf reads the words of a usage line after the command's name: <name> is required, [name] is not.
func argumentsOf(use string) []catalog.Argument {
	var args []catalog.Argument
	for _, word := range strings.Fields(use)[1:] {
		required := strings.HasPrefix(word, "<")
		if !required && !strings.HasPrefix(word, "[") {
			continue
		}
		many := strings.HasSuffix(word, "...")
		name := strings.Trim(word, "<>[].")
		if name != "" && !strings.HasPrefix(name, "flags") && !strings.HasPrefix(name, "options") {
			args = append(args, catalog.Argument{Name: name, Required: required, Many: many})
		}
	}
	return args
}

func flagOf(f *pflag.Flag, o *operation.Operation) catalog.Flag {
	flag := catalog.Flag{Name: f.Name, Description: f.Usage, Kind: kindOf(f),
		Required: slices.Contains(f.Annotations[cobra.BashCompOneRequiredFlag], "true")}
	if o != nil {
		for _, q := range o.Query {
			if q.Label == f.Name {
				flag.Kind, flag.Values = q.Kind, q.Values
			}
		}
	}
	return flag
}

// kindOf is the kind of value an option takes, from its type.
func kindOf(f *pflag.Flag) operation.Kind {
	switch t := f.Value.Type(); {
	case t == "bool":
		return operation.Boolean
	case t == "count", strings.HasPrefix(t, "int"), strings.HasPrefix(t, "uint"):
		return operation.Integer
	case strings.HasPrefix(t, "float"):
		return operation.Number
	case strings.HasSuffix(t, "Slice"), strings.HasSuffix(t, "Array"):
		return operation.List
	}
	return operation.Text
}
