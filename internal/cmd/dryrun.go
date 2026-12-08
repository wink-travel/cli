package cmd

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/form"
)

const (
	dryRunOption = "dry-run"
	// dryAccountMarker stands in the URL of a dry run for the id of an account given by name, which
	// cannot be looked up when nothing is sent. It is made of characters that need no escaping.
	dryAccountMarker = "ACCOUNT-ID"
)

// addDryRunOption makes --dry-run an option of a command that sends a request of an operation.
func addDryRunOption(command *cobra.Command) {
	command.Flags().Bool(dryRunOption, false, "show the request that would be sent, and send nothing")
}

// dryRunOn reports a command run with --dry-run. A command without the option never is.
func dryRunOn(cmd *cobra.Command) bool {
	on, _ := cmd.Flags().GetBool(dryRunOption)
	return on
}

// callMeta is what a dry run shows beyond the request.
type callMeta struct {
	// account is the account setting as it was given, or empty when the call has no account.
	account string
	// accountID is the id of the account the call is for, or empty.
	accountID string
	// destructive is set for the generated commands only.
	destructive *bool
	// note says something about the request that the request does not.
	note string
	// form says what the parts of a form are, which a dry run shows in place of its body.
	form []form.Summary
}

// dryObject is what --dry-run writes.
type dryObject struct {
	DryRun      bool                `json:"dryRun"`
	Method      string              `json:"method"`
	URL         string              `json:"url"`
	Headers     map[string][]string `json:"headers"`
	Body        json.RawMessage     `json:"body"`
	Destructive *bool               `json:"destructive,omitempty"`
	Account     *dryAccount         `json:"account,omitempty"`
	Note        string              `json:"note,omitempty"`
}

// dryAccount says which account the URL is for: its id, or the name that a real run looks up.
type dryAccount struct {
	ID       string `json:"id,omitempty"`
	Asked    string `json:"asked,omitempty"`
	LookedUp *bool  `json:"lookedUp,omitempty"`
}

// showDryRun writes the request that would have been sent, as one answer: in the output format that
// was asked for, on standard output.
func (s *session) showDryRun(cmd *cobra.Command, would *api.WouldSend, meta callMeta) error {
	object := dryObject{DryRun: true, Method: would.Method, URL: would.URL, Headers: would.Header, Body: dryBodyOf(would, meta),
		Destructive: meta.destructive, Note: meta.note}
	switch {
	case meta.account == "":
	case account.IsID(meta.account):
		object.Account = &dryAccount{ID: meta.account}
	default:
		notLookedUp := false
		object.Account = &dryAccount{Asked: meta.account, LookedUp: &notLookedUp}
	}
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(object); err != nil {
		return err
	}
	shown, err := s.rendered(cmd, data.Bytes(), answerShape{})
	if err != nil {
		return err
	}
	_, err = cmd.OutOrStdout().Write(shown)
	return err
}

// dryBodyOf is the body of a dry run: for a form, what its parts are and never what they hold.
func dryBodyOf(would *api.WouldSend, meta callMeta) json.RawMessage {
	if meta.form == nil {
		return dryBody(would.Body)
	}
	shown, _ := json.Marshal(map[string][]form.Summary{"multipart": meta.form})
	return shown
}

// dryBody is a body as a JSON value: itself when it is JSON, else the text of it, and null for none.
func dryBody(body []byte) json.RawMessage {
	switch {
	case len(body) == 0:
		return json.RawMessage("null")
	case json.Valid(body):
		return bytes.Clone(body)
	}
	text, _ := json.Marshal(string(body))
	return text
}

// wouldSend finds the request of a dry run in the error that a send returned.
func wouldSend(err error) (*api.WouldSend, bool) {
	var would *api.WouldSend
	return would, errors.As(err, &would)
}
