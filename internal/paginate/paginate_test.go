package paginate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

const huge = "12345678901234567890"

// server is a fake list of items. It reads page and size from the query or the body, or skip and
// take of a grid.
type server struct {
	items       int
	maxSize     int
	defaultSize int
	sent        []api.Request
	// answer, when it returns true, replaces the answer to request n, from 1.
	answer func(n int) (*api.Response, error, bool)
}

func (s *server) send(_ context.Context, r api.Request) (*api.Response, error) {
	s.sent = append(s.sent, r)
	if s.answer != nil {
		if response, err, replaced := s.answer(len(s.sent)); replaced {
			return response, err
		}
	}
	values := map[string]int{}
	for name := range r.Query {
		if n, err := strconv.Atoi(r.Query.Get(name)); err == nil {
			values[name] = n
		}
	}
	var body map[string]any
	_ = json.Unmarshal(r.Body, &body)
	for name, value := range body {
		if n, ok := value.(float64); ok {
			values[name] = int(n)
		}
	}
	size := s.defaultSize
	for _, name := range []string{"size", "take"} {
		if n, ok := values[name]; ok {
			size = n
		}
	}
	if s.maxSize > 0 {
		size = min(size, s.maxSize)
	}
	number := values["page"]
	if skip, ok := values["skip"]; ok {
		if skip%size != 0 {
			return nil, &clierr.Error{Code: clierr.Usage, Detail: "skip is not a multiple of take"}
		}
		number = skip / size
	}
	return pageOf(s.items, number, size), nil
}

func pageOf(total, number, size int) *api.Response {
	var content []string
	for i := number * size; i < min(total, (number+1)*size); i++ {
		content = append(content, fmt.Sprintf(`{"n":%d,"big":%s}`, i, huge))
	}
	return answered(fmt.Sprintf(`{"content":[%s],"number":%d,"size":%d,"totalPages":%d,"totalElements":%d,`+
		`"numberOfElements":%d,"first":%t,"last":%t,"kept":"<yes>"}`, strings.Join(content, ","), number, size,
		(total+size-1)/size, total, len(content), number == 0, (number+1)*size >= total))
}

func answered(body string) *api.Response {
	return &api.Response{Status: http.StatusOK, Body: []byte(body)}
}

func newServer() *server { return &server{items: 5, defaultSize: 2} }

func post(body string) api.Request {
	return api.Request{Method: http.MethodPost, Path: "/api/x/grid", Body: []byte(body)}
}

type merged struct {
	Content []struct {
		N int
	}
	Number, Size, TotalPages, TotalElements, NumberOfElements int
	First, Last                                               bool
	Kept                                                      string
}

func all(t *testing.T, s *server, first api.Request) (merged, []int) {
	t.Helper()
	body, status, err := All(context.Background(), s.send, first)
	if err != nil || status != http.StatusOK {
		t.Fatalf("%d %v", status, err)
	}
	var result merged
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	var numbers []int
	for _, item := range result.Content {
		numbers = append(numbers, item.N)
	}
	return result, numbers
}

func TestCheck(t *testing.T) {
	good := []api.Request{
		{}, {Method: "GET", Query: url.Values{"page": {"2"}}},
		post(`{"page":0}`), post(`{"size":5}`), post(`{"skip":0}`), post(`{"take":5}`), post(`{"take":5,"group":[]}`),
		post(`{"take":5,"group":null}`),
	}
	for _, r := range good {
		if err := Check(r); err != nil {
			t.Errorf("%s %s: %v", r.Method, r.Body, err)
		}
	}
	bad := []api.Request{
		{Method: "PUT"}, {Method: "PATCH"}, {Method: "DELETE"}, {Method: "HEAD"},
		post(""), post("[]"), post("null"), post(`{"name":"x"}`), post(`{"page":0,"take":5}`),
		post(`{"take":5,"group":[{"field":"x"}]}`), post(`{"page":"2"}`), post(`{"skip":-1}`), post(`{"take":0}`),
		post(`{"size":1.5}`), {Query: url.Values{"page": {"x"}}},
	}
	for _, r := range bad {
		if clierr.CodeOf(Check(r)) != clierr.Usage {
			t.Errorf("%s %s %v: %v", r.Method, r.Body, r.Query, Check(r))
		}
	}
	s := newServer()
	if _, _, err := All(context.Background(), s.send, post("[]")); clierr.CodeOf(err) != clierr.Usage || len(s.sent) != 0 {
		t.Errorf("%v, %d sent", err, len(s.sent))
	}
}

