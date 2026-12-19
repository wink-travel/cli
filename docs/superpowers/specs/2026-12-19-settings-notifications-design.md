# Notifications in the settings skill (design)

Status: proposed. Item 2 of #29. Size: a small change.

## Why

An agent asked to "show my unread notifications" or "clear the old ones" finds nothing in `wink-cli-settings`, and no other skill covers it. The commands exist: `settings notification` (an account's notifications) and `user notification` (the signed-in person's own), each with `list`, `show`, `show-unread-message-count` and a destructive `remove`.

## Approaches

- **A. A new skill for notifications.** Rejected: eight small commands do not earn a skill of their own, and a new trigger would compete with settings.
- **B. A compact Job 4 in `wink-cli-settings` (chosen, as recommended and agreed).** It covers both families and names the scope difference. Detail goes to `references/worked-examples.md`, which has no line cap.
- **C. Only the account's notifications.** Rejected by the user in favour of B: an agent cannot tell which inbox "my notifications" means.

## Design

- `skills/wink-cli-settings/SKILL.md`: a "Job 4: notifications" with one short paragraph and one fenced block of read commands. It says: `settings notification` acts on the account in force, `user notification` on the signed-in person's own inbox and not on an account; both lists are newest first and each item carries `id`, `name`, `body`, `ctaUrl`, `createdDate`, `lastUpdate` and `markedAsRemoved`; the unread count only counts, and no command marks a notification as read; `remove` is destructive and permanent, so `--dry-run`, then ask, and never remove in bulk without the user naming which. The "Not for" line and the surprises list stay accurate.
- The file may grow by at most 8 lines (122 to 130, the validator's cap). Room is made by tightening existing prose where needed, without changing what it says; the cap is not raised.
- `description`: add a trigger clause for checking or clearing the notifications of an account or of the signed-in user. It must stay at or under 1024 characters (811 now). `metadata.version` goes from "1.0.3" to "1.0.4".
- `references/worked-examples.md`: a fourth example, "Find and clear old notifications", with the real command sequence and the preview of the `remove`.
- `skills/evals/wink-cli-settings.json`: three positive prompts (account notifications, the user's own, the unread count) and one negative ("turn on desktop notifications in my browser"). The trigger test must pass and the existing prompts must still score the same.
- Tests: the trigger eval, the domain-skill validation (cap, frontmatter, pointer to `wink-cli`, `--dry-run`) and the example check, which resolves every fenced command against the real tree. No Go code changes.

## Non-goals

No new command, no mark-as-read, no change to the validator, no other skills, no wording about features the README marks as planned.

## Left to the builder

The exact wording and which existing lines to tighten. Whether `user notification` accepts or refuses `--account` (check with `--dry-run` and say so in the skill only if it matters).
