---
name: wink-cli-settings
description: Use when the user wants to set up or debug webhooks or administer an account on the Wink Platform, for example "tell my server when a booking arrives", "ping my webhook with a sample event", "why did this delivery fail", "redeliver the failed events", "rotate the webhook secret", "invite a colleague as manager", "change what a manager can do", "remove a manager", "change the account name or description", "change the font and card layout of our booking pages", "show my unread notifications" or "delete stale notifications". Covers webhooks, settings manager, settings managing-entity (profile), settings customization (branding) and notifications (settings notification of an account, user notification of the signed-in user). Not for hotel content such as rooms, photos or policies (wink-cli-property), prices or availability (wink-cli-rates), bookings or reviews (wink-cli-reservations), sales channels (wink-cli-distribution), or reports (wink-cli-analytics).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.4"
---

# wink-cli-settings

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to webhooks, account administration and the notifications of the signed-in user and of an account. Almost every command here is account-scoped; the exceptions are named below.

```bash
wink commands --group webhooks
wink commands --group settings --search "manager"
wink schema webhooks create
```

`wink schema` gives the shape of most nested fields. Where it shows `{}` (the field exists, its shape is not given), copy the shape from a `show` answer for an existing record, or ask the user. Never invent it.

## Job 1: webhooks, from creation to redelivery

1. See what exists and what can be subscribed to. `list-event-types` gives identifier/name pairs; `eventList` takes those identifiers.

```bash
wink webhooks list --jq '.[] | {id, name, eventUrl, enabled}'
wink webhooks list-event-types
```

2. Create. The body needs `name`, `eventUrl`, `enabled`, `eventList` and `entity`; only the first three have options, so use `--data @webhook.json`. Per its help the `secret` is returned only in the create answer: the secret is in the create answer, shown once: hand it to the user to store, and never echo it into notes or logs. Run the real create without `--jq`, since a filter that drops `secret` loses it for good. `entity` is an object with the account's `identifier` and `name`: take both from `wink account current --jq '{id,name}'` (`id` is the `identifier`). A body without both fields fails with `Malformed request body` (a bare string, `{}` or a `type` field does not work). The answer to the create holds the new webhook under `webhook`, so its id is `.webhook.id`.

```json
{ "name": "Bookings to my server", "eventUrl": "https://example.com/wink-hook", "enabled": true, "eventList": ["<event-type-id>"], "entity": { "identifier": "<account-id>", "name": "<account-name>" } }
```

```bash
wink webhooks create --data @webhook.json --dry-run
```

3. Test it. Per its help, `send-test-event` creates one PENDING delivery for that webhook so the endpoint can be verified end to end. Its help also says it writes "a synthetic, already-DISPATCHED outbox letter addressed to the caller". It is not marked destructive, so nothing asks first, but it does call the user's endpoint: say so first.

```bash
wink webhooks delivery send-test-event <webhook> --dry-run
```

4. Read deliveries. `delivery search` is a `POST` that only reads: `--webhook-id` narrows it, `--take` and `--skip` page it, `--paginate` fetches all. Items carry `id`, `status`, `attemptCount`, `lastHttpStatus`, `nextAttemptAt` and `eventId`. `delivery show <delivery>` adds the attempt history; `event show <event>` gives the exact JSON body that was delivered.

```bash
wink webhooks delivery search --webhook-id <webhook> --take 20 --skip 0 --jq '.content[] | {id, status, attemptCount, lastHttpStatus}'
wink webhooks delivery show <delivery>
```

5. Redeliver. Per their help, `redeliver` resets one DEAD or CANCELLED delivery to PENDING and rejects one already scheduled; `redeliver-dead` does the same for every DEAD delivery of a webhook and asks first. Prefer the single one; check the endpoint is fixed before either, or you only repeat the failures.

```bash
wink webhooks delivery redeliver <delivery> --dry-run
wink webhooks delivery redeliver-dead <webhook> --dry-run
```

6. Change a webhook. `webhooks update` is a `PATCH` marked destructive, yet its body still requires all five fields, and it takes no `--if-match`. Read it with `webhooks show <webhook>`, keep only `name`, `eventUrl`, `enabled`, `eventList` and `entity`, change what the user asked, and send that file. Read-only fields such as `id` and `version` are refused (`"id" is not a field of this body`), so strip them.

```bash
wink webhooks update <webhook> --data @webhook.json --dry-run
```

7. `rotate-secret` per its help keeps the old secret verifying for 24 hours, with both signatures in `Wink-Signature`; the user must update their servers in that window. `delete` is permanent.