func TestEveryStyle(t *testing.T) {
	for name, first := range map[string]api.Request{
		"get":  {Path: "/api/x", Query: url.Values{"q": {"kept"}}},
		"page": post(`{"page":0,"size":2,"filter":"kept"}`),
		"grid": post(`{"take":2,"filter":"kept","sort":"kept"}`),
	} {
		s := newServer()
		_, numbers := all(t, s, first)
		if !slices.Equal(numbers, []int{0, 1, 2, 3, 4}) || len(s.sent) != 3 {
			t.Errorf("%s: %v in %d requests", name, numbers, len(s.sent))
			continue
		}
		last := s.sent[2]
		switch name {
		case "get":
			if s.sent[1].Query.Encode() != "page=1&q=kept" || last.Query.Encode() != "page=2&q=kept" {
				t.Errorf("%v %v", s.sent[1].Query, last.Query)
			}
		case "page":
			if string(last.Body) != `{"filter":"kept","page":2,"size":2}` {
				t.Errorf("%s", last.Body)
			}
		case "grid":
			if string(s.sent[1].Body) != `{"filter":"kept","skip":2,"sort":"kept","take":2}` ||
				string(last.Body) != `{"filter":"kept","skip":4,"sort":"kept","take":2}` {
				t.Errorf("%s %s", s.sent[1].Body, last.Body)
			}
		}
	}
}

func TestGridAdvancesByPageSize(t *testing.T) {
	s := &server{items: 5, defaultSize: 2, maxSize: 2}
	if _, numbers := all(t, s, post(`{"take":500}`)); len(numbers) != 5 {
		t.Errorf("%v", numbers)
	}
}

func TestGridWithoutTake(t *testing.T) {
	s := newServer()
	if _, numbers := all(t, s, post(`{"skip":0}`)); len(numbers) != 5 || string(s.sent[1].Body) != `{"skip":2,"take":2}` {
		t.Errorf("%v", numbers)
	}
}

func TestStartingPartway(t *testing.T) {
	for _, first := range []api.Request{
		{Query: url.Values{"page": {"1"}}}, post(`{"page":1}`), post(`{"skip":2,"take":2}`), post(`{"skip":2}`),
	} {
		result, numbers := all(t, newServer(), first)
		if !slices.Equal(numbers, []int{2, 3, 4}) || result.TotalElements != 5 || result.NumberOfElements != 3 {
			t.Errorf("%v %s: %v %+v", first.Query, first.Body, numbers, result)
		}
	}
}

func TestMergedPage(t *testing.T) {
	result, _ := all(t, newServer(), api.Request{})
	if result.Number != 0 || result.TotalPages != 1 || result.Size != 5 || result.NumberOfElements != 5 ||
		result.TotalElements != 5 || !result.First || !result.Last || result.Kept != "<yes>" {
		t.Errorf("%+v", result)
	}
	body, _, err := All(context.Background(), (&server{defaultSize: 2}).send, api.Request{})
	if err != nil || !bytes.Contains(body, []byte(`"content":[]`)) || !bytes.Contains(body, []byte(`"totalPages":0`)) {
		t.Errorf("%s %v", body, err)
	}
}

// refused is a failure of All that returned nothing.
func refused(t *testing.T, s *server, first api.Request, requests int, parts ...string) {
	t.Helper()
	body, _, err := All(context.Background(), s.send, first)
	if clierr.CodeOf(err) != clierr.General || body != nil || len(s.sent) != requests {
		t.Fatalf("%v, %q, %d requests", err, body, len(s.sent))
	}
	for _, part := range parts {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("%q does not mention %q", err, part)
		}
	}
	if strings.Contains(err.Error(), "run ") {
		t.Errorf("%q tells to run it", err)
	}
}

