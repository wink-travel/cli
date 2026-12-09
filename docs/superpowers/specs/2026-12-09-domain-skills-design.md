# Domain skills for the wink CLI (design)

Status: draft, awaiting approval. Part 2 of #29. Size: a project (six skills, one core-skill change, CI additions). Follows the approved part 1 design (`2026-12-09-agent-skills-design.md`); everything it decides (embedding, `wink skills`, overwrite protection, the example check, the exit-code block) is reused unchanged.

## Why

`wink-cli` (part 1) teaches an agent how to drive the CLI: authenticate, pick an account, discover commands, stay safe. It deliberately says nothing about **jobs**. A customer's agent asked to "change next month's rates" or "set up a webhook for new bookings" still has to find the right commands among ~600, and learn the order and the traps (what to read before an update, which commands ask first, which id goes where). Domain skills carry exactly that: job-shaped sequences and gotchas, loaded only when the request matches.

Audience: **customers' agents** (Claude Code, Codex) after a public release; the first and largest customer is the property manager, so the extranet jobs come first.

## Approaches

- **A. The four skills of the issue** (extranet, distribution, settings, analytics). Smallest, but `extranet` is 272 commands (29 destructive) covering five MCP toolsets: one skill would be too long to load and too vague to trigger on.
- **B. One skill per MCP toolset** (~15). Most faithful to MCP, but several would be nearly empty, descriptions would collide, and each is more text to keep true.
- **C. Job-shaped skills, split where the CLI is lopsided (chosen by the controller; the user delegated the choice).** Extranet is split by the job a person does; analytics is its own skill because its commands are scattered over three groups and not discoverable by browsing; studio, link-manager and social publishing is deferred (least certain audience).

Picked: C.

## Design

### The skills (part 2)

All live under `skills/<name>/`, prefixed `wink-cli-`, in the part 1 format (`SKILL.md` + `references/`), licence Apache-2.0, `metadata.version` "1.0.0".

| Skill | Job it triggers on | CLI areas it leans on (found at runtime, never listed in full) |
|---|---|---|
| `wink-cli-rates` | change prices, availability, rate plans, promotions | extranet: daily-rate, rate-plan, master-rate, inventory-usage, promotion, promotion-bundle |
| `wink-cli-property` | property content, rooms and other bookable or on-site inventory | extranet: property, guest-room, media, add-on, cancellation-policy, policy, restaurant, spa, activity, meeting-room, ... |
| `wink-cli-reservations` | handle bookings and guest reviews, calendar feeds | extranet: booking, review, calendar-sync, scheduler, test-booking |
| `wink-cli-distribution` | where inventory is sold: sales channels, affiliate and supplier relationships | extranet: sales-channel, sales-channel-membership, sales-channel-request, affiliate (`registration` onboards a new property from a lead: it does not fit and is left out) |
| `wink-cli-settings` | account administration: webhooks, managers, notifications, branding | settings, webhooks |
| `wink-cli-analytics` | booking and revenue reports, leaderboards, exports | studio analytics, user analytics, extranet analytics / booking show-overview / report |

