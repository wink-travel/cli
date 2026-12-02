package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/operation"
)

const paginateOption = "paginate"

// addPaginateOption makes --paginate of an operation whose answer is a page. Elsewhere it is no option:
// the platform cannot give the pages of anything else.
func addPaginateOption(command *cobra.Command, o operation.Operation) {
	if o.Paged {
		command.Flags().Bool(paginateOption, false, "fetch every page of the list and merge them into one")
	}
}

// wantsEveryPage reports --paginate, given to a command that has it.
func wantsEveryPage(cmd *cobra.Command) bool {
	on, err := cmd.Flags().GetBool(paginateOption)
	return err == nil && on
}
