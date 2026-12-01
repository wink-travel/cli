package generate

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

const (
	// accountParameter is the path parameter that stands for a managing entity.
	accountParameter = "managingEntityIdentifier"
	accountGroup     = "settings"
)

var (
	pathShape = regexp.MustCompile(`^[A-Za-z0-9/._~{}-]+$`)
	template  = regexp.MustCompile(`^\{([^{}]+)\}$`)

	// accountIsNamed are the operations of accountGroup whose account is not the one in force: one deletes it, and in
	// the others it is the account that sent an invitation. Filling it in could act on an account
	// nobody named.
	accountIsNamed = []string{
		"DELETE /api/managing-entity/{managingEntityIdentifier}",
		"POST /api/manager/invite/{managingEntityIdentifier}/accept",
		"DELETE /api/manager/invite/{managingEntityIdentifier}/reject",
	}
	// accountIsInForce are the paths under which it is.
	accountIsInForce = []string{"/api/managing-entity/", "/api/public/", "/api/cal/property/"}
)

func parametersOf(path string) ([]string, error) {
	if !pathShape.MatchString(path) {
		return nil, errors.New("the path holds a character wink would not send as it is")
	}
	var names []string
	for _, segment := range strings.Split(path, "/") {
		if !strings.ContainsAny(segment, "{}") {
			continue
		}
		match := template.FindStringSubmatch(segment)
		if match == nil || slices.Contains(names, match[1]) {
			return nil, fmt.Errorf("%q is not a parameter of its own", segment)
		}
		names = append(names, match[1])
	}
	return names, nil
}

// goneExceptions are the entries of accountIsNamed that no operation of their group matches. Moved
// elsewhere, such an operation could take the account in force, so that has to be looked at.
func goneExceptions(found []operation.Operation) []error {
	there := map[string]bool{}
	for _, o := range found {
		if o.Group == accountGroup {
			there[o.Method+" "+o.Path] = true
		}
	}
	var failures []error
	for _, place := range accountIsNamed {
		if !there[place] {
			failures = append(failures, fmt.Errorf(
				"%s is gone from %s: it never takes the account in force, so find where it went and say so in the generator",
				place, accountGroup))
		}
	}
	return failures
}

// arguments says where each parameter of the path comes from.
func arguments(o *operation.Operation) error {
	names, err := parametersOf(o.Path)
	if err != nil {
		return err
	}
	if i := slices.Index(names, accountParameter); i >= 0 {
		names = slices.Delete(names, i, i+1)
		switch {
		case slices.Contains(accountIsNamed, o.Method+" "+o.Path):
			o.Positional = operation.Param{Name: accountParameter, Label: "account-id"}
			o.PositionalIsAccount = true
		case slices.ContainsFunc(accountIsInForce, func(prefix string) bool { return strings.HasPrefix(o.Path, prefix) }):
			o.Account = accountParameter
		default:
			return fmt.Errorf("it is not known whose {%s} this is: say so in the generator", accountParameter)
		}
	}
	if o.PositionalIsAccount && len(names) > 0 {
		return errors.New("an operation that is given its account takes no other parameter")
	}
	if len(names) == 0 {
		return nil
	}
	return labelled(o, names)
}

// labelled makes the last parameter the argument and those before it flags.
func labelled(o *operation.Operation, names []string) error {
	used := slices.Clone(reservedFlags)
	params := make([]operation.Param, len(names))
	for i, name := range names {
		label := flagLabel(name)
		if !nameShape.MatchString(label) || slices.Contains(used, label) {
			return fmt.Errorf("{%s} cannot be the flag or argument %q", name, label)
		}
		used = append(used, label)
		params[i] = operation.Param{Name: name, Label: label}
	}
	last := len(params) - 1
	o.Positional = params[last]
	if last > 0 {
		o.Flags = params[:last]
	}
	return nil
}

// needs records what the operation requires besides its path. What cannot be recorded is an error:
// the command would send a request without it.
func needs(o *operation.Operation, raw rawOperation) error {
	for _, p := range raw.Parameters {
		switch {
		case p.Ref != "":
			return fmt.Errorf("the parameter %s is a $ref, which the generator does not follow", p.Ref)
		case p.In == "query" && p.Required:
			o.Query = append(o.Query, p.Name)
		case p.In != "path" && p.In != "query" && p.Required:
			return fmt.Errorf("it requires the %s %q, which wink cannot send", p.In, p.Name)
		}
	}
	if raw.Body == nil {
		return nil
	}
	if raw.Body.Ref != "" {
		return fmt.Errorf("the request body %s is a $ref, which the generator does not follow", raw.Body.Ref)
	}
	o.Body = raw.Body.Required
	for kind := range raw.Body.Content {
		o.Upload = o.Upload || strings.HasPrefix(kind, "multipart/")
	}
	return nil
}