```bash
wink webhooks rotate-secret <webhook> --dry-run
wink webhooks delete <webhook> --dry-run
```

## Job 2: managers

Ask the user for the email, never guess it. Say which account the person gains or loses access to.

1. `invite` takes `--email`; `sectionGrants` is optional: a list of `section` and `level` pairs, with the allowed values in `wink schema settings manager invite`. `remove-company-user` revokes access by email.

```bash
wink settings manager invite --email person@example.com --dry-run
wink settings manager remove-company-user person@example.com --dry-run
```

2. `update-grants <manager-user>` replaces the manager's grants (it does not merge) and exempts the owner. No command lists managers or grants by itself. The `wink-cli` skill says `wink account get` includes the managers: run it with `--jq 'keys'` first, then pick the managers out (adjust to the shape returned). If you cannot see the manager's current grants there, stop and ask the user for them: never send a grants list you have not been given. Its help says it supports `--if-match`: pass the version if the answer you read carries one, otherwise leave it out and say so.

```bash
wink settings manager update-grants <manager-user> --data @grants.json --if-match <version> --dry-run
```

3. Three commands never use the selected account: they take an account id (a UUID) as their argument, and `--account` is refused with "give the account id as the argument". `manager list-invites` shows the invitations the signed-in user received (`id`, `name`, `imageIdentifier`; the schema does not say what `id` is). Expect it to be the account id, and check it against `wink account list` before using it. `accept-invite` and `reject-invite` act on that invite. `managing-entity remove` deletes the account itself: get the id from `wink account list`, repeat the name back to the user. Get explicit approval for this exact deletion.

```bash
wink settings manager list-invites
wink settings manager accept-invite <account-id> --dry-run
wink settings manager reject-invite <account-id> --dry-run
wink settings managing-entity remove <account-id> --dry-run
```

## Job 3: account name, description and booking-page branding

1. `update-profile` needs both `name` and `description` (`--legal-name` is optional), so read the current account first (`wink settings managing-entity show --jq 'keys'`, then pick name and description; adjust to the shape returned) and resend the one you do not change. It takes `--if-match`: use the account's `version` field if the answer has one.
2. Branding lives in a customization, not in the profile. `customization list-application-configurations-by-owner` gives `id` and `name`; `show-primary-application-configuration` is the default one. `patch-branding` changes only the branding section; its options (font, card layout, card size) list their allowed values in `--help`. It takes `--if-match` with the customization's `version`. The sibling `patch-theme`, `patch-general` and others work the same way.

```bash
wink settings managing-entity update-profile --name "Hotel Example" --description "Seaside hotel" --if-match <version> --dry-run
wink settings customization list-application-configurations-by-owner --jq '.[] | {id, name}'
wink settings customization patch-branding <customization> --font-id LORA --card-layout VERTICAL --if-match <version> --dry-run
```

## Job 4: notifications

Two inboxes, two groups. `wink settings notification` acts on the account in force (`list`, `show <message>`, `show-unread-message-count`, `remove <message>`). `wink user notification list-all-notifications` (and the same `show`, `show-unread-message-count`, `remove`) acts on the signed-in person's own inbox and takes no account (`--account` is refused). Ask which inbox is meant if it is not clear. Both list newest first, with `id`, `name`, `body`, `ctaUrl`, `createdDate`, `lastUpdate` and `markedAsRemoved`; the count only counts, and no command marks a notification as read. `remove` is destructive and permanent: preview either one with `--dry-run`, ask, and never remove in bulk unless the user names which. What `markedAsRemoved` means is not documented: show it, do not filter on it.

```bash
wink settings notification list --jq '.[] | {id, name, createdDate}'
wink settings notification remove <message> --dry-run
```

## Safety

List the destructive commands of these groups (`wink user notification remove` is one too):

```bash
wink commands --json | jq -r '.[] | select(.destructive and (.group == "settings" or .group == "webhooks" or .group == "user")) | .command'
```

Surprises: `webhooks update` and `settings manager invite` are destructive although they feel like routine edits, and so are `accept-invite`, `reject-invite`, `update-grants`, `update-owner`, `update-status`, the `bank-account` and `revolut` payout commands and `agency` changes. Not marked destructive, so nothing asks first: `send-test-event`, `redeliver`, `create` and every customization `patch-*`. Before any of them say what changes, on which account and environment (`wink account current`; `wink auth status` shows only the environment and login).

More: [references/worked-examples.md](references/worked-examples.md).
