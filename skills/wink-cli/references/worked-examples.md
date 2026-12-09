# Worked examples

Webhooks are account-scoped, so each flow needs an account in force (`wink account current`, exit 5 means select one).

## 1. Find the account, then read data

```bash
wink auth status
wink account current
wink account list --type HOTEL --jq '.[].name'
wink account select "Hotel Example"
wink webhooks list --jq '.[].name'
```

Run the first two, and only select an account when `current` exits 5 or shows the wrong one. If the user did not name the account, ask; do not pick one.

## 2. Find an unfamiliar command

The user says "cancel a booking". Do not guess.

```bash
wink commands --search "cancel a booking"
wink schema user booking cancel
wink user booking cancel <id> --help
```

The search lists several candidates (for a guest, a travel agent, a hotel). Choose by the description and whether it is `accountScoped`; if two fit, ask the user. The schema lists the required arguments, flags and body fields and their allowed values. Cancels are `destructive`, so go on to flow 3 before running it.

## 3. Change something, safely

Update a webhook: read it, change the copy, preview, get approval, run.

```bash
wink webhooks show <id> > webhook.json
```

Edit `webhook.json` (the body needs every field that `wink schema webhooks update` marks required; drop fields the schema does not list). Then preview:

```bash
wink webhooks update <id> --data @webhook.json --dry-run
```

Read the output: `method`, `url`, `body`, `account` and `destructive`. Tell the user what will change, on which account and environment. After they approve this exact change:

```bash
wink webhooks update <id> --data @webhook.json --yes
```

Without `--yes`, and without a terminal, a command that asks first refuses with exit 2 and sends nothing. If it exits 2 for another reason, the body was wrong: read the message, re-read the schema, fix the file. If it exits 7 or the request times out, the change may have happened: run `wink webhooks show <id>` before trying again.
