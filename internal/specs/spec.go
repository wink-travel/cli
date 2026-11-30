// Package specs keeps a checked copy of the platform's published OpenAPI specs.
package specs

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/output"
)

// Groups are the REST groups the platform publishes, sorted. The partner group is gRPC and is left
// out.
var Groups = []string{
	"booking-engine", "channel-manager", "extranet", "link-manager", "payment", "reference",
	"settings", "social", "studio", "travel-agent", "user", "webhooks",
}

var methods = []string{"delete", "get", "head", "options", "patch", "post", "put", "trace"}

// Operation is one method of one path.
type Operation struct{ Method, Path, ID string }

// Spec is what is read out of one document.
type Spec struct {
	Version string
	// Operations can be called. Events are the webhooks the platform sends, whose Path is the name
	// of the event: they are checked and compared, and no command calls them.
	Operations, Events []Operation
}

type openAPI struct {
	OpenAPI  string                   `json:"openapi"`
	Info     struct{ Version string } `json:"info"`
	Paths    items                    `json:"paths"`
	Webhooks items                    `json:"webhooks"`
}

// items are the paths or events, each normally an object of its methods.
type items map[string]json.RawMessage

// What a summary quotes: nothing in these can end a code span or start a line of its own.
var versionShape = regexp.MustCompile(`^[0-9A-Za-z.+-]+$`)

func quotable(s string) bool { return !strings.Contains(s, "`") && output.Sanitize(s) == s }

// Read checks that body is a document the command generator can rely on, and reads it. This is not
// a full OpenAPI validation.
func Read(body []byte) (Spec, error) {
	var doc openAPI
	if err := json.Unmarshal(body, &doc); err != nil {
		return Spec{}, fmt.Errorf("it is not a JSON document: %w", err)
	}
	switch {
	case !strings.HasPrefix(doc.OpenAPI, "3."):
		return Spec{}, fmt.Errorf("its openapi version is %q, not 3", doc.OpenAPI)
	case !versionShape.MatchString(doc.Info.Version):
		return Spec{}, errors.New("it has no info.version made of letters, digits, dots, + and -")
	case len(doc.Paths) == 0:
		return Spec{}, errors.New("it has no paths")
	}
	// An operationId is unique across paths and webhooks.
	seen := map[string]bool{}
	operations, err := operationsOf(doc.Paths, seen, true)
	if err != nil {
		return Spec{}, err
	}
	events, err := operationsOf(doc.Webhooks, seen, false)
	if err != nil {
		return Spec{}, err
	}
	var whole any
	if err := json.Unmarshal(body, &whole); err != nil {
		return Spec{}, err
	}
	return Spec{Version: doc.Info.Version, Operations: operations, Events: events}, checkRefs(whole, whole, asKeywords)
}

// operationsOf reads paths or events. extensions says that names starting with "x-" are extensions,
// as they are under paths; an event may be called anything.
func operationsOf(paths items, seen map[string]bool, extensions bool) ([]Operation, error) {
	var found []Operation
	for path, raw := range paths {
		if extensions && strings.HasPrefix(path, "x-") {
			continue
		}
		var item map[string]json.RawMessage
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("%q is not an object of operations", path)
		}
		// Passing over it would lose the operations behind it without a word.
		if _, shared := item["$ref"]; shared {
			return nil, fmt.Errorf("%q takes its operations from a $ref, which wink does not follow yet", path)
		}
		for _, method := range methods {
			raw, ok := item[method]
			if !ok {
				continue
			}
			var operation struct {
				ID string `json:"operationId"`
			}
			name := strings.ToUpper(method)
			if err := json.Unmarshal(raw, &operation); err != nil || operation.ID == "" {
				return nil, fmt.Errorf("%s %s has no operationId", name, path)
			}
			if !quotable(path) || !quotable(operation.ID) {
				return nil, fmt.Errorf("%s %q has a backtick or control character in its name or operationId", name, path)
			}
			if seen[operation.ID] {
				return nil, fmt.Errorf("the operationId %q is used twice", operation.ID)
			}
			seen[operation.ID] = true
			found = append(found, Operation{name, path, operation.ID})
		}
	}
	slices.SortFunc(found, byPlace)
	return found, nil
}

func byPlace(a, b Operation) int {
	return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
}
