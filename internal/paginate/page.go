package paginate

import (
	"bytes"
	"encoding/json"
	"maps"
	"strconv"
)

// page is one answer of a list or grid.
type page struct {
	envelope                                map[string]json.RawMessage
	items                                   []json.RawMessage
	number, size, totalPages, totalElements int
}

// readPage reads the platform's page object, and reports whether body is one.
func readPage(body []byte) (page, bool) {
	var p page
	if json.Unmarshal(body, &p.envelope) != nil {
		return page{}, false
	}
	// A null decodes into a nil slice without an error, so it is told apart by that.
	if json.Unmarshal(p.envelope["content"], &p.items) != nil || p.items == nil {
		return page{}, false
	}
	for name, value := range map[string]*int{
		"number": &p.number, "size": &p.size, "totalPages": &p.totalPages, "totalElements": &p.totalElements,
	} {
		n, err := strconv.Atoi(string(p.envelope[name]))
		if err != nil {
			return page{}, false
		}
		*value = n
	}
	return p, true
}

// replaced is a copy of members with the changes, each written as JSON.
func replaced(members map[string]json.RawMessage, changes map[string]string) map[string]json.RawMessage {
	result := maps.Clone(members)
	for name, value := range changes {
		result[name] = json.RawMessage(value)
	}
	return result
}

// encode writes v as JSON, leaving <, > and & as they are.
func encode(v any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}
