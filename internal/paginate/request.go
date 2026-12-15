package paginate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

// How a request says which page it wants.
type style int

const (
	queryStyle style = iota // ?page= of a GET
	bodyStyle               // "page" of a POST
	gridStyle               // "skip" and "take" of a POST
)

// position is the page the current request asks for.
type position struct {
	style style
	page  int
	// skip is that of a first grid request, whose page depends on the size the server answers with.
	skip int
	// size is the page size the request asks for, or 0 where it names none.
	size int
	// later is set once the page is one that was worked out here.
	later bool
}

// Check reports a request whose pages cannot be followed. It sends nothing.
func Check(r api.Request) error {
	_, err := plan(r)
	return err
}

func plan(r api.Request) (position, error) {
	switch r.Method {
	case "", http.MethodGet:
		return planQuery(r.Query)
	case http.MethodPost:
		return planBody(r.Body)
	}
	return position{}, clierr.Usagef("--paginate works with GET, and with the POST of a list or grid, not with %s", r.Method)
}

func planQuery(query url.Values) (position, error) {
	at := position{style: queryStyle}
	if !query.Has("page") {
		return at, nil
	}
	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 0 {
		return position{}, clierr.Usagef("--paginate: the page in the query must be a number from 0")
	}
	at.page = page
	return at, nil
}

func planBody(body []byte) (position, error) {
	var members map[string]json.RawMessage
	refuse := func(why string) (position, error) { return position{}, clierr.Usagef("--paginate: %s", why) }
	if json.Unmarshal(body, &members) != nil || members == nil {
		return refuse("a POST needs a JSON object with page or size, or skip or take")
	}
	has := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { _, ok := members[name]; return ok })
	}
	byPage, byGrid := has("page", "size"), has("skip", "take")
	switch {
	case byPage == byGrid:
		return refuse("a POST needs either page or size, or else skip or take")
	case grouped(members["group"]):
		return refuse("a grouped grid cannot be followed: leave out group")
	}
	at := position{style: bodyStyle}
	counts := map[string]int{"page": 0, "size": 1, "skip": 0, "take": 1}
	for name, least := range counts {
		raw, ok := members[name]
		if !ok {
			continue
		}
		value, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
		if err != nil || value < least {
			return refuse(fmt.Sprintf("%s must be a number from %d", name, least))
		}
		switch name {
		case "page":
			at.page = value
		case "skip":
			at.skip = value
		case "size", "take":
			at.size = value
		}
	}
	if byGrid {
		at.style = gridStyle
	}
	return at, nil
}

// grouped reports a group that holds something: null and [] group nothing.
func grouped(raw json.RawMessage) bool {
	var groups []json.RawMessage
	return raw != nil && (json.Unmarshal(raw, &groups) != nil || len(groups) > 0)
}

// number is the page the answer must have, when the answer's size lets it be known.
func (p position) number(size int) (int, bool) {
	if p.style != gridStyle || p.later {
		return p.page, true
	}
	if p.skip == 0 {
		return 0, true
	}
	if size < 1 || p.skip%size != 0 {
		return 0, false
	}
	return p.skip / size, true
}

func (p position) following(page int) position {
	return position{style: p.style, page: page, size: p.size, later: true}
}

// next is first changed to ask for page, in pages of size.
func (p position) next(first api.Request, page, size int) (api.Request, error) {
	request := first
	if p.style == queryStyle {
		query := url.Values{}
		maps.Copy(query, first.Query)
		query["page"] = []string{strconv.Itoa(page)}
		request.Query = query
		return request, nil
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(first.Body, &members); err != nil {
		return api.Request{}, err
	}
	changes := map[string]string{"page": strconv.Itoa(page)}
	if p.style == gridStyle {
		// The platform takes only a skip that is a multiple of take.
		changes = map[string]string{"skip": strconv.Itoa(page * size), "take": strconv.Itoa(size)}
	}
	body, err := encode(replaced(members, changes))
	request.Body = body
	return request, err
}
