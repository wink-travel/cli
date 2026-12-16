package paginate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

// grid is a fake grid of items in pages of two, with the page nested as "page" next to member. Its
// total is only a lower bound: it claims one page, and "last" stays false while a full page is served.
func grid(member string, items int) func(n int) (*api.Response, error, bool) {
	return func(n int) (*api.Response, error, bool) {
		return gridPage(member, items, n-1, n), nil, true
	}
}

func gridPage(member string, items, number, request int) *api.Response {
	var content []string
	for i := number * 2; i < min(items, number*2+2); i++ {
		content = append(content, fmt.Sprintf(`{"n":%d}`, i))
	}
	return answered(fmt.Sprintf(`{%q:{"of":%d},"page":{"content":[%s],"number":%d,"size":2,"totalPages":1,"totalElements":2,"last":%t}}`,
		member, request, strings.Join(content, ","), number, len(content) < 2))
}

type nested struct {
	List, Funds *struct{ Of int }
	Page        struct {
		Content                                           []struct{ N int }
		TotalElements, TotalPages, NumberOfElements, Size int
		Last                                              bool
	}
}

// A totalPages that understates does not cut the list short: a short or empty page ends it, and the
// members next to the page are those of the first answer.
func TestNestedPageUnderstated(t *testing.T) {
	for _, c := range []struct {
		member          string
		items, requests int
	}{{"list", 5, 3}, {"funds", 4, 3}, {"list", 1, 1}, {"funds", 0, 1}} {
		s := &server{answer: grid(c.member, c.items)}
		body, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`))
		var got nested
		if err != nil || json.Unmarshal(body, &got) != nil {
			t.Fatalf("%+v: %v %s", c, err, body)
		}
		first := got.List
		if c.member == "funds" {
			first = got.Funds
		}
		page := got.Page
		if len(s.sent) != c.requests || first == nil || first.Of != 1 || len(page.Content) != c.items ||
			page.TotalElements != c.items || page.NumberOfElements != c.items || page.Size != c.items || !page.Last {
			t.Errorf("%+v: %d requests, %s", c, len(s.sent), body)
		}
		for i, item := range page.Content {
			if item.N != i {
				t.Errorf("%+v: item %d is %d", c, i, item.N)
			}
		}
	}
}

// A total that understates only partway, after pages that it did count, does not end the list either.
func TestNestedPageUnderstatedPartway(t *testing.T) {
	s := &server{answer: func(n int) (*api.Response, error, bool) {
		response := gridPage("list", 7, n-1, n)
		response.Body = []byte(strings.Replace(string(response.Body), `"totalPages":1`, `"totalPages":2`, 1))
		return response, nil, true
	}}
	if _, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`)); err != nil || len(s.sent) != 4 {
		t.Errorf("%d requests, %v", len(s.sent), err)
	}
}

// A grid that never serves a short page is given up on, with nothing of it returned.
func TestNestedPageNeverEnds(t *testing.T) {
	s := &server{answer: func(n int) (*api.Response, error, bool) {
		return gridPage("list", 1<<30, n-1, n), nil, true
	}}
	body, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`))
	if body != nil || err == nil || len(s.sent) != MaxPages {
		t.Errorf("%d requests, %v", len(s.sent), err)
	}
}

// "last" on a full page is believed once totalPages is reached too.
func TestNestedPageSaysLast(t *testing.T) {
	s := &server{answer: func(int) (*api.Response, error, bool) {
		return answered(`{"page":{"content":[1,2],"number":0,"size":2,"totalPages":1,"totalElements":2,"last":true}}`), nil, true
	}}
	if _, _, err := All(context.Background(), s.send, api.Request{}); err != nil || len(s.sent) != 1 {
		t.Errorf("%d requests, %v", len(s.sent), err)
	}
}

// A grid asked for by skip and take goes on past an understated total.
func TestNestedPageBySkip(t *testing.T) {
	s := &server{answer: grid("funds", 5)}
	if _, _, err := All(context.Background(), s.send, post(`{"skip":0,"take":2}`)); err != nil || len(s.sent) != 3 {
		t.Fatalf("%d requests, %v", len(s.sent), err)
	}
	if got := string(s.sent[2].Body); got != `{"skip":4,"take":2}` {
		t.Errorf("the third request was %s", got)
	}
}

func TestNestedPageFails(t *testing.T) {
	for name, second := range map[string]func() (*api.Response, error){
		"an error": func() (*api.Response, error) {
			return nil, &clierr.Error{Code: clierr.RateLimited, Detail: "slow down"}
		},
		"no page":      func() (*api.Response, error) { return answered(`{"list":{}}`), nil },
		"another kind": func() (*api.Response, error) { return pageOf(5, 1, 2), nil },
		"ignored page": func() (*api.Response, error) { return gridPage("list", 5, 0, 2), nil },
	} {
		s := &server{}
		s.answer = func(n int) (*api.Response, error, bool) {
			if n == 1 {
				return gridPage("list", 5, 0, 1), nil, true
			}
			response, err := second()
			return response, err, true
		}
		body, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`))
		var typed *clierr.Error
		if body != nil || !errors.As(err, &typed) || !strings.HasPrefix(typed.Detail, "page 2: ") {
			t.Errorf("%s: %v %s", name, err, body)
		}
	}
}

