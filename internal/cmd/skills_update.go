package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/skillkit"
	"github.com/wink-travel/cli/internal/version"
)

func newSkillsUpdateCommand(info version.Info, s *session) *cobra.Command {
	var f skillFlags
	command := &cobra.Command{
		Use:   "update [name...]",
		Short: "Refresh the agent skills that are already installed",
		Long: "Refresh the wink skills already installed for Claude Code and Codex, at user and project scope, with the versions bundled in this binary.\n" +
			"Nothing is installed anywhere new. A skill that was edited locally is left alone and reported as refused unless --force is given.",
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.updateSkills(cmd, info, args, f)
		},
	}
	command.Flags().StringVar(&f.client, "client", "", "only this agent client: claude or codex (default: all)")
	command.Flags().StringVar(&f.scope, "scope", "", "only this scope: user or project (default: both)")
	command.Flags().BoolVar(&f.force, "force", false, "replace a skill that was edited locally")
	return command
}

// updateTargets returns the destinations to look at, narrowed by the flags when they are given.
func updateTargets(env skillkit.Env, f skillFlags) ([]skillkit.Target, error) {
	if f.client != "" && f.client != "claude" && f.client != "codex" {
		return nil, clierr.Usagef("unknown client %q (want claude or codex)", f.client)
	}
	if f.scope != "" && f.scope != "user" && f.scope != "project" {
		return nil, clierr.Usagef("unknown scope %q (want user or project)", f.scope)
	}
	if env.Home == "" && f.scope != "project" {
		return nil, clierr.Usagef("HOME is not set; cannot resolve user-scope skill directories (--scope project does not need it)")
	}
	var out []skillkit.Target
	for _, t := range skillkit.AllTargets(env) {
		if (f.client == "" || f.client == t.Client) && (f.scope == "" || f.scope == t.Scope) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *session) updateSkills(cmd *cobra.Command, info version.Info, names []string, f skillFlags) error {
	chosen, err := selectSkills(names)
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
	results := []skillResult{}
	var lines []string
	refused := 0
	for _, t := range targets {
		for _, k := range chosen {
			dest := filepath.Join(t.Root, k.Name)
			state, err := skillkit.Inspect(dest, k)
			if err != nil {
				return fmt.Errorf("inspect %s: %w", k.Name, err)
			}
			if state == skillkit.StateNotInstalled {
				continue
			}
			out, err := skillkit.Install(dest, k, info.Version, f.force)
			if err != nil {
				return fmt.Errorf("update %s: %w", k.Name, err)
			}
			r := skillResult{Skill: k.Name, Client: t.Client, Scope: t.Scope, Dest: out.Dest, Result: out.Result, Reason: out.Reason}
			results = append(results, r)
			lines = append(lines, r.line())
			if out.Result == skillkit.ResultRefused {
				refused++
			}
		}
	}
	if err := s.render(cmd, output.Result{Data: results, Line: strings.Join(lines, "\n")}); err != nil {
		return err
	}
	if refused > 0 {
		return clierr.Usagef("%d skill update(s) were refused: see the result above; use --force to replace local changes", refused)
	}
	return nil
}
