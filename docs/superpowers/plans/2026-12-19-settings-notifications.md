# Notifications in the settings skill Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `wink-cli-settings` teaches an agent to read and clear notifications, for an account and for the signed-in user.

**Architecture:** Markdown and JSON only. The description gains a trigger clause (Task 1, driven by trigger fixtures); the body gains a compact Job 4 and a worked example (Task 2, pinned by a content test and the example check). No Go production code.

**Tech Stack:** Embedded Markdown skills, `internal/skillkit` validators, JSON trigger fixtures.

**Spec:** `docs/superpowers/specs/2026-12-19-settings-notifications-design.md`

## Global Constraints

- Branch `feat/29-settings-notifications` off `master`; PR targets `master`, says "Part of #29". Do not run GoReleaser, publish or tag.
- `skills/wink-cli-settings/SKILL.md`: at most 130 lines (`maxDomainLines`, now 122), description at most 1024 characters (811 now), `metadata.version` "1.0.3" to "1.0.4". Do not change the validator.
- Tighten existing prose only to make room, without changing what it says or dropping a command, a flag or a warning.
- The commands exist: `settings notification` (`list`, `show <message>`, `show-unread-message-count`, `remove <message>`, account in force, needs one selected) and `user notification` (`list-all-notifications`, `show <message>`, `show-unread-message-count`, `remove <message>`; it refuses `--account`, exit 2: "this operation takes no account"). Both `remove` are destructive. Answer items carry `id`, `name`, `body`, `ctaUrl`, `createdDate`, `lastUpdate`, `managingEntityIdentifier`, `markedAsRemoved`. No command marks a notification as read.
- No README-planned features, no hardcoded secrets. Commit format `type(scope): subject` with the `Co-Authored-By` trailer from the session attribution.
- Verify with `go test ./...`, `go vet ./...`, `gofmt -l internal skills`.

## Review Focus

- A prompt that means the user's own inbox and one that means the account's both route to `wink-cli-settings` (Task 1 fixtures).
- "turn on desktop notifications in my browser" does not route to it (Task 1 negative).
- Removing: the skill says preview, ask, and never bulk-remove without the user naming which (Task 2 content test pins `--dry-run` on `remove`).
- Using `--account` with `user notification` is refused: the skill must not suggest it (Task 2 content test).
- The file stays within 130 lines and the existing jobs keep every command (domain validation and example check).

---

### Task 1: trigger clause, fixtures, version

**Files:**
- Modify: `skills/evals/wink-cli-settings.json`
- Modify: `skills/wink-cli-settings/SKILL.md` (frontmatter only)
- Test: `internal/skillkit/trigger_eval_test.go` (existing `TestTriggerEvals`, no edit)

**Interfaces:**
- Consumes: the fixture format `{"skill", "positive": [string], "nearMiss": [{"prompt","expect"}], "negative": [string]}`.
- Produces: a description that routes notification prompts to `wink-cli-settings`.

- [ ] **Step 1: Write the failing fixtures.** Append to `positive`: "show me the notifications on my account", "how many unread notifications are waiting for me", "delete the old notifications in my inbox". Append to `negative`: "turn on desktop notifications in my browser". Prompts must paraphrase, not quote, the description (`TestTriggerFixturePromptsDoNotQuoteDescriptions`).

- [ ] **Step 2: Run** `go test ./internal/skillkit -run Trigger`. Expected: FAIL, the new positives do not route to `wink-cli-settings`; the negative and the old fixtures pass.

- [ ] **Step 3: Implement** in the frontmatter: add to `description` one clause with two or three quoted "Use when" phrases about checking or clearing the notifications of an account or of the signed-in user, and name the covered groups (`settings notification`, `user notification`). Stay at or under 1024 characters. Set `version: "1.0.4"`. Tune the wording, not the fixtures, until the test passes.

- [ ] **Step 4: Run** `go test ./internal/skillkit`. Expected: PASS (trigger evals, domain validation, frontmatter).

- [ ] **Step 5: Commit**

```bash
git add skills/evals/wink-cli-settings.json skills/wink-cli-settings/SKILL.md docs/superpowers
git commit -m "feat(skills): route notification requests to the settings skill (#29)"
```

### Task 2: Job 4 and a worked example

**Files:**
- Modify: `skills/wink-cli-settings/SKILL.md` (body: Job 4, and tightening)
- Modify: `skills/wink-cli-settings/references/worked-examples.md` (a fourth example)
- Modify: `internal/skillkit/bundled_test.go`

**Interfaces:**
- Consumes: `coreSkill(t)` and `fileOf(s Skill, path string) ([]byte, bool)` (helpers in `bundled_test.go`; `coreSkill` returns the `wink-cli` skill only, so add `skillNamed(t *testing.T, name string) Skill` beside them and have `coreSkill` call it).
- Produces: nothing for later tasks.

- [ ] **Step 1: Write the failing test** `TestSettingsSkillCoversNotifications` in `bundled_test.go`: from `skillNamed(t, "wink-cli-settings")`, `SKILL.md` contains `wink settings notification list`, `wink user notification list-all-notifications`, `notification remove`, and `--dry-run`; it has a line with `remove` and `--dry-run`; it does not contain `user notification` on a line with `--account`; its line count is at most 130; `references/worked-examples.md` contains `## 4.`.

- [ ] **Step 2: Run** `go test ./internal/skillkit -run SettingsSkillCoversNotifications`. Expected: FAIL on the missing commands.

- [ ] **Step 3: Implement Job 4 in `SKILL.md`,** before "## Safety": one paragraph (account vs own inbox and that `user notification` takes no account; the item fields; unread count only counts and nothing marks as read; `remove` is destructive and permanent: preview, ask, never remove in bulk unless the user names which) and one fenced bash block with `wink settings notification list --jq '.[] | select(.markedAsRemoved | not) | {id, name, createdDate}'`, `wink user notification show-unread-message-count` and `wink settings notification remove <message> --dry-run`. Tighten existing prose to stay at 130 lines. Add example 4 to `worked-examples.md` in the style of the others: list, show one, preview the `remove`, confirm `destructive` is `true`, then send only after approval.

- [ ] **Step 4: Run** `go test ./...`, `go vet ./...`, `gofmt -l internal skills`. Expected: all pass, no output from `gofmt`. This includes `TestBundledSkillExamplesResolve` over every fenced command and domain validation (line cap).

- [ ] **Step 5: Commit**

```bash
git add skills/wink-cli-settings internal/skillkit/bundled_test.go
git commit -m "feat(skills): teach the settings skill to read and clear notifications (#29)"
```
