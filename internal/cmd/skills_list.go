package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/skillkit"
)

// skillInstall is the state of one bundled skill at one destination.
type skillInstall struct {
	Client string `json:"client"`
	Scope  string `json:"scope"`
	Dest   string `json:"dest"`
	State  string `json:"state"`
	// Reason is the error text of a destination whose state is "failed".
	Reason string `json:"reason,omitempty"`
}

// skillListing is one bundled skill and where it is installed.
type skillListing struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description"`
	Installs    []skillInstall `json:"installs"`
}

func newSkillsListCommand(s *session) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the bundled agent skills and where they are installed",
		Long: "List the skills bundled with wink, and for each its state at every client and scope:\n" +
			"not-installed, current, outdated (an older release) or modified (edited locally).\n" +
			"A table or text shows one row per install (skill, client, scope, state, dest); JSON keeps every\n" +
			"destination, including those where the skill is not installed, under \"installs\".",
		Args:        takes(0, 0),
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return s.listSkills(cmd)
		},
	}
}

func (s *session) listSkills(cmd *cobra.Command) error {
	chosen, err := selectSkills(nil)
	if err != nil {
		return err
	}
	env, err := skillEnv(s)
	if err != nil {
		return err
	}
	targets, err := updateTargets(env, skillFlags{})
	if err != nil {
		return err
	}
	listing := []skillListing{}
	var lines []string
	failed := 0
	for _, k := range chosen {
		installs := inspectAll(targets, k)
		failed += countFailed(installs)
		listing = append(listing, skillListing{Name: k.Name, Version: k.Version, Description: k.Description, Installs: installs})
		lines = append(lines, fmt.Sprintf("%s %s: %s", k.Name, k.Version, k.Description))
	}
	options := s.options(cmd)
	options.DefaultColumns = []string{"name", "version", "description"}
	if format, err := output.Resolve(options, s.streams.TTY, true); err == nil && (format == output.Table || format == output.Text) {
		rows := installRows(listing)
		options.DefaultColumns = []string{"skill", "client", "scope", "state", "dest"}
		if failed > 0 {
			options.DefaultColumns = append(options.DefaultColumns, "reason")
		}
		return s.finishInspection(cmd, options, output.Result{Data: rows, Line: installLines(rows)}, failed)
	}
	return s.finishInspection(cmd, options, output.Result{Data: listing, Line: strings.Join(lines, "\n")}, failed)
}

// finishInspection renders r, then exits 1 when some destination could not be inspected.
func (s *session) finishInspection(cmd *cobra.Command, options output.Options, r output.Result, failed int) error {
	if err := s.renderWith(cmd, options, r); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d skill destination(s) could not be inspected: see the reasons above", failed)
	}
	return nil
}

// installRow is one line of the table and text forms of "skills list": one install of one skill.
type installRow struct {
	Skill  string `json:"skill"`
	Client string `json:"client"`
	Scope  string `json:"scope"`
	State  string `json:"state"`
	Dest   string `json:"dest"`
	Reason string `json:"reason,omitempty"`
}

// installRows flattens the listing to one row per install that exists. A skill installed nowhere
// gets a single not-installed row with no client, scope or dest, so it is not silently absent.
func installRows(listing []skillListing) []installRow {
	rows := []installRow{}
	for _, k := range listing {
		before := len(rows)
		for _, i := range k.Installs {
			if i.State != string(skillkit.StateNotInstalled) {
				rows = append(rows, installRow{Skill: k.Name, Client: i.Client, Scope: i.Scope, State: i.State, Dest: i.Dest, Reason: i.Reason})
			}
		}
		if len(rows) == before {
			rows = append(rows, installRow{Skill: k.Name, State: string(skillkit.StateNotInstalled)})
		}
	}
	return rows
}

func installLines(rows []installRow) string {
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = strings.TrimSpace(strings.Join([]string{r.Skill, r.Client, r.Scope, r.State, r.Dest, r.Reason}, " "))
	}
	return strings.Join(lines, "\n")
}

// stateFailed marks a destination whose inspection failed; Reason carries the error.
const stateFailed = "failed"

func countFailed(installs []skillInstall) int {
	n := 0
	for _, i := range installs {
		if i.State == stateFailed {
			n++
		}
	}
	return n
}

// inspectAll reports the state of skill k at every target. A destination that cannot be inspected is
// reported as failed with the error as its reason, and the others are still looked at.
func inspectAll(targets []skillkit.Target, k skillkit.Skill) []skillInstall {
	installs := make([]skillInstall, 0, len(targets))
	for _, t := range targets {
		dest := filepath.Join(t.Root, k.Name)
		state, err := skillkit.Inspect(dest, k)
		if err != nil {
			installs = append(installs, skillInstall{Client: t.Client, Scope: t.Scope, Dest: dest, State: stateFailed, Reason: err.Error()})
			continue
		}
		installs = append(installs, skillInstall{Client: t.Client, Scope: t.Scope, Dest: dest, State: string(state)})
	}
	return installs
}

func newSkillsPathCommand(s *session) *cobra.Command {
	var f skillFlags
	command := &cobra.Command{
		Use:   "path <name>",
		Short: "Print the directories a bundled skill is installed in",
		Long: "Print the directory of every install of the named skill that wink wrote (it carries a wink manifest),\n" +
			"one per line (a JSON list when piped).\n" +
			"Exits 5 when the skill is bundled but not installed anywhere.",
		Args:        takes(1, 1),
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.pathOfSkill(cmd, args[0], f)
		},
	}
	command.Flags().StringVar(&f.client, "client", "", "only this agent client: claude or codex (default: all)")
	command.Flags().StringVar(&f.scope, "scope", "", "only this scope: user or project (default: both)")
	completeValues(command, "client", "claude", "codex")
	completeValues(command, "scope", "user", "project")
	return command
}

func (s *session) pathOfSkill(cmd *cobra.Command, name string, f skillFlags) error {
	chosen, err := selectSkills([]string{name})
	if err != nil {
		return err
	}
	env, err := skillEnv(s)
	if err != nil {
		return err
	}
	targets, err := updateTargets(env, f)
	if err != nil {
		return err
	}
	installs := inspectAll(targets, chosen[0])
	dirs := []string{}
	failed := countFailed(installs)
	for _, i := range installs {
		if i.State == stateFailed {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), output.Sanitize(fmt.Sprintf("warning: %s: %s", i.Dest, i.Reason)))
			continue
		}
		// A modified state alone is not enough: a directory or symlink wink did not write is modified too.
		if i.State != string(skillkit.StateNotInstalled) && skillkit.HasManifest(i.Dest, chosen[0].Name) {
			dirs = append(dirs, i.Dest)
		}
	}
	if len(dirs) == 0 && failed == 0 {
		return &clierr.Error{Code: clierr.NotFound, Title: "Not installed",
			Detail: fmt.Sprintf("skill %q is not installed: run \"wink skills install\"", name)}
	}
	if len(dirs) == 0 {
		return fmt.Errorf("%d skill destination(s) could not be inspected: see the warnings above", failed)
	}
	if err := s.render(cmd, output.Result{Data: dirs, Line: strings.Join(dirs, "\n")}); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d skill destination(s) could not be inspected: see the warnings above", failed)
	}
	return nil
}
