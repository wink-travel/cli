# The studio skill for the wink CLI (design)

Status: proposed. Item 1 of #29, first of two skills (the second, `wink-cli-publish`, gets its own design). Size: a project (one skill, one core-skill change, small edits to two neighbours, tests and fixtures).

## Intent and why

Affiliates (travel agencies, creators, any company that sells other people's properties) use the Studio side of the platform: find suppliers, ask to connect, build a shareable link for a supplier, group suppliers in curated lists. The CLI has 43 such commands (`studio` without `studio analytics`) and no skill teaches them. An agent asked "find me hotels in Lisbon I can sell and send them a connection request" or "make a link for this hotel" has to find the commands among about 600, learn the order, and learn the traps: a search that needs an itinerary, a request that has a 90-day cool-off, a list that only some commands may change.

The audience is the affiliate (the user's answer), the opposite side from `wink-cli-distribution`, which serves the property that sells.

## Goals, non-goals, anti-goals

- **Goals:** a `wink-cli-studio` skill, job-shaped like the six existing domain skills, that routes affiliate requests to the right commands and carries what the commands do not make obvious. It passes the domain-skill validation, the example check and the trigger evals, and the bundled set grows from seven to eight.
- **Non-goals:** WinkLinks entries, shortened URLs, tags and social posts (`wink-cli-publish`, next); `studio analytics` (stays in `wink-cli-analytics`); new commands; changes to the validator or the 130-line cap.
- **Anti-goals:** a skill that lists commands (the core skill's loop finds them); overlap with `wink-cli-distribution` so that a prompt routes to the wrong skill; claiming behaviour the help does not state.

## Approaches

- **A. One skill for studio, link-manager and social** (about 75 commands). Rejected: it cannot fit 130 lines or a 1024-character description that routes well.
- **B. Two skills split by the affiliate's journey (chosen by the user).** `wink-cli-studio` is "find and sell"; `wink-cli-publish` is "publish and promote". Each is job-shaped and has a clear "Not for" line.
- **C. Three skills, one per command group.** Rejected: it follows the command tree, not the jobs, and the pieces would compete for prompts such as "share my link".

## Constraints

- Domain-skill rules (`internal/skillkit/domain.go`): name starts with `wink-cli-`; description starts with "Use when" and has a "Not for" sentence, at most 1024 characters; the first paragraph after the heading mentions `wink-cli`; the body mentions `--dry-run`; at most 130 lines.
- Skill format and licence as the others (`SKILL.md` plus `references/worked-examples.md`, Apache-2.0, `metadata.version` "1.0.0"). Every fenced `wink` example must resolve to a real command (the example check).
- Nothing the README marks as planned is documented as available. The skill does not point to `wink-cli-publish` by name until it exists.

## Design

### The skill

`skills/wink-cli-studio/SKILL.md`. Every command acts on the account in force, which is the affiliate company.

| Job | Commands it leans on (found at runtime, not listed in full) |
|---|---|
| 1. Find suppliers or properties to sell | `studio available-supplier` (search, show, list-latest-suppliers, unique cities and countries), `studio property-search` |
| 2. Ask a supplier to connect, and follow the request | `studio connect-with-supplier`, `studio sales-channel` |
| 3. Make a shareable link for a supplier | `studio link-transactional` |
| 4. Group suppliers in a curated list | `studio transactional-list`, `studio catalog` |

Traps to carry, each read from `--help` and `wink schema` at write time and not guessed:

- `property-search` prices each property for an itinerary: the body needs `userSession.itinerary` (start date, adults). Ask the user for the dates and the adults. A property that cannot be priced comes back with `available` false and no price, so say so instead of treating it as missing.
- `connect-with-supplier create-request` needs `introductoryMessage`, `requestType` and `supplierIdentifier`: ask the user for the message and the type, never invent them. `re-apply-supplier-request` works only after the 90-day cool-off. `remove-request` is destructive.
- `link-transactional create-supplier-url` needs `name`, `supplierIdentifier`, `keywords` and `descriptions`; the `patch-*` commands each change one section and the read-then-patch loop applies; `list-room-types` gives the room types and rate plans that focus a link; `remove-supplier-url` is permanent.
- Lists: only CURATED lists take `add-*`, `move`, `copy`, `sort`; saved-search lists do not. `remove-seller-inventory-list` and `remove-item-from-seller-inventory-list` are destructive.
- A **Safety** section lists the destructive `studio` commands with the `wink commands --json | jq` filter, as the other skills do, and names the ones that feel routine but are not marked destructive (creates, patches, adds).

`references/worked-examples.md`: three examples (find a supplier and request a connection; make a link and check its cards; build a curated list and reorder it), each with `--dry-run` first.

### Boundary with the neighbours

- `wink-cli-distribution` is the property's side ("who sells my hotel", incoming requests). Its description gets one "Not for" clause: the affiliate's own searches, requests and links, which are `wink-cli-studio`. `wink-cli-studio` says: not for the property's view of channels and affiliates.
- `wink-cli-analytics` keeps `studio analytics`. `wink-cli-studio` says: not for reports and numbers.
- `wink-cli-reservations` keeps bookings. `wink-cli-studio` says: not for bookings.
- If these edits push a neighbour's description over 1024 characters, shorten its wording, not the clause.

### Integration

- `skills/wink-cli/SKILL.md`: one row in the Jobs table ("Selling other people's properties as an affiliate: find suppliers, ask to connect, shareable links, curated lists | `wink-cli-studio`"); `metadata.version` 1.1.5 to 1.1.6 (it is the base for the next release).
- `skills/wink-cli-distribution/SKILL.md` and `skills/wink-cli-analytics/SKILL.md`: the "Not for" pointer, and a version bump each.
- `skills/evals/wink-cli-studio.json`: eight positive prompts (one per job, two paraphrases for jobs 1 and 3), two near-misses that expect `wink-cli-distribution` and `wink-cli-analytics`, three negatives. The existing fixtures must still score the same: add a near-miss for the affiliate side to `wink-cli-distribution.json` only if a collision shows up.
- Tests that pin "seven" move to eight (`TestBundledSetIsExactlyTheSevenSkills`, `TestInstallAllSeven…` and their names), `CONTRIBUTING.md:45` says "those eight", and `README.md` and `docs/commands/wink_skills.md` are checked for a count or a list of skills.
- A test pins that the core Jobs table routes to `wink-cli-studio` (the existing test that every domain skill is named in the core skill already does this).

## What is left to the builder

Which studio commands belong in which job beyond the table; the exact trigger phrases; whether a fifth job is needed after reading the real help of every command (for example `catalog list-embeddable-inventories`, which renders campaign inventory with web components and may belong in job 4 or be left to discovery); the wording of each trap; the near-miss prompts.

## Verification

`go test ./...`, `go vet ./...`, `gofmt -l`; the trigger evals; the example check; a read of every command's `--help` against what the skill says. No staging run: the nightly agent e2e keeps its three tasks.

## Settled before building

Answered by the project:
- Every trap above is already stated in the `--help` of its command or in `wink schema` (the 90-day cool-off, "CURATED list" on add, move, copy and sort, `available` false with no price, the required body fields). A claim the builder cannot find there is dropped, not marked unverified.
- The trigger evals are deterministic and need no model: `go test ./internal/skillkit -run Trigger` scores each prompt against the descriptions (`internal/skillkit/trigger.go`). "Still score the same" means every existing fixture still passes.
- The 130-line cap counts every line of `SKILL.md`, frontmatter included. No test pins a skill version, and the changelog is generated from commits, so versions are plain field edits.

Calls I made (mark any you disagree with):
- `wink-cli-studio`'s "Not for" says "WinkLinks pages, shortened URLs and social posts (no skill covers them yet)" and does not name `wink-cli-publish` until it exists. The evals get one negative prompt of that kind, expecting no skill.
- A collision is an existing fixture that stops passing, or a new near-miss that does not route to its neighbour. The builder fixes the new skill's wording first, then the neighbour's clause.
- If the content does not fit in 130 lines, cut in this order: the named list in Safety (the `jq` filter stays), then a second trap per job, and move detail to `references/worked-examples.md`, which has no cap.
- `catalog list-embeddable-inventories` stays out of the skill, left to discovery, unless its help shows a trap. If it becomes a job, the cap decides.
- Neighbour versions go up one patch each (`wink-cli-distribution` 1.0.5, `wink-cli-analytics` to its next patch); `wink-cli` 1.1.5 to 1.1.6.
