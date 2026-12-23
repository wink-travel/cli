package cmd

import (
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
	"github.com/wink-travel/cli/internal/version"
)

// shortcut is a hand-written name for a command that exists already: it takes the options of the
// operation it wraps and asks the same questions before it acts.
type shortcut struct {
	// path is the words that run it after "wink", such as {"booking", "list"}.
	path []string
	// wraps is the words of the operation it stands for, such as "extranet booking list-hotel-bookings".
	wraps string
	short string
	// tune, when set, changes the command that was made from the operation.
	tune func(*session, version.Info, operation.Operation, *cobra.Command)
	// contract, when set, changes the operation that "wink schema" and "wink commands" describe, where the
	// shortcut takes less or more than the operation does.
	contract func(*operation.Operation)
}

// shortcuts are the commands for the workflows that are used most. Anything that has no entry here
// is reached through its group, as before.
var shortcuts = []shortcut{
	{path: []string{"booking", "list"}, wraps: "extranet booking list-hotel-bookings", short: "List the bookings of the property, by state or by traveler"},
	{path: []string{"booking", "get"}, wraps: "extranet booking show-hotel-booking", short: "Show one booking of the property"},
	{path: []string{"booking", "cancel"}, wraps: "extranet booking cancel-hotel-booking", short: "Cancel a booking on behalf of the property"},
	{path: []string{"booking", "resend-confirmation"}, wraps: "extranet booking resend-confirmation-email", short: "Send the confirmation email of a booking to the traveler again", tune: tuneEmptyBody, contract: bodyIsOptional},
	{path: []string{"property", "get"}, wraps: "extranet property show-hotel-by-manager", short: "Show the property of the account"},
	{path: []string{"property", "update", "profile"}, wraps: "extranet property update-profile", short: "Change the profile of the property"},
	{path: []string{"property", "update", "services"}, wraps: "extranet property update-services", short: "Change the amenities, accessibility and security features of the property"},
	{path: []string{"property", "update", "reservations-desk"}, wraps: "extranet property update-reservations-desk", short: "Change the contact details and hours of the reservations desk"},
	{path: []string{"rate", "grid"}, wraps: "extranet daily-rate search-hotel-rates", short: "Show the daily rates of the property between two dates", tune: tuneRateGrid, contract: bodyIsGivenInOptions},
	{path: []string{"webhook", "list"}, wraps: "webhooks list", short: "List the webhooks of the account"},
	{path: []string{"webhook", "create"}, wraps: "webhooks create", short: "Register a webhook"},
	{path: []string{"webhook", "test"}, wraps: "webhooks delivery send-test-event", short: "Send a test event to a webhook"},
	{path: []string{"webhook", "deliveries"}, wraps: "webhooks delivery search", short: "List the deliveries of the webhooks"},
	{path: []string{"webhook", "redeliver"}, wraps: "webhooks delivery redeliver", short: "Send a dead or cancelled delivery again"},
	{path: []string{"webhook", "rotate-secret"}, wraps: "webhooks rotate-secret", short: "Replace the signing secret of a webhook"},
	{path: []string{"analytics", "overview"}, wraps: "extranet booking show-overview", short: "Show the sales metrics of the property"},
}

// shortcutGroups say what the commands that only hold shortcuts are for.
var shortcutGroups = map[string]string{
	"booking":         "Bookings of the property, in short",
	"property":        "The property of the account, in short",
	"property update": "Change a part of the property",
	"rate":            "Daily rates, in short",
	"webhook":         "Webhooks, in short (all of them are under \"wink webhooks\")",
	"analytics":       "Analytics, in short",
}

// newShortcutCommands returns the groups of shortcuts whose operations the table has.
func newShortcutCommands(info version.Info, s *session, table []operation.Operation) []*cobra.Command {
	found := operationsByWords(table)
	parents := map[string]*cobra.Command{}
	var groups []*cobra.Command
	for _, sc := range shortcuts {
		o, has := found[sc.wraps]
		if !has {
			continue
		}
		var parent *cobra.Command
		for i := range sc.path[:len(sc.path)-1] {
			key := strings.Join(sc.path[:i+1], " ")
			if parents[key] == nil {
				parents[key] = &cobra.Command{Use: sc.path[i], Short: shortcutGroups[key]}
				if parent == nil {
					groups = append(groups, parents[key])
				} else {
					parent.AddCommand(parents[key])
				}
			}
			parent = parents[key]
		}
		parent.AddCommand(newShortcutCommand(info, s, sc, o))
	}
	return groups
}

func operationsByWords(table []operation.Operation) map[string]operation.Operation {
	found := make(map[string]operation.Operation, len(table))
	for _, o := range table {
		found[o.Words()] = o
	}
	return found
}

