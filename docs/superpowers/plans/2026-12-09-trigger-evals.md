# Trigger evals Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task.

**Goal:** Deterministic CI trigger evals over the seven bundled skill descriptions.

**Architecture:** A pure scorer in `internal/skillkit` over description text; labelled fixtures in `skills/evals/`; table tests that assert winners and margins.

**Tech Stack:** Go (stdlib only), existing `skillkit.Skill` / `skills.FS`.

**Spec:** docs/superpowers/specs/2026-12-09-trigger-evals-design.md

## Global Constraints
- No new dependencies; stdlib only. No network, no model.
- Fixtures live in `skills/evals/<skill>.json`; they must not be embedded (the embed pattern `all:wink-*` must not match them) nor installed.
- Fixture prompts never contain a description's quoted example phrase verbatim.
- Do not edit any skill's SKILL.md description to make a fixture pass without saying so in the report; if a fixture exposes a real overlap, report it as a finding (and fix the description only if the fix is obvious and keeps the validator and example check green; bump that skill's metadata.version if its content changes).
- Conventional commits with trailer "Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>". TDD. Files < 400 lines.
- `go test -count=1 ./...`, `make lint` and `make cover` (>= 80%) pass.

## Review Focus
- A prompt with no overlap at all must not crash or "win" (all-zero scores = no winner).
- A description without a "Not for" sentence (the core skill) must score with no negative terms.
- Punctuation, case and plural forms in prompts ("Cancel", "bookings.").
- A fixture file for an unknown skill, or a missing one, must fail the test with a clear message.
- Ties must be reported as ambiguous, not resolved by order.

---

### Task 1: The scorer

**Files:**
- Create: `internal/skillkit/trigger.go`, `internal/skillkit/trigger_test.go`

**Interfaces:**
- Produces: `type Result struct { Skill string; Score float64 }`; `func Score(prompt string, skills []Skill) []Result` (sorted by Score descending, then name; all skills present); `func Winner(rs []Result, margin float64) (name string, ok bool)` (ok only when the top score is > 0 and leads the runner-up by at least margin); exported constant `TriggerMargin`.
- Consumes: `Skill` and `ParseFrontmatter` already in the package (read how `ValidateDomainSkill` in domain.go gets the description and splits sentences; reuse, do not duplicate).

- [ ] **Step 1: Write failing tests** in trigger_test.go using small synthetic skills built in the test (not the real bundle): a skill whose description matches the prompt wins; a "Not for" term demotes a skill; a prompt with no overlap gives ok=false; a tie gives ok=false; case and punctuation do not matter ("Cancel this booking." vs "cancel this booking"); a description without "Not for" scores without negative terms; plural/singular ("bookings"/"booking") match.
- [ ] **Step 2: Run, confirm FAIL** (`go test ./internal/skillkit -run Trigger`).
- [ ] **Step 3: Implement** `Score`/`Winner`: tokenize lowercase, drop stop words, simple plural folding; positive terms from the "Use when" half (quoted phrases weighted higher than loose words, "Covers ..." words included), negative terms from the "Not for" half; score = positive overlap weight minus negative overlap weight. Constants for weights and `TriggerMargin`.
- [ ] **Step 4: Run, confirm PASS**, then `make lint`.
- [ ] **Step 5: Commit** "feat(skills): add a deterministic trigger scorer (#29)".

### Task 2: Fixtures, eval test and docs

**Files:**
- Create: `skills/evals/<name>.json` for each of the seven bundled skills; `internal/skillkit/trigger_eval_test.go`
- Modify: `CONTRIBUTING.md` (Skills section)

**Interfaces:**
- Consumes: `Score`, `Winner`, `TriggerMargin` from Task 1; the bundled skills via the existing bundled-skills reader in `bundled.go`.

- [ ] **Step 1: Write the eval test first** (`TestTriggerEvals`): load every `../../skills/evals/*.json` from disk (fail with a clear message for a fixture whose skill is not bundled, and for a bundled skill with no fixture file); assert the five rules in the spec; add `TestFixturesAreNotEmbedded` (no path under skills.FS contains "evals") and a test that no fixture prompt contains a quoted example phrase from any description verbatim.
- [ ] **Step 2: Run, confirm FAIL** (no fixtures yet).
- [ ] **Step 3: Write fixtures**: per skill >= 5 positive prompts in a user's own words (varied: questions, imperatives, with and without the product name), >= 2 near-miss prompts that belong to a sibling (expect = that sibling), 2-3 negatives; for `wink-cli` itself generic Wink prompts. Tune scorer constants only inside Task 1's constants if the fixtures expose a scorer defect (say so in the report); if two real descriptions overlap, report it as a finding.
- [ ] **Step 4: Run, confirm PASS**; `go test -count=1 ./...`, `make lint`, `make cover`.
- [ ] **Step 5: CONTRIBUTING**: a short paragraph: new or edited descriptions need fixtures in `skills/evals/`, how to run (`go test ./internal/skillkit -run Trigger`), and what the eval does not prove (real model behaviour).
- [ ] **Step 6: Commit** "feat(skills): add deterministic trigger evals for the bundled skills (#29)".
