package account

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
)

func cancelled() error {
	return &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "cancelled: no account was chosen"}
}

// Pick lists the accounts with numbers on out and returns the one whose number is read from in. An
// empty line or the end of the input cancels.
func Pick(ctx context.Context, in io.Reader, out io.Writer, accounts []Account) (Account, error) {
	choices := slices.DeleteFunc(slices.Clone(accounts), func(a Account) bool { return !IsID(a.ID) })
	if len(choices) == 0 {
		return Account{}, &clierr.Error{Code: clierr.NotFound, Title: "Account not found", Detail: "there is no account to choose from"}
	}
	show(out, choices)
	reader := bufio.NewReader(in)
	for {
		// A prompt that cannot be written is seen by nobody, and the read still ends the wait.
		_, _ = fmt.Fprint(out, "Number of the account (empty to cancel): ")
		line, err := readLine(ctx, reader)
		if err != nil {
			_, _ = fmt.Fprintln(out)
			return Account{}, err
		}
		if line == "" {
			return Account{}, cancelled()
		}
		if n, err := strconv.Atoi(line); err == nil && n >= 1 && n <= len(choices) {
			return choices[n-1], nil
		}
		_, _ = fmt.Fprintf(out, "Type a number from 1 to %d.\n", len(choices))
	}
}

func show(out io.Writer, choices []Account) {
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for i, a := range choices {
		_, _ = fmt.Fprintf(table, "%d)\t%s\t%s\t%s\t%s\n", i+1,
			output.Sanitize(a.Name), output.Sanitize(a.UniqueID), output.Sanitize(a.Type), output.Sanitize(a.Status))
	}
	_ = table.Flush()
}

// readLine returns the next whole line, trimmed. The read runs aside, because it cannot be stopped,
// so that an interrupt ends the wait; the process then ends with the read still waiting.
func readLine(ctx context.Context, reader *bufio.Reader) (string, error) {
	type answer struct {
		line string
		err  error
	}
	answers := make(chan answer, 1)
	go func() {
		line, err := reader.ReadString('\n')
		answers <- answer{line, err}
	}()
	var got answer
	select {
	case <-ctx.Done():
	case got = <-answers:
	}
	switch {
	// Also when an answer has arrived as well.
	case ctx.Err() != nil, got.err == io.EOF: //nolint:errorlint // the plain end of the input
		return "", cancelled()
	case got.err != nil:
		return "", &clierr.Error{Code: clierr.General, Title: "Input error", Detail: "the answer could not be read: " + got.err.Error()}
	}
	return strings.TrimSpace(got.line), nil
}