func TestNotAPage(t *testing.T) {
	for _, body := range []string{
		"[]", `{"list":[],"page":{}}`, "", "x", "null", `{"content":null,"number":0,"size":1,"totalPages":1,"totalElements":0}`,
		`{"content":[],"number":0,"size":0,"totalPages":3,"totalElements":3}`,
	} {
		for _, first := range []api.Request{{}, post(`{"size":1}`)} {
			s := &server{answer: func(int) (*api.Response, error, bool) { return answered(body), nil, true }}
			refused(t, s, first, 1, "sent", "200", "--paginate")
			_, _, err := All(context.Background(), s.send, first)
			if strings.Contains(err.Error(), "do not send it again") != (first.Method == http.MethodPost) {
				t.Errorf("%s %q: %v", first.Method, body, err)
			}
		}
	}
}

func TestIgnoredPage(t *testing.T) {
	s := &server{answer: func(int) (*api.Response, error, bool) { return pageOf(5, 0, 2), nil, true }}
	refused(t, s, api.Request{}, 2, "page 2", "sent", "200")
	s.sent = nil
	refused(t, s, post(`{"size":2}`), 2, "page 2", "sent", "200", "do not send it again")
}

func TestNeverEnding(t *testing.T) {
	s := &server{answer: func(n int) (*api.Response, error, bool) { return pageOf(2*n+2, n-1, 2), nil, true }}
	refused(t, s, api.Request{}, MaxPages, "10000", "sent", "200")
	s.sent = nil
	refused(t, s, post(`{"size":2}`), MaxPages, "10000", "do not send it again")
}

func TestAPageFails(t *testing.T) {
	failure := &clierr.Error{Code: clierr.RateLimited, Status: 429, Detail: "slow down", RequestID: "r-1",
		Fields: map[string]string{"a": "b"}}
	s := newServer()
	s.answer = func(n int) (*api.Response, error, bool) { return &api.Response{Status: 429}, failure, n == 3 }
	body, _, err := All(context.Background(), s.send, api.Request{})
	var typed *clierr.Error
	if !errors.As(err, &typed) || typed.Code != clierr.RateLimited || typed.RequestID != "r-1" || typed.Fields["a"] != "b" ||
		typed.Detail != "page 3: slow down" || body != nil {
		t.Errorf("%+v %q", err, body)
	}
	if failure.Detail != "slow down" {
		t.Error("the error given was changed")
	}
}

// A list that cannot be finished is not started on: the first answer already says so.
func TestTooManyPages(t *testing.T) {
	s := &server{answer: func(int) (*api.Response, error, bool) { return pageOf(2*(MaxPages+1), 0, 2), nil, true }}
	refused(t, s, api.Request{}, 1, "10001", "10000", "sent", "200")
	most := &server{items: 2 * MaxPages, defaultSize: 2}
	if _, _, err := All(context.Background(), most.send, api.Request{}); err != nil || len(most.sent) != MaxPages {
		t.Errorf("%v after %d", err, len(most.sent))
	}
}

func TestCancelledBetweenPages(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := newServer()
	s.answer = func(int) (*api.Response, error, bool) { cancel(); return nil, nil, false }
	body, _, err := All(ctx, s.send, api.Request{})
	if !errors.Is(err, context.Canceled) || body != nil || len(s.sent) != 1 {
		t.Errorf("%v %q %d", err, body, len(s.sent))
	}
}

func TestLargeNumbersSurvive(t *testing.T) {
	s := newServer()
	body, _, err := All(context.Background(), s.send, post(`{"size":2,"filter":{"id":`+huge+`,"q":"<&>"}}`))
	if err != nil || bytes.Count(body, []byte(huge)) != 5 {
		t.Fatalf("%v %s", err, body)
	}
	for _, r := range s.sent {
		if !bytes.Contains(r.Body, []byte(`"filter":{"id":`+huge+`,"q":"<&>"}`)) {
			t.Errorf("%s", r.Body)
		}
	}
}

func TestFirstIsLeftAlone(t *testing.T) {
	first := api.Request{Query: url.Values{"q": {"1"}}}
	all(t, newServer(), first)
	grid := post(`{"take":2}`)
	all(t, newServer(), grid)
	if first.Query.Encode() != "q=1" || string(grid.Body) != `{"take":2}` {
		t.Errorf("%v %s", first.Query, grid.Body)
	}
}
