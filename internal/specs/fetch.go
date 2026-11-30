package specs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// DefaultBase is where the platform's website offers the specs for download.
const DefaultBase = "https://wink.travel/api/downloads"

const (
	// maxSize is far above the largest spec, and keeps a runaway answer from filling the disk.
	maxSize        = 64 << 20
	requestTimeout = 2 * time.Minute
	maxRedirects   = 5
	// attempts is how often one spec is asked for while the failure may pass.
	attempts  = 3
	firstWait = time.Second
)

// pause waits, unless ctx ends first. Tests replace it.
var pause = func(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// File is one downloaded spec.
type File struct {
	Group        string
	Body         []byte
	LastModified time.Time
	Spec         Spec
}

// Fetch downloads every group from base, checks each, and requires them to be of one version. It
// returns all of them or none. client may be nil.
func Fetch(ctx context.Context, client *http.Client, base string) ([]File, error) {
	address, err := checkedBase(base)
	if err != nil {
		return nil, err
	}
	bound := bounded(client)
	var files []File
	for _, group := range Groups {
		file, err := persevere(ctx, bound, address.JoinPath(group+".json").String())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", group, err)
		}
		file.Group = group
		if len(files) > 0 && file.Spec.Version != files[0].Spec.Version {
			return nil, fmt.Errorf("%s is of version %s and %s of %s: the site may be being updated, so try again",
				group, file.Spec.Version, files[0].Group, files[0].Spec.Version)
		}
		files = append(files, file)
	}
	return files, nil
}

// checkedBase allows plain http only to this machine, for tests.
func checkedBase(base string) (*url.URL, error) {
	address, err := url.Parse(base)
	if err == nil && address.Host != "" {
		ip := net.ParseIP(address.Hostname())
		if address.Scheme == "https" || address.Scheme == "http" && ip != nil && ip.IsLoopback() {
			return address, nil
		}
	}
	return nil, fmt.Errorf("the base address %q must be an https address", base)
}

// transient marks a failure that another attempt may not meet.
type transient struct{ error }

func (t transient) Unwrap() error { return t.error }

var errRedirect = errors.New("refused a redirect to another server, or one too many")

// persevere downloads one spec, again after a failure that may pass: a network fault or a busy
// server. What the server did answer, such as a page that is not a spec, is final.
func persevere(ctx context.Context, client *http.Client, address string) (File, error) {
	wait := firstWait
	for attempt := 1; ; attempt++ {
		file, err := download(ctx, client, address)
		var passing transient
		if err == nil || attempt == attempts || !errors.As(err, &passing) {
			return file, err
		}
		if stopped := pause(ctx, wait); stopped != nil {
			return File{}, stopped
		}
		wait *= 2
	}
}

// bounded is client with a time limit and redirects kept to the same server.
func bounded(client *http.Client) *http.Client {
	var result http.Client
	if client != nil {
		result = *client
	}
	result.Timeout = requestTimeout
	result.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		first := via[0].URL
		if next.URL.Scheme != first.Scheme || next.URL.Host != first.Host || len(via) >= maxRedirects {
			return errRedirect
		}
		return nil
	}
	return &result
}

func download(ctx context.Context, client *http.Client, address string) (File, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return File{}, err
	}
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	switch {
	case errors.Is(err, errRedirect):
		return File{}, err
	case err != nil:
		return File{}, transient{err}
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		err := fmt.Errorf("the server answered %s", response.Status)
		if response.StatusCode >= http.StatusInternalServerError || response.StatusCode == http.StatusTooManyRequests {
			return File{}, transient{err}
		}
		return File{}, err
	}
	// A body shorter than its Content-Length is an error here, so nothing is quietly cut short.
	body, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		return File{}, transient{err}
	}
	if len(body) > maxSize {
		return File{}, errors.New("the answer is too large to be a spec")
	}
	spec, err := Read(body)
	if err != nil {
		return File{}, err
	}
	// Without the header the time stays zero.
	modified, _ := http.ParseTime(response.Header.Get("Last-Modified"))
	return File{Body: body, LastModified: modified, Spec: spec}, nil
}