(Which commands belong to which skill is the builder's call, read from `wink commands --group …` at write time. The table is the scope, not a command list.)

### What a domain skill contains

- Frontmatter whose `description` is written as the **customer's request** ("Use when the user wants to change room rates, availability or promotions on a Wink property…"), with an explicit "not for…" pointer to the neighbouring skill, so triggers do not overlap.
- A short **precondition** line: the `wink-cli` skill applies first (auth, account, discovery, safety); this skill does not repeat it.
- **3 to 5 jobs**, each a numbered sequence of real commands (read first, then `--dry-run`, then the change), with the traps that the commands do not make obvious: which `--if-match` version to read first, which commands ask before running, required body fields that have no option, pagination, ids that are not interchangeable.
- A **safety** paragraph naming the destructive commands of that area (found with `wink commands --group <g> --json | jq '.[] | select(.destructive)'`; the skill states how to list them, not the list).
- `references/`: one file of worked examples at most; no command catalog.
- Length: `SKILL.md` ≤ ~100 lines.

### The core skill

`wink-cli` gains one short section, "Jobs", that names the domain skills and when to load each (one line each), bumps to 1.1.0. Nothing else in it changes.

### CI additions (extend, do not rebuild)

All use the part 1 machinery:

- Every domain skill is bundled automatically (`skills.FS` embeds the directory; `go:embed all:wink-cli` becomes `all:wink-*` or per-skill patterns, whichever keeps `wink-cli` working).
- The example check already walks every bundled `*.md`: all examples must resolve.
- New test: each domain skill's `description` is non-empty, ≤ 1024 chars, and its first sentence starts "Use when"; names start `wink-cli-`; the body links the core skill (precondition line) and mentions `--dry-run`.
- New test: the bundled set is exactly `wink-cli` + the six above (a new skill is added to the list on purpose, as with `coreCommands`).
- Not in this part: trigger evals and the agent e2e (part 3).

### Verification of the content

An implementer writes each skill against a **built binary**: every command is found with `wink commands --search`/`--group`, its shape read with `wink schema`, and any example that changes data is run with `--dry-run` (works logged out, shows the request, sends nothing). Nothing is run against production or a real account. The skill states only what was seen.

## Calls made after the builder check (controller's, marked for review)

- **Example validity.** No new automation in this part. The part 1 check proves commands and flags exist; a required body that has no options is shown as a `--data @file.json` example plus a `json`-tagged block (not checked) describing the shape the builder read with `wink schema`. Each example that changes data is run once by hand with `--dry-run` on the built binary, and the report says so. A repeatable dry-run smoke test is a possible later part.
- **The binary wins over the scope table.** If an area named above does not exist or does not fit the job, narrow the skill (or fold it into its neighbour) and amend the table in this document in the same PR. `wink-cli-analytics` is a real skill: `studio analytics`, `user analytics` and `extranet analytics`/`booking show-overview` exist today.
- **Existing tests.** Tests that assume one bundled skill (`TestBundledReadsTheEmbeddedSkills`, the `skills list/update/path` tests, the `selectSkills` error text) are updated mechanically. `wink skills install` with no names installs all seven (part 1 behaviour); there is no opt-in tier.
- **Domain-skill rules live in a separate validator** (`skillkit.ValidateDomainSkill(Skill) []error`), applied to every bundled skill except `wink-cli`. Literal readings: the description's first sentence starts "Use when"; the body names the core skill (the text `wink-cli` appears, in the precondition line); `--dry-run` appears at least once.
- **Versions.** Hashes decide install state; `metadata.version` is informational except for the part 1 guard that refuses to overwrite an install of a *newer* version. So any content change bumps the skill's `metadata.version` (CONTRIBUTING already says so). `wink-cli` 1.0.x to 1.1.0 refreshes untouched installs normally.
- **Length and overlap.** `wink-cli` stays ≤ ~150 lines after the "Jobs" section. Overlap between descriptions is checked by reading them against the table in this PR; machine checks are the trigger evals of part 3.

## Goals, non-goals, anti-goals

- Goals: an agent given one customer request loads the right skill and follows a correct, safe sequence; the six skills install with `wink skills install` and pass every existing check.
- Non-goals (later parts of #29): studio, link-manager and social publishing skill; trigger evals; nightly agent e2e; `references/mcp-migration.md` (#18); the wink-skills repo updates (#19); the update-notifier line (#22).
- Anti-goals: a command catalog in any skill; advice that changes data without a read-first and `--dry-run` step; a skill that restates the core skill; descriptions that fire on each other's jobs; anything written without checking it against the binary.

## Left to the builder

The exact command set and job list of each skill (from the binary), the wording, which two or three worked examples each reference file holds, the exact embed pattern, and whether the "Jobs" section sits before or after "Discovery" in the core skill.

## Tests (public repo: fakes only)

- Unit: the new description/name/body checks (each rule has a failing case on a fixture), the bundled-set test.
- The part 1 example check and frontmatter validation run over all seven skills (no new code).
- `make lint` and `make cover` stay green.
