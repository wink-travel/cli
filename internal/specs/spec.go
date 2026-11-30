// Package specs keeps a checked copy of the platform's published OpenAPI specs.
package specs

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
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
	Version    string
	Operations []Operation
}

type openAPI struct {
	OpenAPI string                                `json:"openapi"`
	Info    struct{ Version string }              `json:"info"`
	Paths   map[string]map[string]json.RawMessage `json:"paths"`
}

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
	case doc.Info.Version == "":
		return Spec{}, errors.New("it has no info.version")
	case len(doc.Paths) == 0:
		return Spec{}, errors.New("it has no paths")
	}
	operations, err := operationsOf(doc)
	if err != nil {
		return Spec{}, err
	}
	var whole any
	if err := json.Unmarshal(body, &whole); err != nil {
		return Spec{}, err
	}
	return Spec{doc.Info.Version, operations}, checkRefs(whole, whole)
}

func operationsOf(doc openAPI) ([]Operation, error) {
	var found []Operation
	seen := map[string]bool{}
	for path, item := range doc.Paths {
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

// checkRefs reports a $ref anywhere in node that does not resolve within root.
func checkRefs(root, node any) error {
	switch value := node.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok && !resolves(root, ref) {
			return fmt.Errorf("the reference %q does not resolve", ref)
		}
		for _, member := range value {
			if err := checkRefs(root, member); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range value {
			if err := checkRefs(root, item); err != nil {
				return err
			}
		}
	}
	return nil
}

// resolves follows a JSON pointer such as "#/components/schemas/A".
func resolves(root any, ref string) bool {
	pointer, ok := strings.CutPrefix(ref, "#/")
	if !ok {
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
