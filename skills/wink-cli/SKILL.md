---
name: wink-cli
description: Use when you need to call the Wink Platform (wink.travel) from a shell with the wink CLI. Triggers are a task to list, read, create, update, cancel or delete Wink resources such as accounts, bookings, webhooks, rate plans or extranet content; a task to script, automate or debug against the Wink API; and any mention of wink, wink api, wink auth, or a managing entity or account on Wink. Covers signing in (also unattended), choosing the account and environment, finding the right command at runtime, keeping output small, previewing changes safely and reading exit codes.
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.1.7"
---

# wink-cli

`wink` is the command-line interface for the Wink Platform. This skill does not list commands: there are hundreds and they change. It teaches the loop that finds the right one at runtime, and the rules that keep you and the user's data safe.

## 1. Check that wink is there

```bash
wink version
```

If the command is missing, tell the user and offer one of these (do not install without asking):

- If `brew` is on the PATH (check with `command -v brew`), offer Homebrew: `brew install wink-travel/tap/wink-cli`. It also installs tab completion. Upgrade later with `brew update && brew upgrade wink-cli`.
- Download the archive for their system from https://github.com/wink-travel/cli/releases/latest and put `wink` on the PATH.
- With Go, run the `go install` line below. It puts `wink` in `$(go env GOPATH)/bin` (or `$GOBIN`), which must be on the PATH.
- Where only containers run, use the image `ghcr.io/wink-travel/cli`, whose entry point is `wink`.

```text
brew install wink-travel/tap/wink-cli
go install github.com/wink-travel/cli/cmd/wink@latest
docker run --rm ghcr.io/wink-travel/cli:latest version
```

## 2. Sign in

Always start with the cheapest check:

```bash
wink auth status
```

It reports who is signed in and which credential is in use (`source`: `WINK_TOKEN`, `WINK_CLIENT_ID` or `profile`). Exit 3 means there is no working login.

- A person is present: run `wink auth login` (add `--no-browser` if no browser should open). It is the OAuth device flow and waits for the person to approve. Because your stderr is not a terminal, it writes one JSON line to stderr with `user_code`, `verification_uri`, `verification_uri_complete` and `expires_in`. Run it in the background, read that line, show the person the code and the address, and wait for the command to finish.
- Nobody is present (CI, a scheduled job): use environment variables, never flags. See [references/auth.md](references/auth.md).
- **Never print, log or echo a token.** Do not run `wink auth token` where its output lands in the transcript, and do not paste a token into a command line.

## 3. Choose the account

Most operations act on one **account** (a hotel, chain, agency, creator, and so on). Find out which one is in force before anything that is account-scoped:

```bash
wink account current
wink account list
wink account select "Hotel Example"
```

`wink account current` exits 5 when none is selected: run `wink account list`, ask the user which account they mean, then `wink account select`. For a single command, pass `--account <name, id or uniqueId>` (or set `WINK_ACCOUNT`) instead of changing the selection. A name must match one account in full; if it fits several, wink lists them and exits 2.

`wink account get` prints everything about an account, **including payout bank details and managers**. Do not run it unless the user needs that, and do not pipe it into the transcript; use `--jq` to pick the fields you need.

## 4. Discover, then run

Never guess a command name or a flag. Work this loop, all of it works logged out:

```bash
wink commands --search "cancel a booking"
wink schema webhooks create
wink webhooks --help
```

1. `wink commands --search "<intent>"` ranks commands by name and description (`--group <name>` lists one group). Each result says whether it is `accountScoped` and `destructive`.
2. `wink schema <command words>` gives the JSON Schema of the arguments, flags and body, so you know what is required and which values are allowed.
3. `wink <group> <resource> <command> --help` shows the method, the path and the options.
4. Run it. Ids before the last one are required flags; the last id is an argument. A request body is `--data @file.json`, `--data -` (stdin) or inline JSON. Fields of one value are also options (`--name "x"`). Give secrets by file or stdin, not on the command line.

Prefer these generated commands. Fall back to `wink api <path>` only when no command covers the operation; it calls any path (`{account}` in the path is the selected account) but checks nothing before sending and never asks for confirmation.

Coming from the Wink MCP tools (`shopping_cart_get` and the like)? [references/mcp-migration.md](references/mcp-migration.md) maps each tool to its command and lists the ones that have none, and `wink commands --mcp-tool <name>` prints one with an example.

## 5. Keep output small and structured

