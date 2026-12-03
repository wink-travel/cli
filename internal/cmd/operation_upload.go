package cmd

import (
	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/form"
	"github.com/wink-travel/cli/internal/operation"
)

// fileOption is the option that gives the files of an upload.
const fileOption = "file"

// addFileOption makes --file of an upload.
func addFileOption(command *cobra.Command, o operation.Operation) {
	if !o.Upload {
		return
	}
	usage := "file to upload"
	if o.Parts {
		usage += "; repeatable, the files are sent in the order given"
	}
	usage += "; a large file may need a longer --timeout"
	command.Flags().StringArray(fileOption, nil, usage)
}

// uploadParts are the files of an upload as the parts of a form, or an error when there are none, or
// more than the operation takes.
func uploadParts(cmd *cobra.Command, o operation.Operation) ([]form.Part, error) {
	// The command declares the option, so reading it cannot fail.
	paths, _ := cmd.Flags().GetStringArray(fileOption)
	switch {
	case len(paths) == 0:
		return nil, clierr.Usagef("--%s is required: give the file to upload (see --help)", fileOption)
	case len(paths) > 1 && !o.Parts:
		return nil, clierr.Usagef("this command takes one file: give --%s once", fileOption)
	}
	parts := make([]form.Part, len(paths))
	for i, path := range paths {
		parts[i] = form.Part{Name: o.Part, Path: path, File: true}
	}
	return parts, nil
}

// payload is what a request carries: the body, its content type when it is not JSON, and what a dry run
// says of the parts of a form instead of showing them.
type payload struct {
	data        []byte
	contentType string
	parts       []form.Summary
}

// uploadPayload builds the form of an upload. Every file is read and checked first, so a bad one means
// that nothing is sent.
func uploadPayload(cmd *cobra.Command, o operation.Operation) (payload, error) {
	parts, err := uploadParts(cmd, o)
	if err != nil {
		return payload{}, err
	}
	built, err := form.Build(parts, form.MaxBody)
	if err != nil {
		return payload{}, err
	}
	return payload{data: built.Body, contentType: built.ContentType, parts: built.Summary}, nil
}
