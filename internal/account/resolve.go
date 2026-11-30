package account

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// Chooser asks the person which of several accounts is meant.
type Chooser func(ctx context.Context, accounts []Account) (Account, error)

// Resolve returns the id of the account value names: its id, its uniqueId or its whole name,
// ignoring case. An id is taken as it is, and the platform judges it when it is used. When several
// accounts match, choose decides; without it that is an error, so wink never guesses.
func Resolve(ctx context.Context, d Doer, value string, choose Chooser) (string, error) {
	if IsID(value) {
		return value, nil
	}
	accounts, err := List(ctx, d, "")
	if err != nil {
		return "", err
	}
	found := matching(accounts, value)
	switch {
	case len(found) == 0:
		return "", &clierr.Error{Code: clierr.NotFound, Title: "Account not found",
			Detail: fmt.Sprintf(`no account of yours is %q: see "wink account list"`, value)}
	case len(found) == 1:
		return found[0].ID, nil
	case choose == nil:
		return "", ambiguity(value, found)
	}
	chosen, err := choose(ctx, found)
	if err != nil {
		return "", err
	}
	return chosen.ID, nil
}

// matching returns each account value names, once. One without a usable id cannot be meant.
func matching(accounts []Account, value string) []Account {
	var found []Account
	for _, a := range accounts {
		names := []string{a.ID, a.UniqueID, a.Name}
		if !IsID(a.ID) || !slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, value) }) {
			continue
		}
		if !slices.ContainsFunc(found, func(other Account) bool { return strings.EqualFold(other.ID, a.ID) }) {
			found = append(found, a)
		}
	}
	return found
}

func ambiguity(value string, found []Account) error {
	candidates := map[string]string{}
	for _, a := range found {
		candidates[a.ID] = fmt.Sprintf("%s (%s, %s, %s)", a.Name, a.UniqueID, a.Type, a.Status)
	}
	return &clierr.Error{Code: clierr.Usage, Title: clierr.UsageTitle, Fields: candidates,
		Detail: fmt.Sprintf("%d accounts are %q: give the id of one", len(found), value)}
}
