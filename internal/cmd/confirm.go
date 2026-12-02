package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/account"
	"github.com/wink-travel/cli/internal/clierr"
)

const (
	yesOption         = "yes"
	assumeYesVariable = "WINK_ASSUME_YES"
)

// assumedYes reads WINK_ASSUME_YES: no when it is not set or empty. Anything but a true or false
// value is exit 2, and does not say what it was.
func assumedYes(getenv func(string) string) (bool, error) {
	value := getenv(assumeYesVariable)
	if value == "" {
		return false, nil
	}
	yes, err := strconv.ParseBool(value)
	if err != nil {
		return false, clierr.Usagef("%s must be true or false", assumeYesVariable)
	}
	return yes, nil
}

// mustAsk says whether a person has to be asked before a destructive command: not when a yes was
// given, by --yes or WINK_ASSUME_YES. It fails, before anything is sent or looked up, on a bad
// WINK_ASSUME_YES (also where --yes is given, so that a script finds out before it matters) and where
// nobody can be asked: there is no terminal, or standard input holds the body. That is exit 2, and
// never a yes.
func (s *session) mustAsk(cmd *cobra.Command, in *stdin) (bool, error) {
	assumed, err := assumedYes(s.streams.Getenv)
	if err != nil {
		return false, err
	}
	if flag, _ := cmd.Flags().GetBool(yesOption); flag || assumed {
		return false, nil
	}
	if !s.streams.InTTY || !s.streams.ErrTTY || s.streams.In == nil || in.used {
		return false, clierr.Usagef("this command is hard to undo and nobody can be asked: run it with --yes, " +
			"or set WINK_ASSUME_YES=1, once you are sure")
	}
	return true, nil
}

// ask shows what is about to be done and asks. Only y and yes go on; anything else is exit 1.
func (s *session) ask(cmd *cobra.Command, what string) error {
	for _, line := range strings.Split(what, "\n") {
		say(cmd, "%s", line)
	}
	_, _ = fmt.Fprint(cmd.ErrOrStderr(), "Continue? [y/N] ")
	answer, err := readAnswer(cmd.Context(), s.streams.In)
	if err != nil {
		return err
	}
	if answer = strings.ToLower(answer); answer != "y" && answer != "yes" {
		return cancelledAsked()
	}
	return nil
}

func cancelledAsked() error {
	return &clierr.Error{Code: clierr.General, Title: "Cancelled", Detail: "cancelled: nothing was sent"}
}

// readAnswer reads one line. The read runs aside, because it cannot be stopped, so that an interrupt
// ends the wait. The end of the input is an empty answer.
func readAnswer(ctx context.Context, in io.Reader) (string, error) {
	type answer struct{ line string }
	answers := make(chan answer, 1)
	go func() {
		line, _ := bufio.NewReader(in).ReadString('\n')
		answers <- answer{line}
	}()
	select {
	case <-ctx.Done():
		return "", cancelledAsked()
	case got := <-answers:
		return strings.TrimSpace(got.line), nil
	}
}

// confirmation is what a person is asked about: the command, the request and the account.
func confirmation(cmd *cobra.Command, call preparedCall) string {
	lines := []string{cmd.CommandPath(), "  " + call.request.Method + " " + call.request.Path}
	if text := call.meta.accountText(); text != "" {
		lines = append(lines, "  "+text)
	}
	lines = append(lines, "  (add --dry-run to see the body)")
	return strings.Join(lines, "\n")
}

// accountText names the account of a call: the id, and the name when it was given as one.
func (m callMeta) accountText() string {
	if m.accountID == "" {
		return ""
	}
	text := "account " + m.accountID
	if m.account != "" && !account.IsID(m.account) {
		text += fmt.Sprintf(" (given as %q)", m.account)
	}
	return text
}

// transcript is the line that a command which changes data leaves on standard error.
func transcript(cmd *cobra.Command, call preparedCall, status int) {
	line := fmt.Sprintf("%s %s answered %d", call.request.Method, call.request.Path, status)
	if text := call.meta.accountText(); text != "" {
		line += " (" + text + ")"
	}
	say(cmd, "%s", line)
}

// changes reports a method that is not a read.
func changes(method string) bool {
	return method != http.MethodGet && method != http.MethodHead
}
