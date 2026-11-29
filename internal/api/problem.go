package api

import (
	"cmp"
	"encoding/json"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
)

// validationDetail is the detail of the platform's validation problems, whose members are all
// request fields, whatever their names.
const validationDetail = "Validation failed"

// standardMembers of a problem body are never request fields.
var standardMembers = []string{"type", "title", "status", "detail", "instance", "timestamp", "requestId"}

// problemError describes a response outside 2xx. The platform sends RFC 9457 problem bodies, with
// each failing field as a member of its own. Anything else is not repeated.
func problemError(response *Response, r *redactor) *clierr.Error {
	reason := cmp.Or(http.StatusText(response.Status), "HTTP "+strconv.Itoa(response.Status))
	body := problemBody(response)
	text := func(name string) string {
		s, _ := body[name].(string)
		return r.text(s)
	}
	title, detail := text("title"), text("detail")
	if title == "" && detail == "" {
		return clierr.FromStatus(response.Status, reason, reason)
	}
	e := clierr.FromStatus(response.Status, cmp.Or(title, reason), cmp.Or(detail, title))
	e.RequestID = text("requestId")
	if detail != validationDetail {
		e.Reason = text("code")
	}
	if response.Status == http.StatusBadRequest || response.Status == http.StatusUnprocessableEntity {
		e.Fields = failingFields(body, detail == validationDetail, r)
	}
	return e
}

// problemBody returns the members of a JSON body, or nil when there is none.
func problemBody(response *Response) map[string]any {
	contentType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || !strings.HasSuffix(contentType, "json") {
		return nil
	}
	var body map[string]any
	if json.Unmarshal(response.Body, &body) != nil {
		return nil
	}
	return body
}

func failingFields(body map[string]any, validation bool, r *redactor) map[string]string {
	fields := map[string]string{}
	for name, value := range body {
		message, isText := value.(string)
		if !isText || slices.Contains(standardMembers, name) || name == "code" && !validation {
			continue
		}
		fields[r.text(name)] = r.text(message)
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}
