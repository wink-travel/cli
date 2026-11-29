package cmd

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestExecuteContext(t *testing.T) {
	io, _, stderr := testIO(false)
	if code := ExecuteContext(context.Background(), testInfo, []string{"version"}, io); code != 0 {
		t.Errorf("%d: %s", code, stderr.String())
	}
}

func TestACancelledCommandSaysSo(t *testing.T) {
	io, _, stderr := testIO(false)
	root := NewRootCommand(testInfo, io)
	root.AddCommand(&cobra.Command{Use: "boom", RunE: func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("waiting: %w", cmd.Context().Err())
	}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	code := execute(ctx, root, []string{"boom"}, io)
	if code != 1 || !strings.Contains(parseError(t, stderr.String()).Error.Detail, "cancelled") {
		t.Errorf("%d: %s", code, stderr.String())
	}
}
