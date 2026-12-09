# Agent skills: `wink-cli` and `wink skills` Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship an embedded `wink-cli` agent skill, a `wink skills list|install|update|path` command that installs it for Claude Code and Codex, and CI tests that keep the skill's examples and exit-code table true to the binary.

**Architecture:** `skills/` (root package, `go:embed`) holds the Markdown. `internal/skillkit` is pure logic (frontmatter, hashing, manifest, install states, destinations, example extraction); `internal/cmd/skills*.go` wires it to cobra; tests in `internal/cmd` check the examples and the exit-code block against the real command tree.

**Tech Stack:** Go 1.26, cobra, `go.yaml.in/yaml/v3` (already in go.mod), stdlib only otherwise.

**Spec:** `docs/superpowers/specs/2026-12-09-agent-skills-design.md` (approved)

## Global Constraints

- No new dependency; no network; `wink skills` needs no login and no readable config (`Annotations: {settingsAnnotation: settingsOptional}`).
- Installed files `0644`, directories `0755`; nothing is ever written outside the destination directory.
- Frontmatter: `name` = folder, `^[a-z0-9]+(-[a-z0-9]+)*$`, ≤ 64; `description` non-empty ≤ 1024; `license: Apache-2.0`; `compatibility` ≤ 500; `metadata.version`; top-level keys only from `name, description, license, compatibility, metadata, allowed-tools, argument-hint, disable-model-invocation, user-invocable, model, effort, context, agent, hooks`.
- Manifest `.wink-skill.json`: `{"schema":1,"name","skillVersion","cliVersion","files":{relpath:sha256hex}}`. **File hashes decide every state**; versions are informational.
- Destinations: claude user `~/.claude/skills`, project `.claude/skills`; codex user `$CODEX_HOME/skills` (default `~/.codex/skills`), project `.agents/skills`. Defaults: scope `user`, client `all`.
- Commit messages: `<type>(scope): lowercase imperative`, ending with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. TDD; `make cover` stays ≥ 80%; `make lint` clean. Never hand-edit `internal/cmd/generated/`.
- Skill text is English (the CLI is English-only; the i18n rule does not apply).

## Review Focus

