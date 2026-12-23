package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
)

// includeHead writes the status and headers of an answer. Cookies are credentials, and what is
// printed may end up in a log or a transcript.
func includeHead(w io.Writer, response *api.Response) error {
	var head strings.Builder
	fmt.Fprintf(&head, "HTTP %d %s\n", response.Status, http.StatusText(response.Status))
	for _, name := range slices.Sorted(maps.Keys(response.Header)) {
		for _, value := range response.Header[name] {
			if name == "Set-Cookie" {
				value = "[redacted]"
			}
			fmt.Fprintf(&head, "%s: %s\n", output.Sanitize(name), output.Sanitize(value))
		}
	}
	head.WriteString("\n")
	_, err := io.WriteString(w, head.String())
	return err
}

// showAnswer writes the body of a successful answer. The request has been carried out by now, so a
// failure to show it says so.
func (s *session) showAnswer(cmd *cobra.Command, response *api.Response, shape answerShape) error {
	if len(response.Body) == 0 {
		return nil
	}
	var shown []byte
	var err error
	if isJSON(response) {
		shown, err = s.rendered(cmd, response.Body, shape)
	} else {
		shown, err = s.asItCame(cmd, response.Body)
	}
	if err == nil {
		_, err = cmd.OutOrStdout().Write(shown)
	}
	if err != nil {
		return notShown(response.Status, err)
	}
	return nil
}

// notShown is a failure after the platform answered, so that nobody takes it for a request that was
// not carried out.
func notShown(status int, err error) error {
	return &clierr.Error{Code: clierr.General, Title: "Answer not shown", Detail: fmt.Sprintf(
		"the request was sent and answered %d, but its answer could not be shown: %v", status, err)}
}

func isJSON(response *api.Response) bool {
	kind, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	return err == nil && strings.HasSuffix(kind, "json") && json.Valid(response.Body)
}

// rendered is a JSON answer as the flags and settings ask. Without them it stays JSON, also on a
// terminal: tables and text suit nested answers poorly.
func (s *session) rendered(cmd *cobra.Command, body []byte, shape answerShape) ([]byte, error) {
	options := s.options(cmd)
	if options.Format == "" && options.JQ == "" && options.Template == "" && len(options.Columns) == 0 {
		options.Format = output.JSON
	}
	var shown bytes.Buffer
	streams := s.streams
	streams.Out = &shown
	if shape.rows != nil {
		var err error
		if body, err = shape.rows(body); err != nil {
			return nil, err
		}
	}
	body, options, note := tableAnswer(options, body, shape)
	if err := output.Render(streams, options, output.Result{Data: json.RawMessage(body)}); err != nil {
		return shown.Bytes(), err
	}
	if note != "" {
		say(cmd, "%s", note)
	}
	return shown.Bytes(), nil
}

// asItCame is an answer that is not JSON. A terminal gets text made safe, and no binary.
func (s *session) asItCame(cmd *cobra.Command, body []byte) ([]byte, error) {
	asked := outputOptions(cmd)
	if asked.Format != "" || asked.JQ != "" || asked.Template != "" || len(asked.Columns) > 0 {
		return nil, fmt.Errorf("it is not JSON: leave out -o, --jq, --template and --columns")
	}
	if !s.streams.TTY {
		return body, nil
	}
	if !utf8.Valid(body) || bytes.IndexByte(body, 0) >= 0 {
		return nil, fmt.Errorf("it is binary: redirect it to a file")
	}
	var safe bytes.Buffer
	_, err := output.Terminal(&safe).Write(body)
	return safe.Bytes(), err
}
