package generate

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wink-travel/cli/internal/operation"
)

var servers = map[string]operation.Host{
	"https://api.wink.travel":          operation.API,
	"https://integrations.wink.travel": operation.Integrations,
}

// methods are in the order they are read in.
var methods = []string{"delete", "get", "head", "options", "patch", "post", "put", "trace"}

type schema struct {
	Ref    string `json:"$ref"`
	Type   string
	Format string
	Enum   []json.RawMessage
	Items  *struct {
		Type string
		Enum []json.RawMessage
	}
}

type parameter struct {
	Ref      string `json:"$ref"`
	Name     string
	In       string
	Required bool
	Schema   *schema
	// Style, Explode and Content change how a value is written in the query; only the plain form is sent.
	Style   string
	Explode *bool
	// AllowReserved changes how a value is encoded, which wink does not.
	AllowReserved bool
	Content       json.RawMessage
}

type requestBody struct {
	Ref      string `json:"$ref"`
	Required bool
	Content  map[string]json.RawMessage
}

// rawOperation is an operation as its spec has it. parameters hold those of its path as well.
type rawOperation struct {
	method, path string
	ID           string            `json:"operationId"`
	Description  string            `json:"description"`
	Tags         []string          `json:"tags"`
	Deprecated   bool              `json:"deprecated"`
	Parameters   []parameter       `json:"parameters"`
	Body         *requestBody      `json:"requestBody"`
	Servers      []json.RawMessage `json:"servers"`
}

// readDocument reads the server and the operations of a spec, in the order of their paths.
func readDocument(body []byte) (operation.Host, []rawOperation, error) {
	var doc struct {
		Servers []struct{ URL string }
		Paths   map[string]json.RawMessage
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", nil, err
	}
	if len(doc.Servers) != 1 {
		return "", nil, errors.New("it does not name one server")
	}
	host, known := servers[doc.Servers[0].URL]
	if !known {
		return "", nil, fmt.Errorf("the server %q is not one wink knows", doc.Servers[0].URL)
	}
	var found []rawOperation
	for _, path := range slices.Sorted(maps.Keys(doc.Paths)) {
		if strings.HasPrefix(path, "x-") {
			continue
		}
		operations, err := readPath(path, doc.Paths[path])
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", path, err)
		}
		found = append(found, operations...)
	}
	return host, found, nil
}

func readPath(path string, raw json.RawMessage) ([]rawOperation, error) {
	var item map[string]json.RawMessage
	if err := json.Unmarshal(raw, &item); err != nil {
		return nil, err
	}
	// Either would change what is sent where, and neither is followed.
	for _, member := range []string{"$ref", "servers"} {
		if _, has := item[member]; has {
			return nil, fmt.Errorf("it has %q, which the generator does not follow", member)
		}
	}
	var shared []parameter
	if raw, has := item["parameters"]; has {
		if err := json.Unmarshal(raw, &shared); err != nil {
			return nil, err
		}
	}
	var found []rawOperation
	for _, method := range methods {
		raw, has := item[method]
		if !has {
			continue
		}
		o := rawOperation{method: strings.ToUpper(method), path: path}
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, err
		}
		if o.ID == "" || len(o.Tags) != 1 || len(o.Servers) > 0 {
			return nil, fmt.Errorf("%s %q needs an operationId, one tag and no server of its own", o.method, o.ID)
		}
		o.Parameters = slices.Concat(shared, o.Parameters)
		found = append(found, o)
	}
	return found, nil
}
