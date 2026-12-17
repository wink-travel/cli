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
	completeValues(command, "client", "claude", "codex", "all")
	completeValues(command, "scope", "user", "project")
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
	for _, name := range dedupe(names) {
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

// dedupe returns names without repeats, in the order first given.
func dedupe(names []string) []string {
	var out []string
	for _, n := range names {
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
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
	for _, t := range targets {
		for _, k := range chosen {
			dest := filepath.Join(t.Root, k.Name)
			results = append(results, installOne(dest, t, k, info.Version, f.force))
		}
	}
	return s.finishSkills(cmd, results, "install", "")
}

// installOne installs k at dest. An I/O error becomes a "failed" result, so that the other
// destinations are still tried and reported.
func installOne(dest string, t skillkit.Target, k skillkit.Skill, cliVersion string, force bool) skillResult {
	out, err := skillkit.Install(dest, k, cliVersion, force)
	if err != nil {
		return skillResult{Skill: k.Name, Client: t.Client, Scope: t.Scope, Dest: dest, Result: skillkit.ResultFailed, Reason: err.Error()}
	}
	return skillResult{Skill: k.Name, Client: t.Client, Scope: t.Scope, Dest: out.Dest, Result: out.Result, Reason: out.Reason}
}

// finishSkills renders every result, then reports refusals (exit 2) and failures (exit 1). The text
// forms print emptyLine when there is no result; JSON and YAML stay an empty list.
func (s *session) finishSkills(cmd *cobra.Command, results []skillResult, verb, emptyLine string) error {
	if results == nil {
		results = []skillResult{}
	}
	lines := make([]string, len(results))
	refused, failed := 0, 0
	for i, r := range results {
		lines[i] = r.line()
		switch r.Result {
		case skillkit.ResultRefused:
			refused++
		case skillkit.ResultFailed:
			failed++
		}
	}
	line := strings.Join(lines, "\n")
	if len(results) == 0 {
		line = emptyLine
	}
	if err := s.render(cmd, output.Result{Data: results, Line: line}); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d skill %s(s) failed: see the reasons above", failed, verb)
	}
	if refused > 0 {
		return clierr.Usagef("%d skill %s(s) were refused: see the reasons above", refused, verb)
	}
	return nil
}
