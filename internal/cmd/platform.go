package cmd

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/api"
	"github.com/wink-travel/cli/internal/auth"
	"github.com/wink-travel/cli/internal/config"
	"github.com/wink-travel/cli/internal/version"
)

// apiOptions are how a command calls the platform at hosts, as the flags ask.
func apiOptions(cmd *cobra.Command, info version.Info, hosts config.Hosts) api.Options {
	flags := cmd.Flags()
	timeout, _ := flags.GetDuration("timeout")
	var debug io.Writer
	if on, _ := flags.GetBool("debug"); on {
		debug = cmd.ErrOrStderr()
	}
	return api.Options{Hosts: hosts, Version: info.Version, Timeout: timeout, Debug: debug, DryRun: dryRunOn(cmd)}
}

// platform returns a client that calls with the login of the selected profile, and the settings of
// this run. Nothing is sent, and no login is asked for, until a request is made.
func (s *session) platform(cmd *cobra.Command, info version.Info) (*api.Client, config.Settings, error) {
	file, err := config.Load(configPath(s.streams))
	if err != nil {
		return nil, config.Settings{}, err
	}
	return s.platformFrom(cmd, info, file)
}

// platformFrom is platform for a command that has read the config file already, and must go by what
// it read.
func (s *session) platformFrom(cmd *cobra.Command, info version.Info, file config.File) (*api.Client, config.Settings, error) {
	settings, err := config.Resolve(file, inputs(cmd, s.streams.Getenv))
	if err != nil {
		return nil, config.Settings{}, err
	}
	store, err := s.credentials(cmd)
	if err != nil {
		return nil, config.Settings{}, err
	}
	options := apiOptions(cmd, info, settings.Hosts)
	source := auth.NewSource(auth.SourceOptions{
		Store: store, ProfileID: settings.LoginID, API: options,
		Warn: func(warning string) { say(cmd, "Warning: %s", warning) },
	})
	// A failure to have a login says which profile to log in, as "wink auth token" does.
	options.Tokens = advisedSource{TokenSource: source, advice: s.adviceFor(cmd, store, settings)}
	return api.New(options), settings, nil
}