1. A destination that is a symlink, a file, or holds a user's extra file → refused (even with `--force` for symlink/file), nothing written (Task 4).
2. A failure mid-install (unwritable parent) leaves the old skill intact and no temp directory behind (Task 4).
3. A name argument that is not bundled, or tries `../x`, is exit 2 listing the bundled names and writes nothing (Task 6).
4. `HOME` empty or the client home missing: a clear exit-2 message, never a stray `~/.codex` (Task 5).
5. Examples written with `$ ` prefix, `NAME=v wink …`, `\` continuations, quotes, pipes and `<placeholders>` are checked, not skipped or misparsed (Task 9).

---

### Task 0: Branch

- [ ] **Step 1:** `git switch -c feat/agent-skills` (master is protected; never commit there). Commit the already-written design doc first: `docs(skills): design for agent skills and wink skills (#29)`.

### Task 1: Frontmatter parsing and validation

**Files:** Create `internal/skillkit/frontmatter.go`, `internal/skillkit/frontmatter_test.go`

**Interfaces:**
- Produces: `type Frontmatter struct{ Name, Description, License, Compatibility string; Version string; Keys []string }`; `func ParseFrontmatter(md []byte) (Frontmatter, error)` (YAML between leading `---\n` and the next `\n---\n`; `Version` from `metadata.version`; `Keys` the top-level keys); `func ValidateFrontmatter(f Frontmatter, folder string) []error` (one error per broken rule).

- [ ] **Step 1: Failing tests** `TestParseFrontmatter` (good doc → fields; no `---` start → error), and `TestValidateFrontmatter` as a table: valid → none; each rule broken alone gives exactly one error whose text names the rule: name≠folder, bad name chars, name 65 chars, empty description, description 1025 chars, missing/other license, compatibility 501 chars, missing `metadata.version`, unknown key `foo`.
- [ ] **Step 2:** `go test ./internal/skillkit -run Frontmatter` → FAIL (undefined).
- [ ] **Step 3:** Implement with `go.yaml.in/yaml/v3` into a `yaml.Node`/map to get keys.
- [ ] **Step 4:** Tests PASS. **Step 5:** commit `feat(skills): parse and validate skill frontmatter (#29)`.

### Task 2: Bundled skills

**Files:** Create `skills/embed.go`, `skills/wink-cli/SKILL.md` (stub, replaced in Task 11), `internal/skillkit/bundled.go`, `internal/skillkit/bundled_test.go`

**Interfaces:**
- Produces: `package skills; var FS embed.FS` (`//go:embed all:wink-cli`); `type File struct{ Path string; Data []byte }` (Path slash-separated, relative to the skill dir); `type Skill struct{ Name, Version, Description string; Files []File }` (Files sorted by Path); `func Bundled(fsys fs.FS) ([]Skill, error)` (each top-level dir with a SKILL.md; validates frontmatter, returns an error naming the skill if invalid); `func (s Skill) Hashes() map[string]string` (path → sha256 hex).
- The stub SKILL.md has valid frontmatter (`name: wink-cli`, `metadata.version: "0.1.0"`, license, compatibility, description) and the markers `<!-- exit-codes:begin -->` / `<!-- exit-codes:end -->` on their own lines, empty between.

- [ ] **Step 1: Failing tests:** `TestBundledReadsTheEmbeddedSkills` (uses `skills.FS`: one skill named `wink-cli`, Files include `SKILL.md`, sorted); `TestBundledRejectsAnInvalidSkill` (an `fstest.MapFS` with a bad name → error mentioning the skill); `TestHashesAreStable`.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement. **Step 4:** PASS. **Step 5:** commit `feat(skills): embed the wink-cli skill (#29)`.

### Task 3: Manifest and install state

**Files:** Create `internal/skillkit/manifest.go`, `internal/skillkit/state.go` + tests.

**Interfaces:**
- Produces: `type Manifest struct{ Schema int; Name, SkillVersion, CLIVersion string; Files map[string]string }` (JSON keys as in Global Constraints); `const ManifestFile = ".wink-skill.json"`; `type State string` with `StateNotInstalled="not-installed"`, `StateCurrent="current"`, `StateOutdated="outdated"`, `StateModified="modified"`; `func Inspect(dest string, s Skill) (State, error)` (`error` only for I/O failures other than absence).
- Rules: dest absent → NotInstalled. Dest is a symlink or not a directory → Modified. Manifest missing, unreadable, other name, or `Schema != 1` → Modified. Any file on disk (other than the manifest) not in the manifest, or whose hash differs from the manifest → Modified. Otherwise untouched: manifest hashes equal the bundled `Hashes()` → Current, else Outdated.

- [ ] **Step 1: Failing table test** `TestInspect` under `t.TempDir()`, one case per rule above plus "edited file", "extra file", "manifest of another skill", "schema 2", "schema missing".
- [ ] **Step 2–4:** red, implement, green. **Step 5:** commit `feat(skills): tell an untouched install from an edited one (#29)`.

### Task 4: Install writer

**Files:** Create `internal/skillkit/install.go`, `install_test.go`

**Interfaces:**
- Consumes: `Skill`, `Manifest`, `Inspect`.
- Produces: `type Outcome struct{ Dest, Result, Reason string }` with `Result` one of `"written"`, `"unchanged"`, `"refused"`; `func Install(dest string, s Skill, cliVersion string, force bool) (Outcome, error)` (`error` only for I/O failure).
- Behaviour: NotInstalled → write. Current → `unchanged` (touch nothing). Outdated → overwrite. Modified → `refused` with a `Reason` naming dest, unless `force` — except dest a symlink or non-directory, which is always refused. Writing: create parent dirs (`0755`), stage in a temp dir **in the same parent**, write files `0644` and the manifest, rename the old dir aside, rename the new one in, remove the old; on any failure remove the temp dir and restore the old one.

- [ ] **Step 1: Failing tests:** `TestInstallWritesFilesAndManifest` (modes `0644`/`0755`, manifest hashes match); `TestInstallIsANoOpWhenCurrent` (mtime of a file unchanged); `TestInstallOverwritesAnOutdatedSkill`; `TestInstallRefusesAnEditedSkill` (edited file kept byte-for-byte; `Result=="refused"`); `TestInstallRefusesAnExtraFile`; `TestForceReplacesAModifiedSkill`; `TestForceNeverFollowsASymlink` (symlink to a dir elsewhere: refused, target untouched); `TestInstallAFileInTheWayIsRefused`; `TestFailedInstallLeavesTheOldSkill` (parent made read-only after the old install; skip on Windows/root; assert old files intact, no `.tmp` sibling left).
- [ ] **Step 2–4:** red, implement, green. **Step 5:** commit `feat(skills): install a skill without clobbering local edits (#29)`.

### Task 5: Destinations

**Files:** Create `internal/skillkit/targets.go`, `targets_test.go`

**Interfaces:**
- Produces: `type Env struct{ Home, CodexHome, Cwd string }` (`CodexHome` empty = default); `type Target struct{ Client, Scope, Root string }`; `func ProjectRoot(cwd string) string` (nearest ancestor holding `.git` as dir or file, else `cwd`); `func Targets(env Env, client, scope string) ([]Target, error)` where `client` is `claude|codex|all` and `scope` `user|project`; `func AllTargets(env Env) []Target` (the four, for `update`/`list`/`path`).
- Rules: unknown client/scope → `ErrUsage`-style error (`errors.New`, command layer maps to exit 2). `Home == ""` for a user scope → error saying HOME is not set. With `client=="all"` at user scope, drop a client whose home directory (`~/.claude`, or `CodexHome`/`~/.codex`) does not exist; if none is left → error telling the caller to pass `--client`. An explicit `claude`/`codex` is never dropped. Project scope never drops.

- [ ] **Step 1: Failing tests** under `t.TempDir()`: every client × scope path; `CodexHome` override; `.git` as directory, as file (worktree), none; the skip rule and its error; explicit client not skipped; empty Home; bad flag values.
- [ ] **Step 2–4**, **Step 5:** commit `feat(skills): resolve where skills are installed (#29)`.

### Task 6: `wink skills install`

**Files:** Create `internal/cmd/skills.go` (the `skills` group + `install`), `internal/cmd/skills_env.go` (`skillEnv(s *session) skillkit.Env`: `Home` from `os.UserHomeDir` falling back to `s.streams.Getenv("HOME")`, `CodexHome` from `s.streams.Getenv("CODEX_HOME")`, `Cwd` from `os.Getwd`), `internal/cmd/skills_test.go`. Modify `internal/cmd/root.go` (add `newSkillsCommand(info, s)` to the `AddCommand` list), `internal/cmd/catalog_test.go` (add `"skills install"`, `"skills list"`, `"skills path"`, `"skills update"` to `coreCommands`), regenerate goldens.

**Interfaces:**
- Consumes: `skills.FS`, `skillkit.Bundled/Targets/Install`.
- Produces: `func newSkillsCommand(info version.Info, s *session) *cobra.Command`; `install [name…] --client --scope --force`. Result data: a JSON list of `{"skill","client","scope","dest","result","reason"?}`. Exit 2 (`clierr.Usagef`) when any outcome is `refused` (after rendering the whole list), or a name is not bundled (listing the bundled names; checked before writing anything; names containing a path separator are never bundled).
- Test helper: `invokeSkills(t, home, codexHome, cwd string, args ...string) outcome` builds `output.IO` with a `Getenv` serving those values and calls `Execute`; it uses `t.Chdir(cwd)`.

- [ ] **Step 1: Failing tests:** `TestSkillsInstallUserScopeBothClients` (home has `.claude` and `.codex`: both dirs get `wink-cli/SKILL.md` + manifest; exit 0; JSON list of two `written`); `TestSkillsInstallSkipsAMissingClientHome`; `TestSkillsInstallNothingToInstallIsExit2`; `TestSkillsInstallProjectScopeUsesTheGitRoot` (cwd in a subdirectory of a repo with `.git`); `TestSkillsInstallRefusesEditedSkillExit2AndKeepsOthers` (edited in claude, codex still written, exit 2); `TestSkillsInstallForce`; `TestSkillsInstallUnknownNameWritesNothing` (`nope` and `../x`); `TestSkillsNeedNoLoginOrConfig` (WINK_CONFIG_DIR holding garbage → still exit 0).
- [ ] **Step 2–4:** red; implement; green; run `go test ./internal/cmd -run Catalog -update` and review the golden diff (only the new commands appear). **Step 5:** commit `feat(skills): add wink skills install (#29)`.

### Task 7: `wink skills update`

**Files:** Modify `internal/cmd/skills.go` (or new `skills_update.go`), `skills_test.go`

**Interfaces:** `update [name…] [--client] [--scope] [--force]`: over `skillkit.AllTargets` (narrowed by flags when given), for each target+skill whose `Inspect` ≠ `NotInstalled`, call `Install`; never installs anywhere new. Same result list and exit-2 rule as install. No installed skill found → empty list, exit 0.

- [ ] **Step 1: Failing tests:** `TestSkillsUpdateRefreshesAnOutdatedInstall` (install with a fake older bundled content via a package-level `bundledSkills` seam, or by editing the manifest hashes consistently; assert files rewritten); `TestSkillsUpdateInstallsNothingNew`; `TestSkillsUpdateRefusesAnEditedSkill`; `TestSkillsUpdateNarrowedByClient`.
- [ ] **Step 2–4**, **Step 5:** commit `feat(skills): add wink skills update (#29)`.

### Task 8: `wink skills list` and `path`

**Files:** Modify `internal/cmd/skills.go` (or `skills_list.go`), `skills_test.go`

**Interfaces:** `list` → rows `{"name","version","description","installs":[{"client","scope","dest","state"}]}` over all four targets; table default columns `name, version, description`. `path <name> [--client] [--scope]` → dest dirs of installs whose state ≠ `not-installed`, one per line (JSON list when piped); a name not bundled is exit 2; bundled but not installed anywhere is exit 5 (`&clierr.Error{Code: clierr.NotFound, …}`).

- [ ] **Step 1: Failing tests:** `TestSkillsListShowsStatePerInstall` (not-installed, current, outdated, modified); `TestSkillsPathPrintsInstalledDirs`; `TestSkillsPathNotInstalledIsExit5`; `TestSkillsPathUnknownSkillIsExit2`.
- [ ] **Step 2–4**, **Step 5:** commit `feat(skills): add wink skills list and path (#29)`.

### Task 9: The example check

**Files:** Create `internal/skillkit/examples.go`, `examples_test.go`, `internal/cmd/skills_examples_test.go`

**Interfaces:**
- Produces (skillkit): `type Example struct{ File string; Line int; Words []string }` (words after `wink`); `func ExtractExamples(file string, md []byte) []Example`: only fenced blocks whose info string is `bash`, `sh`, `shell` or `console`; a line counts when, after an optional `$ ` and leading `NAME=value` words, it starts with `wink`; join `\`-continued lines; cut at the first unquoted `|`, `&&`, `||`, `;`, `>`, `<` (a `<placeholder>` word is not a redirection: a `<` that begins a word closed by `>` is literal); tokenize with quotes (`'…'`, `"…"`) and backslash escapes; `Line` is the 1-based line of the first physical line.
- Produces (cmd test): `func checkExample(root *cobra.Command, e skillkit.Example) error`: `root.Find(words)`; fail if no command resolves or leftover words begin a non-flag word on a command that has subcommands; `cmd.ParseFlags(rest)` must succeed (global flags are persistent on the root, so they resolve); then `cmd.Args` (if set) must accept the positionals, where each word is one positional and a word of the form `<…>` counts as one. Never calls `RunE`.

- [ ] **Step 1: Failing tests (skillkit):** `TestExtractExamples` table: plain, `$ ` prefix, `WINK_ACCOUNT=x wink …`, continuation, pipe to `jq`, `&&`, quoted argument with spaces, `<id>` placeholder, `text`-tagged block ignored, a prose line starting with `wink` outside a fence ignored, line numbers.
- [ ] **Step 2: Failing tests (cmd):** `TestCheckExampleAcceptsRealCommands` (`account list`, `commands --search "x" --json`, `schema extranet activity create`, `webhooks list -o json --jq .`, `skills install --client all --scope project`); `TestCheckExampleRejects` (a renamed flag `--clients`, an unknown command `wink webhooks lisst`, an unknown group, a missing required positional such as `wink schema` with none) — this pins the acceptance criterion "CI has been seen failing on a renamed flag"; `TestBundledSkillExamplesResolve` walks every `*.md` of `skills.FS`, builds `NewRootCommand(testInfo, io)`, and reports every failure as `file:line: wink …: reason`.
- [ ] **Step 3–4:** red, implement, green. **Step 5:** commit `test(skills): fail CI when a skill example names a command or flag that is gone (#29)`.

### Task 10: The generated exit-code block

**Files:** Create `internal/cmd/skills_exitcodes_test.go`; modify `skills/wink-cli/SKILL.md` (via `-update`)

**Interfaces:**
- Produces (test file): `func exitCodeBlock() string`: markers lines plus a Markdown table `| Code | Meaning |` with one row per `clierr.Codes()` entry; `func replaceBlock(md []byte, block string) ([]byte, error)` (error when a marker is missing or duplicated).

- [ ] **Step 1: Failing tests:** `TestReplaceBlock` (replaces only between markers; missing marker → error); `TestExitCodeBlockIsCurrent` (reads the embedded SKILL.md, fails with a hint to run `go test ./internal/cmd -run ExitCodeBlock -update`; with `*update` rewrites `../../skills/wink-cli/SKILL.md`); `TestAdviceMentionsOnlyRealExitCodes` (every `exit (code )?N` or `N →` pattern outside the block names an N in `clierr.Codes()`).
- [ ] **Step 2:** red. **Step 3:** implement, run with `-update` once, review the diff of the SKILL.md. **Step 4:** green. **Step 5:** commit `test(skills): generate the exit-code table from clierr (#29)`.

### Task 11: Write the `wink-cli` skill

**Files:** Modify `skills/wink-cli/SKILL.md`; create `skills/wink-cli/references/auth.md`, `skills/wink-cli/references/worked-examples.md`

**Content (keep SKILL.md under ~200 lines; no command catalog):** the eight sections of the spec's "The `wink-cli` skill (content)", in order, with `description` written as triggers ("Use when you need to call the Wink Platform… from a shell"), `metadata.version: "1.0.0"`, `compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.`. `references/auth.md`: the unattended options and the device-flow JSON line on stderr. `references/worked-examples.md`: three short flows. Before writing an example, confirm it with `wink commands --search`/`wink schema`/`--help` on a built binary (`make build`), because Task 9's test rejects anything that does not resolve. Inline the exit-code advice (3 → log in again; 4 → wrong account or missing scope; 6 → back off and retry later; 2 → re-read `wink schema <command>` instead of retrying; 5 from `wink account current` → select an account). No Homebrew hint.

- [ ] **Step 1:** write the three files; run `go test ./internal/cmd -run 'Skill|Example|ExitCode'` and `go test ./internal/skillkit` → PASS (frontmatter valid, every example resolves, block current).
- [ ] **Step 2:** read the skill once as an agent would: every instruction is actionable with only `wink` and this text. **Step 3:** commit `feat(skills): write the wink-cli skill (#29)`.

### Task 12: Docs and gate

**Files:** Modify `README.md` (new "Agent skills" section after "Command model"; add `skills` to the Core row of the command-model table; fix nothing else), `CONTRIBUTING.md` (a "Skills" paragraph: where they live, how examples are checked, `go test ./internal/cmd -run ExitCodeBlock -update`, that `metadata.version` is bumped by hand when advice changes).

- [ ] **Step 1:** edit. **Step 2:** `make lint && make cover` → both pass, coverage ≥ 80%. **Step 3:** manual smoke on a built binary with `HOME=$(mktemp -d)`: `mkdir -p $HOME/.claude; bin/wink skills install`, `bin/wink skills list`, edit a file, `bin/wink skills update` (refused, exit 2), `--force` (written). **Step 4:** commit `docs(skills): document wink skills and how skills are checked (#29)`.
- [ ] **Step 5:** push `-u` and ask the user before opening the PR (target and wording are theirs); afterwards comment on #29 and the epic #27 which parts are done (parts 2–3 remain).