- Output is JSON whenever stdout is not a terminal, so you get structured data without `-o json`. Say `-o json` anyway in scripts that must not depend on a profile setting.
- Use `--jq '<expr>'` to keep only what you need, so large answers do not fill your context: `wink webhooks list --jq '.[].name'`.
- `--paginate` fetches every page of a list and returns one object with all items in `content`, or in `page.content` when the answer holds its page under `page` (grid searches). It can be many requests: use it on purpose, and filter with `--jq '.content[]'` (`.page.content[]` there). Without it you get one page.
- Errors go to stderr as JSON, `{"error": {"title": ..., "detail": ...}}`: read `.error.title` and `.error.detail`. Answers may hold personal data or secrets: do not paste them into logs or messages unless the user needs them.

## 6. Change things safely

1. Say what you are about to change, and on which account and environment, and get the user's go-ahead.
2. Preview with `--dry-run`. It sends nothing and needs no login; it prints the method, URL, body and whether the command is `destructive`. Mistakes in the body are still caught.
3. Run it for real. Commands that are hard to undo (every delete, cancels and refunds, `rotate-secret`, payout changes) ask first; with no terminal they refuse with exit 2. **Add `--yes` (or `WINK_ASSUME_YES=true`) only after the user has explicitly approved that exact change**, never as a habit and never to get past the refusal.
4. Other write commands, and every `wink api` call, run at once without asking. A write that gets no answer may still have been carried out: look before you send it again.

## 7. Exit codes

Branch on the exit code, not on the error text.

<!-- exit-codes:begin -->

| Code | Meaning |
| --- | --- |
| 0 | success |
| 1 | general error |
| 2 | usage or validation error |
| 3 | authentication required (log in again) |
| 4 | forbidden: not a member of that account, or a missing scope |
| 5 | not found |
| 6 | rate limited |
| 7 | server error |

<!-- exit-codes:end -->

What to do:

- 3 → the login is missing or rejected. Run `wink auth status`, then sign in again (section 2). Do not retry the same command.
- 4 → wrong account or a missing scope. Check `wink account current`; do not switch accounts without telling the user.
- 5 from `wink account current` → no account is selected: select one (section 3). From another command, the thing you named does not exist: check the id.
- 6 → rate limited. Back off, wait, then retry later; do not loop. A `POST` is never retried by wink.
- 2 → usage or validation error, and nothing was sent. Re-read `wink schema <command>` and fix the call instead of retrying. It is also the refusal of a hard-to-undo change without `--yes`.
- 7 → server error. A gateway error may mean the request was carried out: check before repeating a write.
- 1 → general error: read the message.

## 8. Environments

Settings resolve flag, then environment variable, then profile. The environment is `prod` by default; `staging` and `local` exist too. Before any write, confirm where you are: `wink auth status` shows the profile and environment in use, and `--env` / `WINK_ENV` / `--profile` / `WINK_PROFILE` change it. If the user said staging, pass `--env staging` (or use a staging profile) on every command; never test on prod when staging was meant. A profile keeps its own login, so a staging login does not work on prod and the other way round.

## 9. Jobs

When the task falls in one of these areas, load the matching skill next; it assumes this one has been read (sign-in, account, discovery, safety). If none fits, use the loop in section 4.

| Job | Load |
| --- | --- |
| Prices and availability: the daily rate grid, master rates, rate plans, promotions and promotion bundles | `wink-cli-rates` |
| How the property appears: profile, rooms, photos, cancellation policies, add-ons and other inventory | `wink-cli-property` |
| Guest bookings and reviews: look up, cancel, refund, resend a confirmation, reply to a review, calendar feeds, test bookings | `wink-cli-reservations` |
| Who sells the property: sales channels, connection requests, commissions, affiliates, which channels sell a master rate or promotion | `wink-cli-distribution` |
| Webhooks and account administration: managers, account profile, branding | `wink-cli-settings` |
| Numbers: booking overview, reports, saved charts, analytics | `wink-cli-analytics` |
| Selling other people's properties as an affiliate: find suppliers, ask to connect, shareable links, curated lists | `wink-cli-studio` |
| Putting links on the WinkLinks page, short links, scheduled Facebook and Instagram posts | `wink-cli-publish` |

Creating a new property from a lead (registration) is in none of them: use section 4. If the matching skill is not installed, run `wink skills install` or use the loop in section 4.

More: [references/worked-examples.md](references/worked-examples.md) has three complete flows.
