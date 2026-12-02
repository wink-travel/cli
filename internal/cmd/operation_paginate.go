package cmd

import (
	"slices"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/operation"
)

const paginateOption = "paginate"

// followsPages reports an operation whose pages --paginate can follow: its answer is a page, and the page
// is asked for as paginate does, as the field "page" of the body of a POST or as the query parameter
// "page" of a GET. A page that is asked for in other words (pageNumber of a GET, skip and take of a grid)
// is still shown as a page, but is not followed: the platform would answer the first page again.
func followsPages(o operation.Operation) bool {
	if !o.Paged {
		return false
	}
	if o.Method == "GET" {
		return slices.ContainsFunc(o.Query, func(q operation.Query) bool { return q.Name == "page" })
	}
	return slices.Contains(o.Others, "page") || slices.ContainsFunc(o.Fields, func(f operation.Field) bool { return f.Name == "page" })
}

// addPaginateOption makes --paginate of an operation whose pages can be followed. Elsewhere it is no
// option: the platform cannot give the pages of anything else.
func addPaginateOption(command *cobra.Command, o operation.Operation) {
	if followsPages(o) {
		command.Flags().Bool(paginateOption, false, "fetch every page of the list and merge them into one")
	}
}

// wantsEveryPage reports --paginate, given to a command that has it.
func wantsEveryPage(cmd *cobra.Command) bool {
	on, err := cmd.Flags().GetBool(paginateOption)
	return err == nil && on
}
