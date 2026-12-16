// Package paginate follows the pages of a list or a grid and merges them. It sends nothing itself.
package paginate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
)

// MaxPages bounds a run against a server whose list never ends.
const MaxPages = 10000

// Send sends one request. *api.Client's Do is one.
type Send func(context.Context, api.Request) (*api.Response, error)

// All sends first and the requests for the pages after it, and returns one page holding every item,
// with the status of the first answer. Where the page is nested as "page", the other members are those
// of the first answer. It returns the whole list or an error, never a part of it.
// first is not changed.
func All(ctx context.Context, send Send, first api.Request) ([]byte, int, error) {
	asked, err := plan(first)
	if err != nil {
		return nil, 0, err
	}
	var run collected
	request := first
	// probing is set when the request asks for the page after the last one the totals know of, only to
	// see whether a full page was the end.
	probing := false
	for count := 1; ; count++ {
		response, err := send(ctx, request)
		if err != nil {
			if probing && pastTheEnd(err) {
				err = mayBeTheEnd(err)
			}
			return nil, 0, onPage(count, err)
		}
		current, err := run.add(response, asked, count, first.Method)
		if err != nil {
			return nil, 0, onPage(count, err)
		}
		if current.number+1 >= current.totalPages && !current.mayGoOn(asked.size) {
			body, err := run.merge()
			return body, run.status, err
		}
		if err := canGoOn(ctx, current, count, first.Method, response.Status); err != nil {
			return nil, 0, err
		}
		if request, err = asked.next(first, current.number+1, current.size); err != nil {
			return nil, 0, err
		}
		probing = current.number+1 >= current.totalPages
		asked = asked.following(current.number + 1)
	}
}

// add reads answer count, checks that it is the page that was asked for, and gathers its items.
func (c *collected) add(response *api.Response, asked position, count int, method string) (page, error) {
	current, ok := readPage(response.Body)
	if !ok || count > 1 && (current.outer != nil) != (c.outer != nil) {
		return page{}, notAPage(method, response.Status)
	}
	if count == 1 {
		*c = collected{outer: current.outer, envelope: current.envelope, status: response.Status, items: []json.RawMessage{},
			start: current.number, skipped: current.number * current.size}
	}
	number, known := asked.number(current.size)
	if !known || current.number != number {
		return page{}, stopped(method, response.Status, "the server did not answer with the page that was asked for")
	}
	// The first answer already tells that this could not be finished.
	if left := current.totalPages - current.number; count == 1 && left > MaxPages {
		return page{}, stopped(method, response.Status,
			fmt.Sprintf("there are %d pages to fetch, more than the %d wink follows: narrow the search", left, MaxPages))
	}
	c.items = append(c.items, current.items...)
	c.total = current.totalElements
	return current, nil
}

// canGoOn reports why the page after answer count cannot be asked for.
func canGoOn(ctx context.Context, current page, count int, method string, status int) error {
	switch {
	case current.size < 1:
		return onPage(count, notAPage(method, status))
	case count == MaxPages:
		return stopped(method, status,
			fmt.Sprintf("there are still more after %d pages: narrow the search", MaxPages))
	}
	return ctx.Err()
}

// pastTheEnd reports a refusal that a server may give for a page that does not exist.
func pastTheEnd(err error) bool {
	var typed *clierr.Error
	return errors.As(err, &typed) && (typed.Status == http.StatusBadRequest || typed.Status == http.StatusNotFound)
}

// mayBeTheEnd adds to a refusal that the list may have ended before it. It stays a failure, as other
// things are refused the same way. err must be a *clierr.Error, and is not changed.
func mayBeTheEnd(err error) error {
	var typed *clierr.Error
	errors.As(err, &typed)
	hinted := *typed
	hinted.Cause = err
	hinted.Detail = typed.Error() + " (the page before this one was full, so the list may end there)"
	return &hinted
}

// collected is what has been gathered so far.
type collected struct {
	outer    map[string]json.RawMessage
	envelope map[string]json.RawMessage
	status   int
	items    []json.RawMessage
	total    int
	// start is the number of the first page that was asked for.
	start int
	// skipped is how many items lie before the first page that was asked for.
	skipped int
}

// merge returns the first answer's object, describing every item as one page.
func (c collected) merge() ([]byte, error) {
	total := c.total
	// An empty first page past the end does not show that the items before it exist: the server's
	// total is left as it is then.
	if c.outer != nil && (len(c.items) > 0 || c.start == 0) {
		// The total of a nested page is only a lower bound. The walk has reached the end, so what lay
		// before it and what it found is all.
		total = c.skipped + len(c.items)
	}
	items, err := encode(c.items)
	if err != nil {
		return nil, err
	}
	pages := min(len(c.items), 1)
	result := replaced(c.envelope, map[string]string{
		"number": "0", "totalPages": fmt.Sprint(pages), "totalElements": fmt.Sprint(total),
		"size": fmt.Sprint(len(c.items)), "numberOfElements": fmt.Sprint(len(c.items)),
		"first": "true", "last": "true",
	})
	result["content"] = items
	merged, err := encode(result)
	if err != nil || c.outer == nil {
		return merged, err
	}
	return encode(replaced(c.outer, map[string]string{nestedMember: string(merged)}))
}

// stopped says why the pages cannot be followed, and what became of the request. A POST may have
// been a write, so nobody is told to send it again.
func stopped(method string, status int, why string) error {
	detail := fmt.Sprintf("the request was sent and answered %d, but %s", status, why)
	if method == http.MethodPost {
		detail += "; if the request changes data, it has done so, so do not send it again to find out"
	}
	return &clierr.Error{Code: clierr.General, Title: "Cannot follow the pages", Detail: detail}
}

func notAPage(method string, status int) error {
	return stopped(method, status, "--paginate cannot follow the answer: it is not a page")
}

// onPage says which page a failure was on, and keeps everything else about it.
func onPage(count int, err error) error {
	var typed *clierr.Error
	if !errors.As(err, &typed) {
		return err
	}
	named := *typed
	// What is underneath, such as whether the request ever left, stays with it.
	named.Cause = err
	named.Detail = fmt.Sprintf("page %d: %s", count, typed.Error())
	return &named
}
