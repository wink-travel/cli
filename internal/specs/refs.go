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
	"$defs", "callbacks", "content", "definitions", "dependentSchemas", "encoding", "headers", "parameters",
	"pathItems", "patternProperties", "properties", "requestBodies", "schemas", "securitySchemes",
	"variables", "webhooks",
}

// How the members of an object are to be understood.
type reading int

const (
	asKeywords   reading = iota // an object of the specification
	asNames                     // a map of names to such objects
	asPaths                     // the same for paths, which may also hold extensions
	asExamples                  // a map of names to Example Objects
	asExample                   // an Example Object, whose "value" is sample data
	asLinks                     // a map of names to Link Objects
	asLink                      // a Link Object, whose "requestBody" and "parameters" are literal values
	asResponses                 // an operation's responses, which may also hold extensions
	asComponents                // the components, each member of which is a map of names
)

// isMap reports a reading under which "$ref" would be a name rather than a reference.
func (r reading) isMap() bool {
	return r == asNames || r == asPaths || r == asExamples || r == asLinks || r == asResponses || r == asComponents
}

// checkRefs reports a $ref anywhere in node that does not resolve within root.
func checkRefs(root, node any, as reading) error {
	switch value := node.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok && !as.isMap() && !resolves(root, ref) {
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

// within says how to read the member of that name, or that it holds free-form values only.
func within(as reading, name string, member any) (next reading, skip bool) {
	switch as {
	case asNames:
		return asKeywords, false
	case asPaths, asResponses:
		return asKeywords, strings.HasPrefix(name, "x-")
	case asComponents:
		return component(name), strings.HasPrefix(name, "x-")
	case asExamples:
		return asExample, false
	case asLinks:
		return asLink, false
	}
	switch {
	case strings.HasPrefix(name, "x-"), slices.Contains(literals, name),
		as == asExample && name == "value",
		as == asLink && (name == "requestBody" || name == "parameters"):
		return asKeywords, true
	case name == "examples":
		// In a schema it is a list of samples, elsewhere a map of Example Objects.
		_, list := member.([]any)
		return asExamples, list
	case name == "paths":
		return asPaths, false
	case name == "responses":
		return asResponses, false
	case name == "components":
		return asComponents, false
	case name == "links":
		return asLinks, false
	case slices.Contains(nameMaps, name):
		return asNames, false
	}
	return asKeywords, false
}

// component says how to read the member of that name under components. Here every key below it is a
// name, also one starting with "x-".
func component(name string) reading {
	switch name {
	case "examples":
		return asExamples
	case "links":
		return asLinks
	}
	return asNames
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
