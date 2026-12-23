package cmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/catalog"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// catalogView is the commands of a command tree, with what the table of operations knows of each.
type catalogView struct {
	root *cobra.Command
	// operations are the operations of the table, by the words of their command.
	operations map[string]operation.Operation
}

func newCatalog(root *cobra.Command, table []operation.Operation) catalogView {
	operations := make(map[string]operation.Operation, len(table))
	for _, o := range table {
		operations[commandWords(o)] = o
	}
	for words, o := range shortcutOperations(table) {
		operations[words] = o
	}
	return catalogView{root: root, operations: operations}
}

// notCommands are the commands that cobra adds and that are no part of wink's own.
var notCommands = []string{"help", "completion"}

// leaves are the commands that run something, by the words that run them, sorted.
func (v catalogView) leaves() map[string]*cobra.Command {
	found := map[string]*cobra.Command{}
	var walk func(*cobra.Command)
	walk = func(parent *cobra.Command) {
		for _, c := range parent.Commands() {
			switch {
			case c.Hidden, parent == v.root && slices.Contains(notCommands, c.Name()):
			case c.HasSubCommands():
				walk(c)
			case c.Runnable():
				found[strings.TrimPrefix(c.CommandPath(), v.root.Name()+" ")] = c
			}
		}
	}
	walk(v.root)
	return found
}

// entries is the list of every command, sorted by name.
func (v catalogView) entries() []catalog.Entry {
	leaves := v.leaves()
	entries := make([]catalog.Entry, 0, len(leaves))
	for _, words := range sortedKeys(leaves) {
		entries = append(entries, v.entryOf(words, leaves[words]))
	}
	return entries
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (v catalogView) entryOf(words string, c *cobra.Command) catalog.Entry {
	e := catalog.Entry{Command: words, Group: strings.Fields(words)[0], Description: c.Short}
	if o, has := v.operations[words]; has {
		e.Description = o.Short
		e.AccountScoped = o.Account != "" || o.PositionalIsAccount
		e.Destructive = o.Destructive
		e.Method, e.Path = o.Method, o.Path
		e.MCPTools = slices.Clone(o.Tools)
	}
	return e
}

// schemaDoc is what "wink schema" writes: the schema of what a command takes and, when the spec says,
// of what it answers.
type schemaDoc struct {
	Command string         `json:"command"`
	Input   catalog.Schema `json:"input"`
	Output  catalog.Schema `json:"output,omitempty"`
}

// schemaOf describes the command that the words name exactly.
func (v catalogView) schemaOf(words []string) (schemaDoc, error) {
	name := strings.Join(words, " ")
	command, found := v.leaves()[name]
	if !found {
		return schemaDoc{}, v.unknown(name)
	}
	o, isOperation := v.operations[name]
	doc := schemaDoc{Command: name, Input: catalog.InputSchema(inputOf(name, command, operationOf(o, isOperation)))}
	if isOperation {
		if doc.Output = catalog.OutputSchema(o); doc.Output != nil {
			doc.Output["title"] = "answer of wink " + name
		}
	}
	return doc, nil
}

func operationOf(o operation.Operation, has bool) *operation.Operation {
	if !has {
		return nil
	}
	return &o
}

// unknown is the error for words that are no command, with the nearest commands when there are some.
func (v catalogView) unknown(name string) error {
	hint := fmt.Sprintf("find it with \"wink commands --search %q\"", name)
	if best, ok := catalog.BestMatch(v.entries(), name); ok {
		hint = "did you mean " + best.Command + "?"
	}
	return clierr.Usagef("%q is not a command that runs something: %s", name, hint)
}
