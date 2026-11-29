package api

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
)

const (
	redacted = "[redacted]"
	// A shorter value would blank ordinary text all over a message.
	minSecret = 4
)

// secretWords mark a header or query parameter whose value must not be shown.
var secretWords = []string{"token", "secret", "password", "key", "auth", "session", "sig", "code"}

func secretName(name string) bool {
	name = strings.ToLower(name)
	return name == "cookie" || name == "set-cookie" ||
		slices.ContainsFunc(secretWords, func(word string) bool { return strings.Contains(name, word) })
}

// redactor blanks the secrets of one request wherever they would be shown.
type redactor struct{ values []string }

// secret remembers a value to blank. For "Bearer abc" it blanks abc alone too, and every form the
// value takes inside a URL.
func (r *redactor) secret(value string) {
	value = strings.TrimSpace(value)
	forms := []string{value}
	if _, credential, found := strings.Cut(value, " "); found {
		forms = append(forms, strings.TrimSpace(credential))
	}
	for _, form := range forms {
		for _, written := range []string{form, url.QueryEscape(form), url.PathEscape(form)} {
			if len(written) >= minSecret && !slices.Contains(r.values, written) {
				r.values = append(r.values, written)
			}
		}
	}
	// Longest first, so that no part of a longer secret is left behind.
	slices.SortStableFunc(r.values, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
}

func (r *redactor) text(s string) string {
	for _, value := range r.values {
		s = strings.ReplaceAll(s, value, redacted)
	}
	return s
}

// url writes u without its user information and fragment, and with secret query values blanked.
func (r *redactor) url(u *url.URL) string {
	shown := *u
	shown.User, shown.Fragment, shown.RawFragment = nil, "", ""
	if shown.RawQuery != "" {
		query, err := url.ParseQuery(shown.RawQuery)
		if err != nil {
			shown.RawQuery = redacted
		} else {
			for name, values := range query {
				for i, value := range values {
					if secretName(name) {
						values[i] = redacted
					} else {
						values[i] = r.text(value)
					}
				}
			}
			shown.RawQuery = query.Encode()
		}
	}
	return r.text(shown.String())
}

// header is the form of a header that may be shown.
func (r *redactor) header(name string, values []string) string {
	if secretName(name) {
		return redacted
	}
	if strings.EqualFold(name, "Location") || strings.EqualFold(name, "Content-Location") {
		shown := make([]string, len(values))
		for i, value := range values {
			u, err := url.Parse(value)
			if err != nil {
				return redacted
			}
			shown[i] = r.url(u)
		}
		return strings.Join(shown, ", ")
	}
	return r.text(strings.Join(values, ", "))
}
