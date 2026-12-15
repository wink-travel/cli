package paginate

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"strconv"
)

// nestedMember is where a grid answer holds its page, next to members such as "list" or "funds".
const nestedMember = "page"

// page is one answer of a list or grid.
type page struct {
	// outer is the whole answer when the page is nested in it, and nil when the answer is the page.
	outer                                   map[string]json.RawMessage
	envelope                                map[string]json.RawMessage
	items                                   []json.RawMessage
	number, size, totalPages, totalElements int
}

// readPage reads an answer of a list or grid: the platform's page object, or an object that holds one
// as "page". It reports whether body is either.
func readPage(body []byte) (page, bool) {
	if p, ok := readObject(body); ok {
		return p, true
	}
	var outer map[string]json.RawMessage
	if json.Unmarshal(body, &outer) != nil {
		return page{}, false
	}
	p, ok := readObject(outer[nestedMember])
	p.outer = outer
	return p, ok
}

// mayGoOn reports a nested page after which there can be more than totalPages says. There the total
// can be only a lower bound, and then "last" stays false as long as full pages come back, so only a
// short page or "last" ends the list. requested is the size that was asked for, or 0 when not known.
func (p page) mayGoOn(requested int) bool {
	return p.outer != nil && MayGoOn(len(p.items), p.size, requested, string(p.envelope["last"]) == "true")
}

// MayGoOn reports whether a page of rows items may be followed by more: it is full and not the last.
// The size asked for decides what full is, and the size the answer gives does where that is not known.
func MayGoOn(rows, answered, requested int, last bool) bool {
	size := cmp.Or(requested, answered)
	return size > 0 && rows >= size && !last
}

// readObject reads the platform's page object, and reports whether body is one.
func readObject(body []byte) (page, bool) {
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
