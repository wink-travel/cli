package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/wink-travel/cli/internal/cmd/generated"
	"github.com/wink-travel/cli/internal/generate"
	"github.com/wink-travel/cli/internal/operation"
)

func words(o operation.Operation) []string {
	return slices.DeleteFunc([]string{o.Group, o.Resource, o.Verb}, func(w string) bool { return w == "" })
}

func leaves(command *cobra.Command) int {
	if !command.HasSubCommands() {
		return 1
	}
	count := 0
	for _, child := range command.Commands() {
		count += leaves(child)
	}
	return count
}

func TestEveryOperationHasOneCommand(t *testing.T) {
	streams, _, _ := testIO(false)
	root := NewRootCommand(testInfo, streams)
	groups := map[string]*cobra.Command{}
	table := generated.Operations()
	for _, o := range table {
		path := words(o)
		command, rest, err := root.Find(path)
		if err != nil || len(rest) > 0 || command.CommandPath() != "wink "+strings.Join(path, " ") || command.RunE == nil || command.HasSubCommands() {
			t.Errorf("%v: no command of its own (%v)", path, err)
		}
		groups[o.Group], _, _ = root.Find([]string{o.Group})
	}
	count := 0
	for _, group := range groups {
		count += leaves(group)
	}
	if count != len(table) {
		t.Errorf("%d commands for %d operations", count, len(table))
	}
}

// Deleting an account, or answering for one, never falls to the account in force.
func TestAccountMustBeNamed(t *testing.T) {
	e := newEcho(t)
	env := e.loggedIn(t, "    account: "+hotelID+"\n")
	env["WINK_ACCOUNT"] = hotelID
	for _, command := range []string{"managing-entity remove", "manager accept-invite", "manager reject-invite"} {
		got := invokeWith(false, env, append([]string{"settings"}, strings.Fields(command)...)...)
		if got.code != 2 || len(e.seen) != 0 {
			t.Errorf("%s: %+v, %d sent", command, got, len(e.seen))
		}
	}
}

// The generator keeps its own list of the names that are taken, so it must be the true one.
func TestReservedNames(t *testing.T) {
	streams, _, _ := testIO(false)
	root := newRootCommand(testInfo, streams, nil)
	commands := []string{"completion", "help"}
	for _, c := range root.Commands() {
		commands = append(commands, c.Name())
	}
	flags := []string{"help", "version"}
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) { flags = append(flags, f.Name) })
	for _, c := range []struct{ got, want []string }{{generate.ReservedCommands(), commands}, {generate.ReservedFlags(), flags}} {
		slices.Sort(c.want)
		if !slices.Equal(c.got, c.want) {
			t.Errorf("the generator reserves %v, wink has %v", c.got, c.want)
		}
	}
}

// What the specs say of pages, If-Match and columns is counted, so that a spec update that changes it
// shows in the diff of the table and here: update the numbers on purpose, after reading that diff.
func TestCommittedCounts(t *testing.T) {
	paged, ifMatch, columns := 0, 0, 0
	for _, o := range generated.Operations() {
		if o.Paged {
			paged++
		}
		if o.IfMatch {
			ifMatch++
		}
		if len(o.Columns) > 0 {
			columns++
		}
		if sorted := slices.Sorted(slices.Values(o.Columns)); len(o.Columns) > 8 || len(slices.Compact(sorted)) != len(o.Columns) {
			t.Errorf("%s: %v", o.ID, o.Columns)
		}
	}
	t.Logf("%d pages, %d with If-Match, %d with default columns", paged, ifMatch, columns)
	if paged != 29 || ifMatch != 124 || columns < 100 {
		t.Errorf("%d pages (29), %d with If-Match (124), %d with columns (over 100): read the diff of the table and update the numbers on purpose", paged, ifMatch, columns)
	}
}
