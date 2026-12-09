# Agent skills: the `wink-cli` skill and `wink skills` (design)

Status: draft, awaiting approval. Part 1 of #29. Size: a project (embedded content, an install command, and a CI check on the content).

## Why

An agent with a shell can use `wink` instead of an MCP server, but only if it knows how: authenticate when no person is present, select an account, discover commands instead of guessing, ask for JSON, dry-run before changing anything, and read the exit codes. An MCP server carries that in tool descriptions; a CLI has no such channel. So we ship **Agent Skills** (`SKILL.md` plus `references/`) that teach it, and a command that installs them where Claude Code and Codex look.

The users are **customers' agents after a public release**. They run whatever `wink` version the customer installed, so the skill must match that binary exactly, install without surprises, and never destroy what the customer edited.

This is part 1 of #29. Parts 2 and 3 follow separately (see Non-goals).

## Approaches

- **A. Hand-written skills, embedded, validated by Go tests (chosen).** `skills/wink-cli/…` is plain Markdown. A test resolves every `wink …` example against the real cobra tree, and the exit-code table is generated from `clierr.Codes`. A renamed flag fails CI in the PR that renames it.
- **B. Skills generated from templates.** Facts cannot drift, but the skills are hard to write and review and agent-facing prose reads worse. Only the exit-code table is generated (inside A).
- **C. Skills in the repo, downloaded by `wink skills install`.** Rejected: the installed skill would not match the installed CLI, and it fails offline and in air-gapped CI.

Picked: A, with B's generation limited to the exit-code table (decision of the user).

## Design

### Layout

- `skills/embed.go` (package `skills`): `//go:embed all:wink-cli` and exports `FS`. `go:embed` cannot reach upward from `internal/`, hence a package at the root.
- `skills/wink-cli/SKILL.md` and `skills/wink-cli/references/*.md`.
- `internal/skillkit`: reading the bundled skills, frontmatter parsing and validation, hashing, the install manifest, installing and updating. No cobra, no network.
- `internal/cmd/skills.go`: `wink skills list | install | update | path`.
- Tests: `internal/skillkit/*_test.go`, and `internal/cmd/skills_examples_test.go` for the example check.

### The `wink-cli` skill (content)

Short, always applicable, workflow guidance and a few worked examples. **No copy of the command catalog**: it teaches runtime discovery (`wink commands --search "<intent>"`, `wink schema <command>`, `wink <group> --help`). It covers, in this order:

1. Checking the CLI is there (`wink version`; `go install github.com/wink-travel/cli/cmd/wink@latest` and the container image as install hints. **No Homebrew hint** until #28 ships).
2. Auth decision tree: `wink auth status` first; the device flow when a person is present (relay `user_code` and `verification_uri` from the one JSON line on stderr); `WINK_CLIENT_ID`/`WINK_CLIENT_SECRET` or `WINK_TOKEN` when unattended; never print or log a token (so never `wink auth token` into a transcript).
3. Account context: `wink account current`, then `list`/`select`, `--account` for one call; most operations are account-scoped.
4. Discovery loop: `commands --search` → `schema` → run; prefer generated commands, fall back to `wink api`.
5. Output discipline: `-o json` (default when not a terminal), `--jq` to keep context small, `--paginate` used deliberately; `wink account get` prints payout bank details, so do not pipe it into a transcript.
6. Safety: `--dry-run` before any change; never pass `--yes` without the user's explicit approval; restate what will change, and on which account, first.
7. Exit codes: the generated table, then hand-written advice per code (3 → log in again; 4 → wrong account or missing scope; 6 → back off and retry later; 2 → re-read `wink schema` instead of retrying; 5 on `account current` → select one).
8. Environments: check `--env`/the profile before writing; never test on prod when staging was meant.

The skill is written in English; the CLI is English-only, so the i18n rule does not apply here.

**Frontmatter** follows the wink-skills `validate-skill.ts` rules, plus the keys the issue requires: `name` (equals the folder, `^[a-z0-9]+(-[a-z0-9]+)*$`, ≤ 64), `description` (non-empty, ≤ 1024), `license: Apache-2.0`, `compatibility` (≤ 500), `metadata.version`; no other top-level key outside the set that script allows: `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`, `argument-hint`, `disable-model-invocation`, `user-invocable`, `model`, `effort`, `context`, `agent`, `hooks`. A `agents/openai.yaml`, if ever added, needs `interface.display_name`, `short_description` and `default_prompt`; part 1 has none. `metadata.version` is the skill's own semver, edited by hand when the content changes in a way agents should notice.

**Generated exit-code table.** (The test lives in `internal/cmd` and reuses the existing `-update` flag of `catalog_test.go`.) Between `<!-- exit-codes:begin -->` and `<!-- exit-codes:end -->` in the skill is the table from `clierr.Codes()`. A test fails when the committed block differs from what the code produces, and `go test ./internal/cmd -update` rewrites it. The advice around it is hand-written; the test also checks that every code number mentioned in the advice exists.

### The example check

For every fenced block tagged `bash`, `sh`, `shell` or `console` in any `*.md` of a bundled skill, take each command that starts with `wink` (after an optional `$ `, leading `NAME=value` words, or a line continuation `\`), cut at the first unquoted `|`, `&&`, `||`, `;` or redirection, split it into words with a small shell-style tokenizer (quotes, escapes; no new dependency), and check it against `NewRootCommand(...)` **without running anything**:

- the command words resolve (`root.Find`), and the resolved command is not just the group when more words were given;
- every `--flag`/`-f` exists on that command or is inherited (parse with the command's flag set; an unknown flag fails);
- the positional count satisfies the command's `Args`; a word in `<angle brackets>` counts as one positional.

Other fence tags (`text`, `json`, none) are not checked, which is how a deliberately invalid or illustrative line is written. A failure names the file, the line and what did not resolve. A unit test feeds the checker a fixture with a renamed flag and a missing command and asserts it fails (the acceptance criterion).

### `wink skills`

None of these needs a login or a readable config file: they carry the `settingsAnnotation: settingsOptional` annotation, as `wink commands` and `wink schema` do. The global options (`--account`, `--env`, `--profile`) are accepted, being persistent flags of the root, and ignored. Output goes through the usual renderer (JSON when piped).

- `wink skills list`: bundled skills with `name`, `version`, `description`; for each, where it is installed (all four locations) and its state: `not-installed`, `current`, `outdated` (bundled differs, installed untouched), `modified` (edited locally).
- `wink skills install [name…] [--client claude|codex|all] [--scope user|project] [--force]`. No names means all bundled skills. Defaults: scope `user`; client `all`.
- `wink skills update [name…] [--client …] [--scope …] [--force]`: refreshes what is installed (any of the four locations unless narrowed) to the binary's version; installs nothing new.
- `wink skills path <name> [--client …] [--scope …]`: prints the install directories of that skill, one per line (JSON when piped); exit 5 when it is not installed.

**Destinations** (the skill goes into `<root>/<name>/`):

| client | user | project |
|---|---|---|
| claude | `~/.claude/skills` | `.claude/skills` |
| codex | `~/.agents/skills` | `.agents/skills` |

Changed after review: OpenAI's docs list `~/.agents/skills` for user scope (`CODEX_HOME` is not part of skill discovery, so it is not read).

Project paths are relative to the nearest ancestor of the working directory that holds a `.git` (a directory, or a file as in a worktree or submodule; found by walking up, no `git` binary needed), else the working directory itself; the command prints the resolved paths. User and project installs, and the two clients, are independent of each other; `.agents/skills` may be shared with other tools, and a skill of ours is only touched when it carries our manifest. With the default `--client all` at user scope, a client that is not installed is skipped, judged by `~/.claude` and `~/.codex` (Codex's own state directory; `~/.agents` may be shared with other tools and exist without Codex), so no stray directories are created; if that leaves nothing, exit 2 asks for an explicit `--client`. An explicit `--client` always writes.

**Overwrite protection.** Each installed skill has `.wink-skill.json`: `{"schema": 1, "name", "skillVersion", "cliVersion", "files": {"<relative path>": "<sha256>"}}`. **File hashes decide** every state (`current`, `outdated`, `modified`): `metadata.version` and `cliVersion` are informational (shown by `list`), so a dev build or a `go install @latest` build with an odd version string behaves the same. A manifest with a `schema` higher than the binary knows, or with none, is treated as unknown content and refused without `--force` (the message says to upgrade wink). A destination is:

- absent → written;
- present, manifest present, every file's hash equals the manifest and no extra file → *untouched*: overwritten when the bundled content differs, a no-op when identical;
- anything else (an edited or extra file, a missing manifest, a manifest of another skill) → refused with exit 2 naming the directory, nothing written, unless `--force`.

A refusal of one destination does not stop the others; the exit code is 2 if any was refused, and the result lists each destination with `written`, `unchanged` or `refused`. Writes go to a sibling temporary directory and are renamed into place, so an interrupted install leaves the old skill or none. A destination that is a symlink, or a file where a directory belongs, is refused even with `--force`. Files are `0644`, directories `0755`. `--force` replaces the directory but never touches a path outside the destination.

### Docs

README gets a short "Agent skills" section (what `wink skills install` does, scopes, the overwrite rule) and drops nothing else. CONTRIBUTING says how to edit a skill, how to rerun the generation of the exit-code table, and that examples in fenced `bash` blocks are checked. The Epic checklist and #29 get a comment saying which parts are done.

## Goals, non-goals, anti-goals

- Goals: `wink skills install` gives a customer's Claude Code or Codex a working `wink-cli` skill that matches the binary; a stale example or exit-code table cannot be merged.
- Non-goals (later parts of #29): the four domain skills; `references/mcp-migration.md` (needs #18); updating the wink-skills repo's skills (a different repo, needs #19); trigger evals; the nightly agent e2e (needs #24); the update notifier's "skills are older" line (#22); a Homebrew install hint (#28); mirroring (#19). No docs-site page (#23).
- Anti-goals: a skill that embeds the command catalog; overwriting something a customer edited without `--force`; any network call or login in `wink skills`; writing outside the destination directory; an example check that runs commands.

## Left to the builder

Package and helper names, the exact wording of the skill beyond the outline above and of the messages, the output field names of `wink skills` (consistent with `wink account list`), whether `CLAUDE_CONFIG_DIR` is honoured for the Claude user directory (verify against Claude Code's documentation; do it only if documented).

## Tests (public repo: fakes only, no real home directory)

- `skillkit`: frontmatter rules (each rule has a failing case), every bundled skill validates, manifest round trip, hashing, all install states (absent, untouched-outdated, identical, edited, extra file, no manifest, symlink, file in the way), `--force`, interrupted write leaves the old skill, `update` only touches installed skills.
- Destinations: each client × scope, the `~/.codex` marker, the git-root rule, the skipped-client rule and its exit 2, all under `t.TempDir()` with `HOME` redirected.
- Commands: `list`, `install`, `update`, `path` through `NewRootCommand`, JSON output, exit codes, no login needed with a broken config.
- Example check: the checker on good and bad fixtures; the real bundled skills pass; the exit-code block is current.
- Coverage of the new packages ≥ 80%; `go test ./...` in the existing CI picks all of it up.