// A list that starts partway counts the items before its first page in the total, which the server
// understates.
func TestNestedPageTotalCountsSkipped(t *testing.T) {
	s := &server{answer: func(n int) (*api.Response, error, bool) {
		return gridPage("list", 7, n, n+1), nil, true
	}}
	body, _, err := All(context.Background(), s.send, post(`{"page":1,"size":2}`))
	var got nested
	if err != nil || json.Unmarshal(body, &got) != nil || got.Page.TotalElements != 7 || len(got.Page.Content) != 5 {
		t.Errorf("%v %s", err, body)
	}
}

// A refused page is a failure, the one after a full page too: nothing tells a page that does not
// exist from any other refusal, so to stop there could pass a part of the list off as all of it.
func TestNestedPageProbeRefused(t *testing.T) {
	for _, status := range []int{400, 404, 500, 403} {
		s := &server{answer: func(n int) (*api.Response, error, bool) {
			if n == 3 {
				return nil, &clierr.Error{Code: clierr.General, Status: status, Title: "refused"}, true
			}
			return gridPage("list", 4, n-1, n), nil, true
		}}
		body, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`))
		if err == nil || body != nil || !strings.HasPrefix(err.Error(), "page 3: ") {
			t.Fatalf("%d: %v %s", status, err, body)
		}
		// Only a refusal that can mean "no such page" is explained as a possible end.
		if hinted := strings.Contains(err.Error(), "may end there"); hinted != (status == 400 || status == 404) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

// An empty first page past the end does not show that the items before it exist, so the total stays
// the one the server gave.
func TestNestedPagePastTheEndKeepsTotal(t *testing.T) {
	s := &server{answer: func(int) (*api.Response, error, bool) {
		return answered(`{"page":{"content":[],"number":10,"size":2,"totalPages":3,"totalElements":5,"last":true}}`), nil, true
	}}
	body, _, err := All(context.Background(), s.send, post(`{"page":10,"size":2}`))
	var got nested
	if err != nil || json.Unmarshal(body, &got) != nil || got.Page.TotalElements != 5 {
		t.Errorf("%v %s", err, body)
	}
}

// A page is full by the size that was asked for, not by a size that only counts what the answer holds.
func TestNestedPageFullBySizeAsked(t *testing.T) {
	s := &server{answer: func(int) (*api.Response, error, bool) {
		return answered(`{"page":{"content":[1,2,3],"number":0,"size":3,"totalPages":1,"totalElements":3,"last":false}}`), nil, true
	}}
	if _, _, err := All(context.Background(), s.send, post(`{"page":0,"size":5}`)); err != nil || len(s.sent) != 1 {
		t.Errorf("%d requests, %v", len(s.sent), err)
	}
}

// A refusal of a page that the totals promised is not explained as a possible end.
func TestNestedPageRefusedBeforeTheEnd(t *testing.T) {
	s := &server{answer: func(n int) (*api.Response, error, bool) {
		if n == 2 {
			return nil, &clierr.Error{Code: clierr.NotFound, Status: 404, Title: "refused"}, true
		}
		response := gridPage("list", 7, n-1, n)
		response.Body = []byte(strings.Replace(string(response.Body), `"totalPages":1`, `"totalPages":4`, 1))
		return response, nil, true
	}}
	if _, _, err := All(context.Background(), s.send, post(`{"page":0,"size":2}`)); err == nil || strings.Contains(err.Error(), "may end there") {
		t.Errorf("%v", err)
	}
}

// An empty page past the end leaves the server's total, also where no size is known to count the
// items before it.
func TestNestedPagePastTheEndWithoutSize(t *testing.T) {
	for _, request := range []string{`{"page":10,"size":2}`, `{"page":10}`} {
		s := &server{answer: func(int) (*api.Response, error, bool) {
			return answered(`{"page":{"content":[],"number":10,"size":0,"totalPages":3,"totalElements":5,"last":true}}`), nil, true
		}}
		body, _, err := All(context.Background(), s.send, post(request))
		var got nested
		if err != nil || json.Unmarshal(body, &got) != nil || got.Page.TotalElements != 5 {
			t.Errorf("%s: %v %s", request, err, body)
		}
	}
}
