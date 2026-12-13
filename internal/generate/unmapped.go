package generate

import (
	_ "embed"
	"fmt"

	"go.yaml.in/yaml/v3"
)

//go:embed unmapped.yaml
var unmappedYAML []byte

// Unmapped are the MCP tools that have no command, from unmapped.yaml.
func Unmapped() ([]string, error) {
	var tools []string
	if err := yaml.Unmarshal(unmappedYAML, &tools); err != nil {
		return nil, fmt.Errorf("unmapped.yaml: %w", err)
	}
	return tools, nil
}
