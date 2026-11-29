package output

// mapValue returns a copy of a normalized value with leaf applied to everything that is not a
// map or a list.
func mapValue(value any, leaf func(any) any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			result[key] = mapValue(item, leaf)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = mapValue(item, leaf)
		}
		return result
	default:
		return leaf(value)
	}
}

// sanitizeValue returns a copy of data with every key and string made safe for a terminal.
func sanitizeValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			result[Sanitize(key)] = sanitizeValue(item)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = sanitizeValue(item)
		}
		return result
	case string:
		return Sanitize(v)
	default:
		return v
	}
}
