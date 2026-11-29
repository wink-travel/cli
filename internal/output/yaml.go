package output

import (
	"encoding/json"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

func writeYAML(w io.Writer, data any) error {
	return encodeYAML(w, yamlNode(data))
}

func encodeYAML(w io.Writer, root *yaml.Node) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	if err := encoder.Encode(root); err != nil {
		return err
	}
	return encoder.Close()
}

// yamlNode builds the document by hand: the encoder would write a json.Number as a quoted string.
func yamlNode(value any) *yaml.Node {
	node := &yaml.Node{Kind: yaml.ScalarNode}
	switch v := value.(type) {
	case map[string]any:
		node.Kind = yaml.MappingNode
		for _, key := range slices.Sorted(maps.Keys(v)) {
			node.Content = append(node.Content, yamlNode(key), yamlNode(v[key]))
		}
	case []any:
		node.Kind = yaml.SequenceNode
		for _, item := range v {
			node.Content = append(node.Content, yamlNode(item))
		}
	case string:
		node.SetString(v)
		// The encoder would write these as a block that starts with a tab, which does not parse.
		if strings.Contains(v, "\n") && strings.HasPrefix(strings.TrimLeft(v, " \r\n"), "\t") {
			node.Style = yaml.DoubleQuotedStyle
		}
	case json.Number:
		// No tag: the digits are written as they are, whatever their size.
		node.Value = v.String()
	case bool:
		node.Value = strconv.FormatBool(v)
	default:
		node.Value = "null"
	}
	return node
}
