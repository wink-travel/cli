package generate

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

// reservedCommands and reservedFlags are the names wink has already. A test of package cmd keeps
// them true; they are listed here so that the generator needs none of the code it writes.
var (
	reservedCommands = []string{"account", "analytics", "api", "auth", "booking", "commands", "completion", "config", "exit-codes", "help", "property", "rate", "schema", "skills", "version", "webhook"}
	reservedFlags    = []string{"account", "columns", "debug", "env", "help", "jq", "no-color", "output", "profile",
		"template", "timeout", "version", "yes"}
	// ownOptions are the options that a command declares itself, so that nothing else can be called that.
	ownOptions = []string{"data", "dry-run", "file", "if-match", "paginate"}
	nameShape  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// ReservedCommands are the names a group cannot have.
func ReservedCommands() []string { return slices.Clone(reservedCommands) }

// ReservedFlags are the names a flag of an operation cannot have.
func ReservedFlags() []string { return slices.Clone(reservedFlags) }

// Build turns one spec per group into the operations, one command each, sorted by name. overrides
// name those the rules cannot. Nothing is dropped or renamed to make way: it is an error.
func Build(specs map[string][]byte, overrides []Override) ([]operation.Operation, error) {
	return BuildWith(specs, overrides, Marks{})
}

// BuildWith is Build with the lists of destructive operations.
func BuildWith(specs map[string][]byte, overrides []Override, marks Marks) ([]operation.Operation, error) {
	names, err := overridesByOperation(overrides)
	if err != nil {
		return nil, err
	}
	var found []operation.Operation
	var failures []error
	// read are the places of accountGroup, whether or not their operations pass the checks.
	read := map[string]bool{}
	for _, group := range slices.Sorted(maps.Keys(specs)) {
		if slices.Contains(reservedCommands, group) {
			return nil, fmt.Errorf("the group %q is a command of wink already", group)
		}
		host, schemas, raws, err := readDocument(specs[group])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", group, err)
		}
		for _, raw := range raws {
			key := group + " " + raw.ID
			if group == accountGroup {
				read[raw.method+" "+raw.path] = true
			}
			o, err := describe(group, host, schemas, raw, names[key])
			delete(names, key)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s (%s %s): %w", key, raw.method, raw.path, err))
				continue
			}
			found = append(found, o)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(names)) {
		failures = append(failures, fmt.Errorf("the override of %s names an operation that is gone", key))
	}
	if _, given := specs[accountGroup]; given {
		failures = append(failures, goneExceptions(read)...)
	}
	slices.SortStableFunc(found, byName)
	found, unmarked := applyMarks(found, marks)
	if err := errors.Join(slices.Concat(failures, unmarked, clashes(found), sharedTools(found))...); err != nil {
		return nil, err
	}
	return found, nil
}

func byName(a, b operation.Operation) int {
	return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Resource, b.Resource), cmp.Compare(a.Verb, b.Verb))
}

func overridesByOperation(overrides []Override) (map[string]*Override, error) {
	names := map[string]*Override{}
	for _, o := range overrides {
		key := o.Group + " " + o.OperationID
		if names[key] != nil {
			return nil, fmt.Errorf("%s has two overrides", key)
		}
		names[key] = &o
	}
	return names, nil
}

func describe(group string, host operation.Host, schemas map[string]json.RawMessage, raw rawOperation, override *Override) (operation.Operation, error) {
	o := operation.Operation{Group: group, ID: raw.ID, Method: raw.method, Path: raw.path, Host: host,
		Deprecated: raw.Deprecated, Tools: slices.Compact(slices.Sorted(slices.Values(raw.MCPTools)))}
	o.Short, o.Long = help(raw.Description, raw.Deprecated)
	if err := name(&o, raw.Tags[0], override); err != nil {
		return o, err
	}
	if err := arguments(&o); err != nil {
		return o, err
	}
	if err := needs(&o, raw); err != nil {
		return o, err
	}
	found, err := answerOf(schemas, raw)
	o.Paged, o.NestedPage, o.Columns = found.paged, found.nested, found.columns
	if err != nil {
		return o, err
	}
	sent, err := bodyFieldsOf(schemas, raw, takenLabels(o))
	o.Fields, o.Others, o.Shapes, o.BodySchema = sent.fields, sent.others, sent.shapes, sent.schema
	o.Required, o.Nullable, o.Checked, o.ItemsChecked = sent.required, sent.nullable, sent.checked, sent.itemsChecked
	if err == nil && o.Upload {
		o.Part, o.Parts, err = uploadOf(schemas, raw)
	}
	return o, err
}

// name sets the resource and verb, from the override where it has them.
func name(o *operation.Operation, tag string, override *Override) error {
	resource := resourceName(o.Group, tag)
	verb := verbName(o.Group, resource, o.ID)
	shown := shownResource(o.Group, resource)
	if override != nil {
		if override.Method != o.Method || override.Path != o.Path {
			return fmt.Errorf("its override is for %s %s", override.Method, override.Path)
		}
		verb = cmp.Or(override.Verb, verb)
		if override.Resource != "" {
			resource, shown = override.Resource, override.Resource
		}
	}
	if shown == o.Group {
		shown = ""
	}
	for _, word := range []string{resource, verb} {
		if !nameShape.MatchString(word) {
			return fmt.Errorf("%q cannot name a command", word)
		}
	}
	o.Resource, o.Verb = shown, verb
	return nil
}

// clashes are the names that two operations have, or that are both a command and a group of them.
func clashes(found []operation.Operation) []error {
	taken := map[string][]string{}
	for _, o := range found {
		words := slices.DeleteFunc([]string{o.Group, o.Resource, o.Verb}, func(w string) bool { return w == "" })
		key := strings.Join(words, " ")
		taken[key] = append(taken[key], fmt.Sprintf("%s (%s %s)", o.ID, o.Method, o.Path))
	}
	var failures []error
	for _, key := range slices.Sorted(maps.Keys(taken)) {
		if len(taken[key]) > 1 {
			failures = append(failures, fmt.Errorf("%q names %s", key, strings.Join(taken[key], " and ")))
		}
	}
	for _, o := range found {
		parent := o.Group + " " + o.Resource
		if o.Resource != "" && taken[parent] != nil {
			failures = append(failures, fmt.Errorf("%q is both the command of %s and the group of %s",
				parent, strings.Join(taken[parent], ", "), o.ID))
		}
	}
	return failures
}
