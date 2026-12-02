package cmd

import (
	"errors"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

const ifMatchOption = "if-match"

// addIfMatchOption makes --if-match of an operation that takes the header. It is never required: the
// platform then does not check the version.
func addIfMatchOption(command *cobra.Command, o operation.Operation) {
	if o.IfMatch {
		command.Flags().String(ifMatchOption, "", "only if the record still has this version: its version field, sent as the If-Match header")
	}
}

// ifMatchValue is the version that --if-match gives, and whether it was given. A message names the
// option and never quotes the value, which may identify a record.
func ifMatchValue(cmd *cobra.Command) (string, bool, error) {
	flags := cmd.Flags()
	if flags.Lookup(ifMatchOption) == nil || !flags.Changed(ifMatchOption) {
		return "", false, nil
	}
	value, _ := flags.GetString(ifMatchOption)
	switch {
	case strings.TrimSpace(value) == "":
		return "", false, clierr.Usagef("--%s is empty: give the version of the record, or leave it out", ifMatchOption)
	case value != strings.TrimSpace(value):
		// HTTP drops the space around a header's value, so it could not be sent as it was given.
		return "", false, clierr.Usagef("--%s cannot start or end with a space", ifMatchOption)
	case strings.ContainsFunc(value, unicode.IsControl):
		return "", false, clierr.Usagef("--%s cannot hold a control character", ifMatchOption)
	}
	return value, true, nil
}

// aboutVersion reports whether a refusal says that the record is not at the version given: always a 412,
// and a 409 only when it speaks of the version, because a 409 can as well be a duplicate name.
func aboutVersion(e *clierr.Error) bool {
	if e.Status == 412 {
		return true
	}
	return e.Status == 409 && strings.Contains(strings.ToLower(e.Title+" "+e.Detail), "version")
}

// adviseOnConflict adds to the platform's refusal of a request that carried If-Match, because the record
// had changed, what to do next. Any other error is returned as it is.
func adviseOnConflict(call preparedCall, err error) error {
	var typed *clierr.Error
	if call.request.Header.Get("If-Match") == "" || !errors.As(err, &typed) || !aboutVersion(typed) {
		return err
	}
	advised := *typed
	advice := "the record has changed since that version: read it again and send its new version with --" + ifMatchOption
	if typed.Detail == "" {
		advised.Detail = advice
	} else {
		advised.Detail = typed.Detail + "; " + advice
	}
	return &advised
}
