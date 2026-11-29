package api

import (
	"cmp"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"github.com/wink-travel/cli/internal/output"
)

const (
	redacted = "[redacted]"
	// A shorter value would blank ordinary text all over a message.
	minSecret = 4
	// Query values and cookies are less surely secrets than a credential: "sortKey=name" must not
	// blank every "name".
	minAmbientSecret = 8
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
	if i := strings.IndexFunc(value, unicode.IsSpace); i >= 0 {
		forms = append(forms, strings.TrimSpace(value[i:]))
	}
	for _, form := range forms {
		r.remember(form, minSecret)
	}
}

// remember keeps a value of at least minimum characters, in every form it takes inside a URL.
func (r *redactor) remember(value string, minimum int) {
	if len(value) < minimum {
		return
	}
	for _, written := range []string{value, url.QueryEscape(value), url.PathEscape(value)} {
		if !slices.Contains(r.values, written) {
			r.values = append(r.values, written)
		}
	}
	// Longest first, so that no part of a longer secret is left behind.
	slices.SortStableFunc(r.values, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
}

// text blanks every secret in s, however its letters are cased: net/http recases header names. A
// secret split by characters that are dropped on the way to the screen, or take no room there, is
// looked for as it will be read. That is done first, so that a shorter secret inside a split longer
// one cannot hide the rest of it.
func (r *redactor) text(s string) string {
	if shown := visible(s); r.blank(shown) != shown {
		return r.blank(shown)
	}
	return r.blank(s)
}

// visible is s without what a reader would not see.
func visible(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.In(c, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) {
			return -1
		}
		return c
	}, output.Sanitize(s))
}

func (r *redactor) blank(s string) string {
	for _, value := range r.values {
		s = replaceFold(s, value, redacted)
	}
	return s
}

// replaceFold replaces old wherever it occurs, ignoring the case of ASCII letters.
func replaceFold(s, old, with string) string {
	lowered, sought := lowerASCII(s), lowerASCII(old)
	var result strings.Builder
	for {
		i := strings.Index(lowered, sought)
		if i < 0 {
			result.WriteString(s)
			return result.String()
		}
		result.WriteString(s[:i])
		result.WriteString(with)
		s, lowered = s[i+len(sought):], lowered[i+len(sought):]
	}
}

// lowerASCII keeps every byte in its place, which strings.ToLower does not.
func lowerASCII(s string) string {
	lowered := []byte(s)
	for i, b := range lowered {
		if b >= 'A' && b <= 'Z' {
			lowered[i] = b + 'a' - 'A'
		}
	}
	return string(lowered)
}

// url writes u without its user information and fragment, and with secret query values blanked.
func (r *redactor) url(u *url.URL) string {
	shown := *u
	shown.User, shown.Fragment, shown.RawFragment = nil, "", ""
	// A secret may be written with escapes that none of its remembered forms use, so the decoded
	// parts are looked at, and written again when they held one.
	if path := r.text(shown.Path); path != shown.Path {
		shown.Path, shown.RawPath = path, ""
	}
	if opaque, err := url.PathUnescape(shown.Opaque); err != nil || r.text(opaque) != opaque {
		shown.Opaque = redacted
	}
	if shown.RawQuery != "" {
		shown.RawQuery = r.shownQuery(shown.RawQuery)
	}
	return r.text(shown.String())
}

// ambient remembers a value from a query or a cookie. Only the whole of it counts: its words are
// not secrets by themselves.
func (r *redactor) ambient(value string) {
	r.remember(strings.TrimSpace(value), minAmbientSecret)
}

// query remembers the secret values of a raw query, as sent and decoded. It splits the query itself:
// url.ParseQuery drops pairs it dislikes, which are still sent and may be echoed.
func (r *redactor) query(raw string) {
	for pair := range strings.SplitSeq(raw, "&") {
		name, value, _ := strings.Cut(pair, "=")
		if !secretName(unescaped(name)) {
			continue
		}
		r.ambient(value)
		r.ambient(unescaped(value))
	}
}

// unescaped decodes a part of a query, or leaves it as it is when it cannot be.
func unescaped(part string) string {
	decoded, err := url.QueryUnescape(part)
	if err != nil {
		return part
	}
	return decoded
}

// cookies remembers each cookie a request carries, which a server may repeat on its own.
func (r *redactor) cookies(header http.Header) {
	for _, cookie := range (&http.Request{Header: header}).Cookies() {
		r.ambient(cookie.Value)
	}
}

func (r *redactor) shownQuery(raw string) string {
	query, err := url.ParseQuery(raw)
	if err != nil {
		return redacted
	}
	shown := url.Values{}
	for name, values := range query {
		for _, value := range values {
			if secretName(name) {
				value = redacted
			}
			shown.Add(r.text(name), r.text(value))
		}
	}
	return shown.Encode()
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
