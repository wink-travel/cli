# MCP migration reference Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship the generated MCP-tool-to-command table inside the `wink-cli` skill as `references/mcp-migration.md`.

**Architecture:** `genctl` already builds the table bytes once for `docs/mcp-migration.md`. It writes the same bytes to a second path under `skills/wink-cli/references/`, which `go:embed all:wink-*` picks up. `SKILL.md` gets one pointer line and a version bump.

**Tech Stack:** Go, `make generate`, embedded Markdown skills.

**Spec:** `docs/superpowers/specs/2026-12-19-mcp-migration-reference-design.md`

## Global Constraints

- Branch `feat/29-mcp-migration-reference` off `master`; PRs target `master`. Do not run GoReleaser, publish or tag.
- `skills/wink-cli/SKILL.md` `metadata.version` goes from `"1.1.3"` to `"1.1.4"`.
- The table content, `unmapped.yaml` and the domain skills do not change. No Homebrew wording (item 4).
- `docs/mcp-migration.md` stays and stays byte-identical to the skill copy.
- Commit format `type(scope): subject`, with the `Co-Authored-By` trailer from the session attribution.
- Verify with `go test ./...`, `golangci-lint run`, `make generate` leaving no diff.

## Review Focus

- Generation refused (a tool both mapped and unmapped): neither the Go table nor either document is written. Task 1 test.
- `-skill-ref` pointing at a directory: exit 1 with "directory", like `-docs`. Task 1 test.
- The two documents differ after a hand edit of one: a test fails. Task 2 test.
- `SKILL.md` links to a reference that is not bundled: a test fails. Task 2 test.
- The example check trips over table rows: it must not, since it reads fenced blocks only. Task 2 runs it.

---

### Task 1: genctl writes the skill copy

**Files:**
- Modify: `internal/generate/genctl/main.go` (flag, write)
- Modify: `internal/generate/genctl/main_test.go`
- Modify: `Makefile:55` (comment only)
- Create (generated): `skills/wink-cli/references/mcp-migration.md`

**Interfaces:**
- Consumes: `migration(specDir string) ([]byte, error)` in `main.go`.
- Produces: flag `-skill-ref` (default `skills/wink-cli/references/mcp-migration.md`); the file it names holds exactly the bytes written to `-docs`.

- [ ] **Step 1: Write the failing tests** in `main_test.go`. Every existing `run([]string{... "-docs", ...})` call also passes `"-skill-ref", filepath.Join(t.TempDir(), "ref.md")` (the new default path does not exist from the test's directory). Add:
  - `TestRunWritesTheSameDocumentTwice`: run with `-docs` and `-skill-ref` in temp dirs, expect exit 0, read both files, assert `bytes.Equal` and non-empty.
  - In `TestRun`'s table, a case with `-skill-ref` set to `t.TempDir()` expecting `failed` and stderr containing `"directory"`.
  - In `TestRunWritesNothingWhenTheDocumentIsRefused`, also assert the `-skill-ref` path does not exist afterwards (`errors.Is(err, fs.ErrNotExist)`).

- [ ] **Step 2: Run** `go test ./internal/generate/genctl`. Expected: FAIL, `flag provided but not defined: -skill-ref`.

- [ ] **Step 3: Implement** in `run`: `skillRef := flags.String("skill-ref", "skills/wink-cli/references/mcp-migration.md", "the same table, shipped inside the wink-cli skill")`; after the `-docs` write, `os.WriteFile(*skillRef, doc, 0o644)` under the same `//nolint:gosec` note and the same `err == nil` chain. Extend the comment on `Makefile:55` to name the second file.

- [ ] **Step 4: Run** `go test ./internal/generate/genctl`. Expected: PASS.

- [ ] **Step 5: Generate:** `make generate`, then `cmp docs/mcp-migration.md skills/wink-cli/references/mcp-migration.md`. Expected: no output from `cmp`, and `git status` shows only the new file besides the code changes.

- [ ] **Step 6: Commit**

```bash
git add internal/generate/genctl Makefile skills/wink-cli/references/mcp-migration.md docs/superpowers
git commit -m "feat(skills): generate the MCP migration table into the wink-cli skill (#29)"
```

### Task 2: the skill points to it, and tests pin both

**Files:**
- Modify: `skills/wink-cli/SKILL.md` (version, one line in section 4)
- Modify: `internal/skillkit/bundled_test.go`

**Interfaces:**
- Consumes: `Bundled(skills.FS) ([]Skill, error)`, `Skill.Files[].Path/.Data`.
- Produces: nothing for later tasks.

- [ ] **Step 1: Write the failing tests** in `bundled_test.go`:
  - `TestCoreSkillBundlesTheMigrationReference`: the `wink-cli` files include `references/mcp-migration.md`, and `SKILL.md` contains the text `references/mcp-migration.md` and `--mcp-tool`.
  - `TestMigrationReferenceMatchesTheDocument`: the bundled file's `Data` equals `os.ReadFile("../../docs/mcp-migration.md")`. Failure message says to run `make generate`.

- [ ] **Step 2: Run** `go test ./internal/skillkit -run Migration`. Expected: the first fails on the missing pointer (the file exists from Task 1), the second passes.

- [ ] **Step 3: Edit `SKILL.md`:** version `"1.1.4"`; in section 4 ("Discover, then run") add one line: coming from the Wink MCP tools, [references/mcp-migration.md](references/mcp-migration.md) maps every tool to its command, and `wink commands --mcp-tool <name>` prints one with an example. The file stays under any existing size test.

- [ ] **Step 4: Run** `go test ./...` and `golangci-lint run`. Expected: PASS, no findings. This includes the example check and frontmatter validation over the new file.

- [ ] **Step 5: Commit**

```bash
git add skills/wink-cli/SKILL.md internal/skillkit/bundled_test.go
git commit -m "feat(skills): point wink-cli at the MCP migration reference (#29)"
```
