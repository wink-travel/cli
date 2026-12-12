package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/apiargs"
	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/output"
)

// What a command needs from the config file before it runs. The default is every setting.
const (
	settingsAnnotation = "wink.settings"
	// settingsOptional commands warn about a broken file and carry on.
	settingsOptional = "optional"
	// settingsFile commands work on the config file and resolve nothing before they run.
	settingsFile = "file"
)

// Commands that are given their account mark that they do without WINK_ACCOUNT, so that an unusable
// value does not stop them. Unmarked commands resolve it with the other settings.
const (
	accountAnnotation = "wink.account"
	// accountNeverRead commands are given their account, or ask for it.
	accountNeverRead = "never"
	// accountFromArgument commands read the variable only when no argument names the account.
	accountFromArgument = "argument"
	// accountFromPath commands read the variable only when the path they are given takes an account.
	accountFromPath = "path"
)

// session is what one invocation of wink learned before running its command.
type session struct {
	streams output.IO
	// configured is the output format from WINK_OUTPUT or the profile, or "".
	configured output.Format
}

func configPath(streams output.IO) string {
	return config.Path(runtime.GOOS, streams.Getenv)
}

// inputs gathers what the flags and the environment say. The flags are declared on the root, so
// reading them cannot fail.
func inputs(cmd *cobra.Command, getenv func(string) string) config.Inputs {
	flags := cmd.Flags()
	profile, _ := flags.GetString("profile")
	env, _ := flags.GetString("env")
	account, _ := flags.GetString("account")
	o := outputOptions(cmd)
	chosen := o.Format != "" || o.JQ != "" || o.Template != "" || len(o.Columns) > 0
	return config.Inputs{Profile: profile, Env: env, Account: account, Getenv: getenv, OutputChosen: chosen,
		AccountGiven: accountGiven(cmd)}
}

// accountGiven reports whether this run does without WINK_ACCOUNT, as its command is marked.
func accountGiven(cmd *cobra.Command) bool {
	switch cmd.Annotations[accountAnnotation] {
	case accountNeverRead:
		return true
	case accountFromArgument:
		return len(cmd.Flags().Args()) > 0
	case accountFromPath:
		// A path that names no account has nowhere to put the variable, so it must not be read.
		args := cmd.Flags().Args()
		return len(args) == 0 || !apiargs.NeedsAccount(args[0], nil)
	}
	return false
}

// refuseEmptySelection stops a flag given an empty value, usually by an unset script variable, from
// silently meaning the active profile or its settings.
func refuseEmptySelection(cmd *cobra.Command) error {
	for _, name := range []string{"profile", "env", "account"} {
		if flag := cmd.Flags().Lookup(name); flag != nil && flag.Changed && flag.Value.String() == "" {
			return clierr.Usagef("--%s is empty: give it a value, or leave it out", name)
		}
	}
	return nil
}

// refuseFlags stops flags that a command would ignore, because they suggest it did something with
// them.
func refuseFlags(cmd *cobra.Command, names ...string) error {
	for _, name := range names {
		if cmd.Flags().Changed(name) {
			return clierr.Usagef("--%s cannot be used with %q", name, cmd.CommandPath())
		}
	}
	return nil
}

// readsNoConfig reports the commands that must work whatever the config file holds: help, shell
// completion and command groups, which only show their help.
func readsNoConfig(cmd *cobra.Command) bool {
	if cmd.HasSubCommands() || cmd.Name() == cobra.ShellCompRequestCmd || cmd.Name() == cobra.ShellCompNoDescRequestCmd {
		return true
	}
	for c := cmd; c.HasParent(); c = c.Parent() {
		if !c.Parent().HasParent() && (c.Name() == "help" || c.Name() == "completion") {
			return true
		}
	}
	return false
}

// load resolves the settings of the command about to run.
func (s *session) load(cmd *cobra.Command) error {
	if readsNoConfig(cmd) {
		return nil
	}
	in := inputs(cmd, s.streams.Getenv)
	optional := cmd.Annotations[settingsAnnotation] == settingsOptional
	file, err := config.Load(configPath(s.streams))
	if err == nil && optional {
		err = staleActive(file, in)
	}
	if err != nil {
		if !optional {
			return err
		}
		// A warning that cannot be written has nowhere else to go.
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s\n", output.Sanitize(err.Error()))
		return s.useOutput(config.ConfiguredOutput(config.File{}, in))
	}
	if cmd.Annotations[settingsAnnotation] == settingsFile {
		return s.useOutput(config.ConfiguredOutput(file, in))
	}
	settings, err := config.Resolve(file, in)
	return s.useOutput(settings.Output, err)
}

// staleActive reports an active_profile that names no profile, when nothing else chooses one. It is
// a fault in the file rather than in the command line.
func staleActive(f config.File, in config.Inputs) error {
	if in.Profile != "" || in.Getenv("WINK_PROFILE") != "" {
		return nil
	}
	_, _, err := config.Selected(f, in)
	return err
}

func (s *session) useOutput(format string, err error) error {
	s.configured = output.Format(format)
	return err
}

// options reads the output flags and falls back to the configured format. Any flag that chooses the
// shape of the output wins, so a configured format never makes a command line fail.
func (s *session) options(cmd *cobra.Command) output.Options {
	o := outputOptions(cmd)
	if o.Format == "" && o.JQ == "" && o.Template == "" && len(o.Columns) == 0 {
		o.Format = s.configured
	}
	return o
}

// render writes a command's result as the flags and the configuration ask.
func (s *session) render(cmd *cobra.Command, result output.Result) error {
	return s.renderWith(cmd, s.options(cmd), result)
}

// renderWith is render with output options that the command settled itself.
func (s *session) renderWith(cmd *cobra.Command, options output.Options, result output.Result) error {
	streams := s.streams
	streams.Out = cmd.OutOrStdout()
	return output.Render(streams, options, result)
}

// configuredFormat is the configured format for reporting an error. It does what it can: a second
// problem here must not hide the one being reported.
func configuredFormat(profile string, streams output.IO) output.Format {
	if streams.Getenv == nil {
		return ""
	}
	file, err := config.Load(configPath(streams))
	if err != nil {
		file = config.File{}
	}
	format, err := config.ConfiguredOutput(file, config.Inputs{Profile: profile, Getenv: streams.Getenv})
	if err != nil {
		return ""
	}
	return output.Format(format)
}
