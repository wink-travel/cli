package cmd

import (
	"net/http"
	"strings"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/form"
)

// formParts reads the values of --form: name=@file is a file, name=text is text. A message never quotes
// a value, which may be a secret.
func formParts(values []string) ([]form.Part, error) {
	parts := make([]form.Part, 0, len(values))
	for _, value := range values {
		name, rest, found := strings.Cut(value, "=")
		if !found || name == "" {
			return nil, clierr.Usagef("a form part must be written name=value or name=@file")
		}
		path, isFile := strings.CutPrefix(rest, "@")
		switch {
		case isFile && path == "":
			return nil, clierr.Usagef("--form %q=@ needs a file name", name)
		case isFile && path == standardInput:
			return nil, clierr.Usagef("--form %q=@-: a part needs a file name, so standard input cannot be one", name)
		case isFile:
			parts = append(parts, form.Part{Name: name, Path: path, File: true})
		default:
			parts = append(parts, form.Part{Name: name, Value: rest})
		}
	}
	return parts, nil
}

// formBody builds the form of --form, or returns the zero value when there is none. It cannot be
// given with another way to give a body, which would be left out without a word.
func formBody(f apiFlags, method string, otherBody bool, header http.Header) (form.Built, error) {
	if len(f.form) == 0 {
		return form.Built{}, nil
	}
	switch {
	case method == http.MethodGet || method == http.MethodHead:
		return form.Built{}, clierr.Usagef("--form cannot be sent with %s, which has no body: use -X POST, or leave -X out", method)
	case otherBody:
		return form.Built{}, clierr.Usagef("--form cannot be used with -f, -F or --input, which give the body as well")
	case header.Get("Content-Type") != "":
		return form.Built{}, clierr.Usagef("--form sets the Content-Type itself: leave out the header")
	}
	parts, err := formParts(f.form)
	if err != nil {
		return form.Built{}, err
	}
	return form.Build(parts, form.MaxBody)
}
