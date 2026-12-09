# Domain skills for the wink CLI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship six job-shaped domain skills (`wink-cli-rates`, `-property`, `-reservations`, `-distribution`, `-settings`, `-analytics`), a "Jobs" section in `wink-cli`, and the checks that keep them valid.

**Architecture:** Skills are Markdown under `skills/<name>/`, embedded and installed by the part 1 machinery unchanged. New code is one validator (`skillkit.ValidateDomainSkill`), an embed-pattern change, and test updates for "more than one bundled skill". The work is content: each skill is written against a built binary.

**Tech Stack:** Go 1.26, existing `internal/skillkit`, `internal/cmd`, `skills/`.

**Spec:** `docs/superpowers/specs/2026-12-09-domain-skills-design.md` (approved); builds on `2026-12-09-agent-skills-design.md`.

## Global Constraints

- No new dependency; no network; nothing is run against production or a real account. Data-changing examples are only ever run with `--dry-run` (works logged out) on a binary built with `make build` (`bin/wink`).
- Skill names `wink-cli-<area>`; frontmatter per part 1: `name` = folder, `license: Apache-2.0`, `compatibility` ≤ 500 chars, `metadata.version: "1.0.0"` for new skills, `description` ≤ 1024 chars, only allowed keys.
- No command catalog in any skill. The skill names an area and teaches the agent to find commands with `wink commands --group <g>`, `wink commands --search`, `wink schema <command>` (so the example check keeps working as specs change).
- Content change to any skill bumps its `metadata.version` (patch/minor). Skill text is English.
- Commits: `<type>(scope): lowercase imperative (#29)`, ending with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. TDD where there is code; `make lint` clean; `make cover` ≥ 80%; never hand-edit `internal/cmd/generated/`.

### Domain skill template (applies to Tasks 2–7)

