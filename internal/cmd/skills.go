package cmd

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wink-travel/cli/internal/clierr"
	"github.com/wink-travel/cli/internal/output"
	"github.com/wink-travel/cli/internal/skillkit"
	"github.com/wink-travel/cli/internal/version"
	"github.com/wink-travel/cli/skills"
)

// bundledSkills returns the skills embedded in this binary; tests replace it.
var bundledSkills = func() ([]skillkit.Skill, error) { return skillkit.Bundled(skills.FS) }

// skillResult is one skill at one destination.
type skillResult struct {
	Skill  string `json:"skill"`
	Client string `json:"client"`
	Scope  string `json:"scope"`
	Dest   string `json:"dest"`
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
}

func (r skillResult) line() string {
	if r.Reason != "" {
		return fmt.Sprintf("%s %s (%s, %s): %s", r.Result, r.Dest, r.Client, r.Scope, r.Reason)
	}
	return fmt.Sprintf("%s %s (%s, %s)", r.Result, r.Dest, r.Client, r.Scope)
}

// newSkillsCommand returns "wink skills".
func newSkillsCommand(info version.Info, s *session) *cobra.Command {
	group := &cobra.Command{Use: "skills", Short: "Install the agent skills that ship with wink",
		Annotations: map[string]string{settingsAnnotation: settingsOptional}}
	group.AddCommand(newSkillsInstallCommand(info, s), newSkillsUpdateCommand(info, s),
		newSkillsListCommand(s), newSkillsPathCommand(s))
	return group
}

type skillFlags struct {
	client, scope string
	force         bool
}

func newSkillsInstallCommand(info version.Info, s *session) *cobra.Command {
	var f skillFlags
	command := &cobra.Command{
		Use:   "install [name...]",
		Short: "Install agent skills for Claude Code and Codex",
		Long: "Install the skills bundled with wink (all of them, or the names given) where Claude Code and Codex read them.\n" +
			"A skill that was edited locally is left alone and reported as refused unless --force is given.",
		// Skills are local files: no login is needed, and a broken config file only warns.
		Annotations: map[string]string{settingsAnnotation: settingsOptional},
		RunE: func(cmd *cobra.Command, args []string) error {
			return s.installSkills(cmd, info, args, f)
		},
	}
	command.Flags().StringVar(&f.client, "client", "all", "agent client: claude, codex or all")
	command.Flags().StringVar(&f.scope, "scope", "user", "where to install: user or project")
	command.Flags().BoolVar(&f.force, "force", false, "replace a skill that was edited locally")
	return command
}

// selectSkills returns the bundled skills called names, or all of them when none are named. A name
// that is not bundled is a usage error, found before anything is written.
func selectSkills(names []string) ([]skillkit.Skill, error) {
	all, err := bundledSkills()
	if err != nil {
		return nil, fmt.Errorf("read the bundled skills: %w", err)
	}
	if len(names) == 0 {
		return all, nil
	}
	var chosen []skillkit.Skill
	for _, name := range names {
		i := slices.IndexFunc(all, func(k skillkit.Skill) bool { return k.Name == name })
		if i < 0 || strings.ContainsAny(name, "/\\") {
			var have []string
			for _, k := range all {
				have = append(have, k.Name)
			}
			return nil, clierr.Usagef("no bundled skill %q: the bundled skills are %s", name, strings.Join(have, ", "))
		}
		chosen = append(chosen, all[i])
	}
	return chosen, nil
}

func (s *session) installSkills(cmd *cobra.Command, info version.Info, names []string, f skillFlags) error {
	chosen, err := selectSkills(names)
	if err != nil {
		return err
	}
	env, err := skillEnv(s)
	if err != nil {
		return err
	}
	targets, err := skillkit.Targets(env, f.client, f.scope)
	if err != nil {
		return clierr.Usagef("%s", err.Error())
	}
	var results []skillResult
	var lines []string
	refused := 0
	for _, t := range targets {
		for _, k := range chosen {
			out, err := skillkit.Install(filepath.Join(t.Root, k.Name), k, info.Version, f.force)
			if err != nil {
				return fmt.Errorf("install %s: %w", k.Name, err)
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
		return clierr.Usagef("%d skill install(s) were refused: see the result above; use --force to replace local changes", refused)
	}
	return nil
}
