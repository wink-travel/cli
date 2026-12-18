package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/skillkit"
	updater "github.com/wink-travel/cli/internal/update"
	"github.com/wink-travel/cli/internal/version"
)

// Tests replace these: by default they would start the test binary and look at the skills of
// whoever runs the tests.
var (
	afterCommand = showUpdateNotices
	startLookup  = updater.Start
	releaseURL   = updater.LatestURL
)

// showUpdateNotices tells the user, once command is done, about a newer wink or newer skills. It
// says nothing to scripts and agents, and nothing of its own failures.
func showUpdateNotices(ctx context.Context, info version.Info, command *cobra.Command, args []string, streams output.IO) {
	if !updater.Allowed(info.Version, streams.TTY, streams.ErrTTY, streams.Getenv) {
		return
	}
	// An interrupt asks wink to stop, a dry run promises that nothing is sent, and a completion
	// would show the notice in the middle of the line being typed.
	if ctx.Err() != nil || dryRunOn(command) || command.Name() == cobra.ShellCompRequestCmd {
		return
	}
	// A caller that asked for JSON, YAML or a table reads stderr as part of that output.
	if errorFormat(args, streams) != output.Text {
		return
	}
	path := configPath(streams)
	if path == "" {
		return
	}
	// A command that only shows a version or help must not be the one that creates the directory
	// of a user who has no configuration.
	if info, err := os.Stat(filepath.Dir(path)); err != nil || !info.IsDir() {
		return
	}
	executable, err := os.Executable()
	if err != nil {
		return
	}
	notifier := updater.Notifier{
		Dir:            updateDir(path),
		Version:        info.Version,
		Now:            time.Now(),
		StartLookup:    func() error { return startLookup(executable, filepath.Dir(path)) },
		SkillsOutdated: func() bool { return skillsOutdated(&session{streams: streams}) },
		Upgrade: func() string {
			build, _ := debug.ReadBuildInfo()
			return updater.Upgrade(executable, build)
		},
	}
	for _, line := range notifier.Notices(ctx) {
		_, _ = fmt.Fprintln(streams.Err, line)
	}
}

// lookUpRelease is what the wink that updater.Start starts does. Nobody sees its output. The wink that
// started it was allowed to, so what is refused here is only someone running it by hand.
func lookUpRelease(ctx context.Context, streams output.IO) int {
	if updater.SwitchedOff(streams.Getenv) {
		return clierr.General
	}
	path := configPath(streams)
	if path == "" || updater.LookUp(ctx, releaseURL, updateDir(path)) != nil {
		return clierr.General
	}
	return clierr.OK
}

func updateDir(configPath string) string { return filepath.Join(filepath.Dir(configPath), "update") }

// skillsOutdated reports whether "wink skills update", run here, would refresh a skill. One that was
// edited or that a newer wink installed does not count, because that command refuses it.
func skillsOutdated(s *session) bool {
	bundled, err := bundledSkills()
	if err != nil {
		return false
	}
	env, err := skillEnv(s)
	if err != nil {
		return false
	}
	targets, err := updateTargets(env, skillFlags{})
	if err != nil {
		return false
	}
	return slices.ContainsFunc(bundled, func(k skillkit.Skill) bool {
		return slices.ContainsFunc(inspectAll(targets, k), func(i skillInstall) bool {
			return i.State == string(skillkit.StateOutdated)
		})
	})
}
