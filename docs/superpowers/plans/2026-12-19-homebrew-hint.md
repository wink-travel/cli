# Homebrew hint Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The `wink-cli` skill offers Homebrew first when `wink` is missing and `brew` is available.

**Architecture:** One bullet and one line in the existing install block of `skills/wink-cli/SKILL.md`, a version bump, and a test that pins them. No Go production code.

**Tech Stack:** Embedded Markdown skill, `internal/skillkit` tests.

**Spec:** `docs/superpowers/specs/2026-12-19-homebrew-hint-design.md`

## Global Constraints

- Branch `feat/29-homebrew-hint` off `master`; PR targets `master` and says "Part of #29". Do not run GoReleaser, publish or tag.
- `skills/wink-cli/SKILL.md` `metadata.version` goes from `"1.1.4"` to `"1.1.5"`.
- The command is exactly `brew install wink-travel/tap/wink-cli`; the upgrade is `brew update && brew upgrade wink-cli` (the README's wording). Offer it only when `brew` is on the PATH, and keep "do not install without asking".
- Do not claim Intel or Linux installs are verified. Do not change the README, the formula, the other options or the other skills.
- Commit format `type(scope): subject` with the `Co-Authored-By` trailer from the session attribution.
- Verify with `go test ./...`, `go vet ./...`, `gofmt -l internal skills`.

## Review Focus

- A machine without `brew`: the bullet must say "if `brew` is on the PATH", so the other options stay the default (test pins the phrase).
- The agent must still ask before installing (test pins the existing rule).
- The example check must not trip on the new `brew` lines in the `text` block.

---

### Task 1: the Homebrew bullet

**Files:**
- Modify: `skills/wink-cli/SKILL.md` (section 1, version)
- Modify: `internal/skillkit/bundled_test.go`

**Interfaces:**
- Consumes: `coreSkill(t *testing.T) Skill` and `fileOf(s Skill, path string) ([]byte, bool)` from `bundled_test.go`.
- Produces: nothing.

- [ ] **Step 1: Write the failing test** `TestCoreSkillOffersHomebrew` in `bundled_test.go`: `SKILL.md` of `coreSkill(t)` (check the `ok` of `fileOf`) contains `brew install wink-travel/tap/wink-cli`, `brew update && brew upgrade wink-cli`, `on the PATH` on the same line as `brew`, and `do not install without asking`; the Homebrew line comes before the `go install` line (compare `strings.Index`).

- [ ] **Step 2: Run** `go test ./internal/skillkit -run CoreSkillOffersHomebrew`. Expected: FAIL on the missing commands. The "ask first" check passes already.

- [ ] **Step 3: Implement in `SKILL.md` section 1:** a first bullet, "If `brew` is on the PATH (macOS and Linux), use Homebrew; it also installs tab completion. To upgrade later, run the second command below.", and add `brew install wink-travel/tap/wink-cli` and `brew update && brew upgrade wink-cli` to the existing `text` block, before `go install`. Set `version: "1.1.5"`.

- [ ] **Step 4: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`. Expected: all pass, no output from `gofmt`. This includes the example check and frontmatter validation over the changed skill.

- [ ] **Step 5: Commit**

```bash
git add skills/wink-cli/SKILL.md internal/skillkit/bundled_test.go docs/superpowers
git commit -m "feat(skills): offer Homebrew when wink is missing (#29)"
```
