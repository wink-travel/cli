---
name: wink-cli-publish
description: Use when the user wants to publish or promote links and posts, for example "a new entry for my WinkLinks page", "reorder the entries on my page", "make this URL shorter", "is this slug free", "theme colours and fonts of my page", "categorise my entries", "schedule a Facebook post", "publish to Instagram next week", "hold back the queued posts", "my social post calendar", "social notification recipients and sender name". Covers link-manager entry, shortened-url, tag, design and social post, settings, connection. Not for finding suppliers, shareable links or curated lists (wink-cli-studio), reports and numbers (wink-cli-analytics), property content and photos (wink-cli-property), or webhooks, notifications and account administration (wink-cli-settings).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.0"
---

# wink-cli-publish

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds what is particular to putting links and posts in front of people. Every command acts on the selected account, except `is-slug-unique`, which takes no account.

```bash
wink commands --group link-manager --search "entry"
wink commands --group social
wink schema social post create-managed-social-post
```

Ask the user for every value: titles, slugs, post text, dates, time zone, tone. Never invent them. Offer a draft only when asked, and show it before any create.

## Job 1: put something on the WinkLinks page, and order it

1. A studio link or list goes on the page with `entry create-transactional-url-syndication-entry` or `create-transactional-list-syndication-entry`: the body is the `identifier` (the link also takes `kind`). `copy-shortened-url <shortened-url>` makes an entry from a short link (body: `identifier`).
2. `create-syndication-entry` needs `title`, `contentUrl`, `descriptions`, `sort` and `type` (WEB_LINK, MAP, GRID, CARD, FILE, QUOTE, POST or LOCKED).
3. `update-syndication-entry` is a `PUT` that replaces the entry: `show-syndication-entry` first and send the whole body back.
4. `sort-syndication-entry-list` takes a list of `{ "id", "index" }`. `list-syndication-entries --status PUBLISHED` (or ARCHIVED) reads the order.
5. Set `publishStatus` to ARCHIVED rather than removing the entry; `remove-syndication-entry` is permanent.

```bash
wink link-manager entry create-transactional-url-syndication-entry --identifier <transactional-url> --dry-run
wink link-manager entry sort-syndication-entry-list --data @order.json --dry-run
```

## Job 2: make or fix a short link

1. Check the slug first: `shortened-url is-slug-unique` takes `uniqueId` (and `entityId`). It is a `POST` that only reads and takes no account: do not pass `--account`.
2. `consume-external-url` needs `url`: it reads the page and creates the short link from it. `createPost` is a flag on it: ask before setting it.
3. `update` is a `PUT` and needs `descriptions`, `title`, `type` and `uniqueId`: `show` first and send the whole body.
4. `shortened-url remove` is permanent.

```bash
wink link-manager shortened-url is-slug-unique --unique-id <slug>
wink link-manager shortened-url consume-external-url --url <url> --dry-run
```

`is-slug-unique` and the searches below only read, so run them without `--dry-run`: a preview sends nothing and returns no answer.

## Job 3: change the page's look, and tag entries

1. `design upsert-syndication-settings` is a `PUT` that replaces the settings and needs `customizationIdentifier` and `itemDisplay`. `show-syndication-settings` first, change only what the user asked and send the whole body back.
2. The `customizationIdentifier` comes from `wink settings customization show-primary-application-configuration`, which fails when no customization is primary.
3. `tag create-syndication-category` and `update-syndication-category` (a `PUT`) take `name`. `remove-syndication-category` is destructive.

## Job 4: schedule and manage social posts

1. `create-managed-social-post` needs `customizationIdentifier`, `platform` (WINK_LINKS, FACEBOOK or INSTAGRAM), `postType`, `type`, `scheduledDate`, `timezone`, `toneOfVoice` and `descriptions` (each with `name`, `language`, `description`). The link goes in `link.url`. Ask the user for the platform, text, date, time zone and tone.
2. `update-managed-social-post` is a `PATCH` but needs the same required fields again: `show-managed-social-post` first.
3. Before a bulk change, list the matches with `search-managed-social-posts` (or `search-managed-social-post-calendar` for a date range) and say how many will change. The search is paged (`take`, `skip`): page through until a page comes back short, or tell the user the number counts only the first page. `update-managed-social-post-status` takes `postIdentifiers`, a `filter` and a `mode` (ALL or PAGE); with a filter it may reach more posts than `postIdentifiers`, so list first, ask the user which mode and say which one you set.
4. `status` is required in its body: DRAFT, PENDING_APPROVAL, APPROVED, REJECTED, PAUSED, PUBLISHED or FAILED. Confirm with the user before setting APPROVED or PUBLISHED.

```bash
wink social post search-managed-social-posts --data @filter.json
wink social post update-managed-social-post-status --data @status.json --dry-run
```

## Job 5: social settings and platform connection

1. `settings create` and `update` of the managed social settings need `customizationIdentifier`, `notificationEmail`, `notificationName`, `creators`, `postTypes` and `tones`. `show-managed-social-settings` first; report `autoApprove` before posts are scheduled.
2. `connection remove-managed-social-settings-connection` takes a `platform` and disconnects it. No command connects a platform: tell the user the CLI cannot do it.

## Safety

```bash
wink commands --json | jq -r '.[] | select(.destructive and (.group == "link-manager" or .group == "social")) | .command'
```

Destructive: `entry remove-syndication-entry`, `shortened-url remove`, `tag remove-syndication-category` and `social connection remove-managed-social-settings-connection` (the CLI has no command to connect it again, so say so before the user approves). Preview each destructive command with `--dry-run` first and run it only after the user approves, for example `wink link-manager shortened-url remove <shortened-url> --dry-run`.

Not marked destructive, so nothing asks first: every `PUT` and `PATCH` (`update-syndication-entry`, `shortened-url update`, `upsert-syndication-settings`, `update-managed-social-post`), `update-managed-social-post-status`, `sort-syndication-entry-list` and `consume-external-url`. Before any of them say what changes and on which account (`wink account current`).

More: [references/worked-examples.md](references/worked-examples.md).
