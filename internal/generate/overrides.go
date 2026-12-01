package generate

import (
	"bytes"
	_ "embed" // for the committed overrides
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

//go:embed overrides.yaml
var committedOverrides []byte

// Override gives an operation a name the rules would not. Method and path are recorded so that an
// operationId that moves to another operation does not take the name along.
type Override struct {
	Group       string `yaml:"group"`
	OperationID string `yaml:"operationId"`
	Method      string `yaml:"method"`
	Path        string `yaml:"path"`
	Resource    string `yaml:"resource"`
	Verb        string `yaml:"verb"`
}

func parseOverrides(body []byte) ([]Override, error) {
	var found []Override
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	decoder.KnownFields(true)
	if err := decoder.Decode(&found); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("overrides: %w", err)
	}
	for _, o := range found {
		if o.Group == "" || o.OperationID == "" || o.Method == "" || o.Path == "" || o.Resource+o.Verb == "" {
			return nil, fmt.Errorf("overrides: %q needs group, operationId, method, path and a resource or verb", o.OperationID)
		}
	}
	return found, nil
}
