package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/operation"
)

// dataOption is the option that gives a request body, and standardInput how --data names standard input.
const (
	dataOption    = "data"
	standardInput = "-"
)

// addDataOption makes --data of an operation that takes a JSON body.
func addDataOption(command *cobra.Command, body operation.Body) {
	if body != operation.NoBody {
		command.Flags().String(dataOption, "", "the JSON request body: @file, - for standard input, or the JSON itself")
	}
}

// requireDataOption makes --data required where the body is, unless options can give the body.
func requireDataOption(command *cobra.Command, o operation.Operation) {
	if o.Body == operation.RequiredBody && len(o.Fields) == 0 {
		// The option was declared by addDataOption, so this cannot fail.
		_ = command.MarkFlagRequired(dataOption)
	}
}

// readData is the body that --data gives, or nil when it was not given. What is given is one JSON
// value, and is sent as it is. A message never quotes the body, which may be a secret.
func readData(cmd *cobra.Command, in *stdin) ([]byte, error) {
	flags := cmd.Flags()
	if flags.Lookup(dataOption) == nil || !flags.Changed(dataOption) {
		return nil, nil
	}
	value, _ := flags.GetString(dataOption)
	data, err := dataBytes(value, in)
	if err != nil {
		return nil, err
	}
	switch {
	case len(bytes.TrimSpace(data)) == 0:
		return nil, clierr.Usagef("--data is empty: give it a value, or leave it out")
	case !json.Valid(data) && strings.HasPrefix(value, "@"):
		return nil, clierr.Usagef("--data: the file does not hold one valid JSON value")
	case !json.Valid(data):
		return nil, clierr.Usagef("--data is not valid JSON: it must be one JSON value, and a file is written --data @file")
	}
	return data, nil
}

// dataBytes reads what --data names: standard input, a file, or the text itself.
func dataBytes(value string, in *stdin) ([]byte, error) {
	switch name, isFile := strings.CutPrefix(value, "@"); {
	case value == "":
		return nil, clierr.Usagef("--data is empty: give it a value, or leave it out")
	case value == standardInput:
		data, err := in.read(standardInput)
		return data, wrappedInput(err)
	case isFile && name == "":
		return nil, clierr.Usagef("--data @ needs a file name")
	case isFile && name == standardInput:
		return nil, clierr.Usagef("write --data - for standard input")
	case isFile:
		data, err := in.read(name)
		return data, wrapped(err)
	}
	return []byte(value), nil
}

// wrappedInput says what went wrong with standard input.
func wrappedInput(err error) error {
	var typed *clierr.Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &typed):
		return typed
	}
	return clierr.Usagef("--data: standard input cannot be read")
}

// wrapped says what went wrong with a file without quoting its name.
func wrapped(err error) error {
	var typed *clierr.Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &typed):
		return typed
	case errors.Is(err, fs.ErrNotExist):
		return clierr.Usagef("--data: there is no such file")
	}
	return clierr.Usagef("--data: its file cannot be read")
}