Each `skills/wink-cli-<area>/SKILL.md` has, in order:
1. Frontmatter. `description`: first sentence starts "Use when" and states the customer's request in their words; must contain a sentence starting "Not for" that names the neighbouring skill(s) by name for the jobs that look similar.
2. One precondition line: the `wink-cli` skill applies first (auth, account, discovery, safety); do not repeat its content.
3. **3 to 5 jobs**, each a numbered sequence of real commands: read the current state first, `--dry-run` the change, then run it. Include the traps the commands do not make obvious (which `--if-match` version to read first, which commands ask before running, a required body with no options given as `--data @file.json` plus a `json`-tagged shape block, pagination, ids that are not interchangeable, what the account scope does).
4. **Safety:** how to list this area's destructive commands (`wink commands --group <g> --json | jq '.[] | select(.destructive)'`), and to restate what will change and on which account before running.
5. At most one `references/worked-examples.md` (2–3 complete flows). `SKILL.md` ≤ 130 lines.
Verification (the implementer's job, stated in the report): every command was found with `wink commands`/`--help`, its shape read with `wink schema`, every data-changing example was run once with `--dry-run` on `bin/wink` (paste the dry-run output in the report), and no claim was written that was not seen. If an area named in a task does not exist or does not fit the job, narrow the skill and amend the scope table in the design doc in the same commit.

## Review Focus

1. A data-changing example with no read step or no `--dry-run` step before it (Tasks 2–7: the reviewer reads every job; the validator in Task 1 only pins that `--dry-run` appears).
2. A description that also fires on a neighbouring skill's job (Task 1 validator requires a "Not for" sentence; the reviewer reads each description against the scope table).
3. An example whose command exists but does not do what the skill says (wrong id, wrong group) — pinned by pasted `--dry-run` output and `wink schema` in each report.
4. `wink skills install` with no names now writes seven skills per destination: one refused skill must not block the others, and the part 1 tests must still hold (Task 1 pins the part 1 tests to the core skill; Task 8 adds a test that installs all seven).
5. A domain skill restating auth or safety text from `wink-cli` (drift risk): the reviewer checks each precondition line points there instead.

---

### Task 0: Branch

- [ ] **Step 1:** `git switch -c feat/domain-skills` from an up-to-date `master`; commit the design doc and this plan: `docs(skills): design and plan for the domain skills (#29)`.

### Task 1: Infrastructure for more than one skill

**Files:** Modify `skills/embed.go`; create `internal/skillkit/domain.go`, `internal/skillkit/domain_test.go`; modify `internal/skillkit/bundled_test.go`, `internal/cmd/skills_test.go` (the `invokeSkills` helper and tests that count skills or rows), `internal/cmd/skills_list_test.go`, `internal/cmd/skills_update_test.go`.

**Interfaces:**
- Produces: embed pattern `//go:embed all:wink-*` (`skills.FS` unchanged in type); `func ValidateDomainSkill(s Skill) []error` (skips nothing itself: the caller skips `wink-cli`); a test helper in `internal/cmd` `onlyCoreSkill(t *testing.T)` that swaps the `bundledSkills` seam for the real `wink-cli` skill alone and restores it with `t.Cleanup`, called by `invokeSkills`.
- Rules in `ValidateDomainSkill` (one error per broken rule, text names the rule): name starts `wink-cli-`; description first sentence starts `Use when`; description contains a sentence starting `Not for`; `SKILL.md` body contains `wink-cli` (outside the frontmatter); contains `--dry-run`; `SKILL.md` is at most 130 lines.

- [ ] **Step 1: Failing tests.** `TestValidateDomainSkill` (table, each rule broken alone gives exactly one error naming it; a valid fixture gives none). Change `TestBundledReadsTheEmbeddedSkills` to assert `wink-cli` is among the skills (not `len == 1`). Make `invokeSkills` call `onlyCoreSkill(t)`; add a test in `skills_test.go` that, with `bundledSkills` swapped for two fake skills, `install` with no names writes both and `install one` writes one (pins "no names = all").
- [ ] **Step 2:** `go test ./internal/skillkit ./internal/cmd -run 'Domain|Bundled|Skills'` → FAIL (undefined / count mismatch).
- [ ] **Step 3:** Implement `ValidateDomainSkill` in `domain.go`; change the embed pattern; add `onlyCoreSkill`. Add `TestBundledDomainSkillsFollowTheRules` in `internal/skillkit` that runs the validator over every bundled skill except `wink-cli` (passes vacuously now).
- [ ] **Step 4:** `go test ./...` → PASS; `make lint` clean.
- [ ] **Step 5:** commit `feat(skills): support more than one bundled skill and validate domain skills (#29)`.

### Tasks 2–7: the six skills

Each task is one commit `feat(skills): add wink-cli-<area> (#29)` and follows the template above. After writing, run `go test ./...` (the example check, frontmatter validation and the domain validator then cover the new skill) and `make lint`. Report in `task-N-report.md`: the commands found, the `wink schema` facts relied on, and the pasted `--dry-run` output per data-changing example.

### Task 2: `wink-cli-rates`

**Files:** Create `skills/wink-cli-rates/SKILL.md`, `skills/wink-cli-rates/references/worked-examples.md`.
**Scope:** prices, availability, rate plans, promotions: `extranet` daily-rate, rate-plan, master-rate, inventory-usage, promotion, promotion-bundle. Not for: property content or rooms (`wink-cli-property`), reservations (`wink-cli-reservations`), webhooks or account admin (`wink-cli-settings`).
**Candidate jobs (confirm against the binary):** read a rate grid for a date range; change rates or availability for a range; create or change a rate plan; add a promotion. Traps to look for: `--if-match`, bulk body shape via `--data`, date formats, which commands ask first.
- [ ] Steps: write per template; verify per template; run tests; commit.

### Task 3: `wink-cli-property`

**Files:** Create `skills/wink-cli-property/SKILL.md`, `.../references/worked-examples.md`.
**Scope:** property profile and content, rooms and other inventory (guest-room, media, add-on, cancellation-policy, policy, restaurant, spa, activity, meeting-room, attraction, place, welcome-text, announcement, recognition, lifestyle, general-manager). Not for: rates (`wink-cli-rates`), bookings (`wink-cli-reservations`).
**Candidate jobs:** read and update the property profile; add or change a room type; upload media (`--file`); set a cancellation policy; add an add-on.
- [ ] Steps as Task 2.

### Task 4: `wink-cli-reservations`

**Files:** Create `skills/wink-cli-reservations/SKILL.md`, `.../references/worked-examples.md`.
**Scope:** `extranet` booking, review, calendar-sync, scheduler, test-booking (and `extranet booking show-overview`'s sibling reads). Not for: analytics and reports (`wink-cli-analytics`), rates (`wink-cli-rates`).
**Candidate jobs:** list and look at bookings; handle a booking's lifecycle step (confirm/cancel: note which ask first); respond to a guest review; set up a calendar feed; make a test booking.
- [ ] Steps as Task 2.

### Task 5: `wink-cli-settings`

**Files:** Create `skills/wink-cli-settings/SKILL.md`, `.../references/worked-examples.md`.
**Scope:** `settings` (profile and branding, managers and grants, customization, notification preferences) and `webhooks`. Not for: property content (`wink-cli-property`), analytics (`wink-cli-analytics`). The webhooks job is the flagship: create, send a test event, read deliveries, redeliver (check the real command names).
**Candidate jobs:** webhook lifecycle; invite or remove a manager (`settings manager …`, destructive ones named); notification preferences; read and change account branding. Note the three commands that never use the selected account (README, "Resource commands").
- [ ] Steps as Task 2.

### Task 6: `wink-cli-distribution`

**Files:** Create `skills/wink-cli-distribution/SKILL.md`, `.../references/worked-examples.md`.
**Scope:** `extranet` sales-channel, sales-channel-membership, sales-channel-request, affiliate, registration. Not for: rates (`wink-cli-rates`), analytics (`wink-cli-analytics`). Studio, link-manager and social publishing are out of scope (deferred): say so in the skill's description only if an agent could mistake them for this area.
**Candidate jobs:** see which channels and affiliates sell the property; handle a request to join a channel; change a channel's rate modifier; register or deregister an affiliate relationship.
- [ ] Steps as Task 2.

### Task 7: `wink-cli-analytics`

**Files:** Create `skills/wink-cli-analytics/SKILL.md`, `.../references/worked-examples.md`.
**Scope:** the scattered analytics commands: `studio analytics …`, `user analytics …`, `extranet analytics`, `extranet booking show-overview`, `extranet report`. The skill's first job is *finding* them (`wink commands --search "analytics"`, then `--group`) since they are not in one group. Not for: handling individual bookings (`wink-cli-reservations`).
**Candidate jobs:** booking overview for a period; leaderboards; export to CSV or table with `--jq`/`--template`/`-o table --columns`; compare sources. All read-only: the safety paragraph says so and that no `--yes` is ever needed here.
- [ ] Steps as Task 2.

### Task 8: Core skill, set test, docs, smoke

**Files:** Modify `skills/wink-cli/SKILL.md` (add "Jobs"; bump to `1.1.0`; ≤ ~150 lines; re-run `go test ./internal/cmd -run ExitCodeBlock -update` only if the exit-code block moved), `internal/skillkit/bundled_test.go` (or `domain_test.go`), `README.md` ("Agent skills": list the seven), `CONTRIBUTING.md` ("Skills": one line on domain skills and the template rules).

- [ ] **Step 1: Failing test** `TestBundledSetIsExactlyTheSevenSkills`: names equal `[wink-cli wink-cli-analytics wink-cli-distribution wink-cli-property wink-cli-rates wink-cli-reservations wink-cli-settings]`; fails if one is missing or an unlisted one appears. Add `TestInstallAllSevenIntoOneDestination` in `internal/cmd` with the real bundle (does not call `onlyCoreSkill`): one `install --client claude` writes seven rows and seven manifests; an edited `wink-cli-rates` is refused (exit 2) while the other six are written or unchanged.
- [ ] **Step 2:** run → the set test PASSES only if Tasks 2–7 landed; the install test PASSES; verify the core skill "Jobs" section names each of the six with one line "load X when …", each name appearing.
- [ ] **Step 3:** write the "Jobs" section; update README and CONTRIBUTING.
- [ ] **Step 4:** `make lint`, `make cover`, `go test -count=1 ./...`; manual smoke with a throwaway `HOME`: `bin/wink skills install`, `bin/wink skills list` shows seven, edit one file, `bin/wink skills update` refuses only that one (exit 2).
- [ ] **Step 5:** commit `feat(skills): list the domain skills in wink-cli and pin the bundled set (#29)`. Then push `-u`; do not open the PR (ask the user).
