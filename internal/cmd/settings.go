package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"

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
	return config.Inputs{Profile: profile, Env: env, Account: account, Getenv: getenv}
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
	streams := s.streams
	streams.Out = cmd.OutOrStdout()
	return output.Render(streams, s.options(cmd), result)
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
