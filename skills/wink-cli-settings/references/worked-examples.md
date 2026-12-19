# Worked examples

Account-scoped commands need an account in force, and `wink user ...` commands take none: see the `wink-cli` skill. Ids below are placeholders.

## 1. A webhook endpoint failed: find out why and redeliver

```bash
wink webhooks list --jq '.[] | {id, name, eventUrl, enabled}'
wink webhooks delivery search --webhook-id <webhook> --take 20 --skip 0 --jq '.content[] | {id, status, attemptCount, lastHttpStatus}'
wink webhooks delivery show <delivery>
```

Read the attempt history of one failed delivery and `event show <event>` for the body that was sent, and tell the user what the endpoint answered. Redeliver only after they say the endpoint is fixed. Start with one delivery:

```bash
wink webhooks delivery redeliver <delivery> --dry-run
```

Check `method` is `POST`, the url ends in `/webhook/delivery/<delivery>/redeliver` and `destructive` is `false`. Run it, then search again and confirm the status moved on. A delivery that is already PENDING or RETRYING is rejected per the help. If many are DEAD, `redeliver-dead <webhook>` resets all of them; it is destructive, so preview it and get approval for that exact bulk action.

## 2. Register a webhook and prove it works

```bash
wink webhooks list-event-types
wink webhooks create --data @webhook.json --dry-run
```

`webhook.json` holds `name`, `eventUrl`, `enabled`, `eventList` (identifiers from the list above) and `entity` (`{"identifier": "<account id>", "name": "<account name>"}`, both from `wink account current`). Check the url ends in `/webhook`, the method is `POST` and the body is what the user asked for. After the real create, keep the `secret` from the answer for the user, then:

```bash
wink webhooks delivery send-test-event <webhook> --dry-run
```

The url ends in `/webhook/<webhook>/test`. It calls the user's endpoint, so say so before running it, then look for the delivery with `delivery search --webhook-id <webhook>`.

## 3. Narrow a manager's access

```bash
wink account get --jq 'keys'
```

No command lists managers on its own; `wink account get` includes them per the `wink-cli` skill. Find the manager and the current grants in the answer (adjust to the shape returned); if they are not there, ask the user for them and send nothing you were not given. Write the full set you want to `grants.json`, as `{ "sectionGrants": ... }`. Update-grants replaces what is there. Preview and confirm the url ends in `/manager/<manager-user>/grants` and `destructive` is `true`:

```bash
wink settings manager update-grants <manager-user> --data @grants.json --if-match <version> --dry-run
```

If the manager must lose access completely, that is another command and another approval:

```bash
wink settings manager remove-company-user person@example.com --dry-run
```

## 4. Find and clear old notifications

Ask which inbox is meant: the account's (`settings notification`, needs the account in force) or the person's own (`user notification`, takes no account: `--account` is refused). Read first; the schema does not say what `markedAsRemoved` means, so show it to the user instead of filtering on it.

```bash
wink settings notification list --jq '.[] | {id, name, createdDate, markedAsRemoved}'
wink settings notification show <message>
wink user notification list-all-notifications --jq '.[] | {id, name, createdDate, markedAsRemoved}'
wink user notification show-unread-message-count
```

The user names which notifications go. `remove` is permanent and one at a time. Preview and confirm the url ends in `/message/<message>` and `destructive` is `true`, then send only after the user agrees:

```bash
wink settings notification remove <message> --dry-run
wink user notification remove <message> --dry-run
```
