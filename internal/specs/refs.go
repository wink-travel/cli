package specs

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Keywords whose value is sample data: what looks like a reference there is not one.
var literals = []string{"const", "default", "enum", "example"}

// Members whose own members are names chosen by the author, so none of them is a keyword.
var nameMaps = []string{
	"$defs", "callbacks", "content", "definitions", "encoding", "headers", "links", "parameters", "pathItems",
	"paths", "patternProperties", "properties", "requestBodies", "responses", "schemas", "securitySchemes",
	"variables", "webhooks",
}

// How the members of an object are to be understood.
type reading int

const (
	asKeywords reading = iota // an object of the specification
	asNames                   // a map of names to such objects
	asExamples                // a map of names to Example Objects, whose "value" is sample data
	asExample                 // an Example Object
)

// checkRefs reports a $ref anywhere in node that does not resolve within root.
func checkRefs(root, node any, as reading) error {
	switch value := node.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok && as != asNames && as != asExamples && !resolves(root, ref) {
			return fmt.Errorf("the reference %q does not resolve", ref)
		}
		for name, member := range value {
			next, skip := within(as, name, member)
			if skip {
				continue
			}
			if err := checkRefs(root, member, next); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range value {
			if err := checkRefs(root, item, asKeywords); err != nil {
				return err
			}
		}
	}
	return nil
}

// within says how to read the member of that name, or that it holds sample data only.
func within(as reading, name string, member any) (next reading, skip bool) {
	switch {
	case as == asNames:
		return asKeywords, false
	case as == asExamples:
		return asExample, false
	case as == asExample && name == "value", slices.Contains(literals, name):
		return asKeywords, true
	case name == "examples":
		// In a schema it is a list of samples, elsewhere a map of Example Objects.
		_, list := member.([]any)
		return asExamples, list
	case slices.Contains(nameMaps, name):
		return asNames, false
	}
	return asKeywords, false
}

// resolves follows a JSON pointer in a URI fragment, such as "#/components/schemas/A".
func resolves(root any, ref string) bool {
	fragment, ok := strings.CutPrefix(ref, "#/")
	if !ok {
		return false
	}
	pointer, err := url.PathUnescape(fragment)
	if err != nil {
		return false
	}
	unescape := strings.NewReplacer("~1", "/", "~0", "~")
	current := root
	for _, part := range strings.Split(pointer, "/") {
		switch value := current.(type) {
		case map[string]any:
			if current, ok = value[unescape.Replace(part)]; !ok {
				return false
			}
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(value) {
				return false
			}
			current = value[i]
		default:
			return false
		}
	}
	return true
}
