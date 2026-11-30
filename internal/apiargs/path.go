package apiargs

import (
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// placeholders stand for the id of the account in force.
var placeholders = []string{"{account}", "{managingEntityIdentifier}"}

// SplitPath separates the path of the argument from the query written in it.
func SplitPath(arg string) (string, url.Values, error) {
	if !strings.HasPrefix(arg, "/") {
		return "", nil, clierr.Usagef("the path must start with /, such as /api/...: the server is that of the profile")
	}
	if strings.Contains(arg, "#") {
		return "", nil, clierr.Usagef("the path cannot hold #: write it as %%23")
	}
	path, written, _ := strings.Cut(arg, "?")
	query, err := url.ParseQuery(written)
	if err != nil {
		return "", nil, clierr.Usagef("the query in the path cannot be read: write ; as %%3B and %% as %%25")
	}
	return path, query, nil
}

func holdsPlaceholder(s string) bool {
	return slices.ContainsFunc(placeholders, func(p string) bool { return strings.Contains(s, p) })
}

// NeedsAccount reports whether the path or a query value has a placeholder.
func NeedsAccount(path string, query url.Values) bool {
	for _, values := range query {
		if slices.ContainsFunc(values, holdsPlaceholder) {
			return true
		}
	}
	return holdsPlaceholder(path)
}

// CheckPath runs check on path with ids standing in for its placeholders, which no path rule would
// allow, and puts the placeholders back into what check says.
func CheckPath(path string, check func(string) error) error {
	standIns := []string{"00000000-0000-0000-0000-00000000000a", "00000000-0000-0000-0000-00000000000b"}
	err := check(strings.NewReplacer(placeholders[0], standIns[0], placeholders[1], standIns[1]).Replace(path))
	var typed *clierr.Error
	if !errors.As(err, &typed) {
		return err
	}
	asTyped := *typed
	asTyped.Detail = strings.NewReplacer(standIns[0], placeholders[0], standIns[1], placeholders[1]).Replace(typed.Detail)
	return &asTyped
}

// Fill returns the path and a new query with every placeholder replaced by id.
func Fill(path string, query url.Values, id string) (string, url.Values) {
	replacer := strings.NewReplacer(placeholders[0], id, placeholders[1], id)
	filled := clone(query)
	for _, values := range filled {
		for i := range values {
			values[i] = replacer.Replace(values[i])
		}
	}
	return replacer.Replace(path), filled
}