// shortcutOperations are the operations that the shortcuts stand for, by the words of the shortcut, so
// that wink commands and wink schema know them. They carry no MCP tool: the command that replaces a
// tool is the generated one.
func shortcutOperations(table []operation.Operation) map[string]operation.Operation {
	found := operationsByWords(table)
	stand := map[string]operation.Operation{}
	for _, sc := range shortcuts {
		if o, has := found[sc.wraps]; has {
			o.Short, o.Tools = sc.short, nil
			if sc.contract != nil {
				sc.contract(&o)
			}
			stand[strings.Join(sc.path, " ")] = o
		}
	}
	return stand
}

func newShortcutCommand(info version.Info, s *session, sc shortcut, o operation.Operation) *cobra.Command {
	command := newOperationCommand(info, s, o)
	words := strings.Join(sc.path, " ")
	command.Use = sc.path[len(sc.path)-1] + strings.TrimPrefix(command.Use, o.Verb)
	command.Short = sc.short
	command.Long = sc.short + ".\n\nA shortcut for \"wink " + sc.wraps + "\": the same request, and the same " +
		"question before anything that is hard to undo.\n\n" + command.Long
	command.Example = strings.ReplaceAll(command.Example, "wink "+sc.wraps, "wink "+words)
	if sc.tune != nil {
		sc.tune(s, info, o, command)
	}
	return command
}

// bodyIsOptional is the contract of a shortcut that sends an empty body when none is given.
func bodyIsOptional(o *operation.Operation) { o.Body = operation.OptionalBody }

// bodyIsGivenInOptions is the contract of a shortcut that has no body of its own: what the body holds
// is given in its options.
func bodyIsGivenInOptions(o *operation.Operation) { o.Body = operation.NoBody }

// tuneEmptyBody is for an operation whose body the spec calls empty but requires: the shortcut sends {}
// unless a body is given.
func tuneEmptyBody(_ *session, _ version.Info, _ operation.Operation, command *cobra.Command) {
	data := command.Flags().Lookup("data")
	delete(data.Annotations, cobra.BashCompOneRequiredFlag)
	command.Example = strings.ReplaceAll(command.Example, " --data @body.json", "")
	run := command.RunE
	command.RunE = func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("data") {
			// The option exists, so this cannot fail.
			_ = cmd.Flags().Set("data", "{}")
		}
		return run(cmd, args)
	}
}

// rateColumns are what a table of the rate grid shows.
var rateColumns = []string{"date", "guestRoomIdentifier", "ratePlanIdentifier", "rate", "currencyCode", "quantity", "available"}

const dateLayout = "2006-01-02"

// tuneRateGrid gives the grid its own options: --from and --to for the days, and --room-type and
// --rate-plan to keep some of the rows. The platform answers with every room and plan of the days.
func tuneRateGrid(s *session, info version.Info, o operation.Operation, command *cobra.Command) {
	flags := command.Flags()
	flags.String("from", "", "first day of the grid, such as 2027-01-31 (required)")
	flags.String("to", "", "last day of the grid, such as 2027-02-06 (required)")
	flags.StringSlice("room-type", nil, "only the rows of this room type (its id); repeat it for several")
	flags.StringSlice("rate-plan", nil, "only the rows of this rate plan (its id); repeat it for several")
	// Both were declared above, so this cannot fail.
	_ = flags.MarkHidden("start-date")
	_ = command.MarkFlagRequired("from")
	_ = command.MarkFlagRequired("to")
	_ = flags.MarkHidden("end-date")
	// The days come from --from and --to, which replace whatever --data holds.
	_ = flags.MarkHidden("data")
	command.Example = "  wink rate grid --from 2027-01-01 --to 2027-01-07\n" +
		"  wink rate grid --from 2027-01-01 --to 2027-01-07 --room-type <id> --rate-plan <id> -o table"
	command.RunE = func(cmd *cobra.Command, args []string) error {
		from, to, err := gridDays(cmd)
		if err != nil {
			return err
		}
		// Both options were declared above, so setting them cannot fail.
		_ = cmd.Flags().Set("start-date", from)
		_ = cmd.Flags().Set("end-date", to)
		rooms, _ := cmd.Flags().GetStringSlice("room-type")
		plans, _ := cmd.Flags().GetStringSlice("rate-plan")
		shape := answerShape{columns: rateColumns, rows: rateRows(rooms, plans)}
		return s.runOperationShaped(cmd, info, o, args, shape)
	}
}

// gridDays reads --from and --to: both are needed, and the second is not before the first.
func gridDays(cmd *cobra.Command) (string, string, error) {
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	if from == "" || to == "" {
		return "", "", clierr.Usagef("--from and --to are required: the first and the last day of the grid, such as 2027-01-31")
	}
	first, err := time.Parse(dateLayout, from)
	if err != nil {
		return "", "", clierr.Usagef("--from must be a date, YYYY-MM-DD")
	}
	last, err := time.Parse(dateLayout, to)
	if err != nil {
		return "", "", clierr.Usagef("--to must be a date, YYYY-MM-DD")
	}
	if last.Before(first) {
		return "", "", clierr.Usagef("--to is before --from")
	}
	return from, to, nil
}
