# Worked examples

All commands except `is-slug-unique` need an account in force: see the `wink-cli` skill. Ids and values are placeholders: ask the user.

## 1. Put a studio link on the page and order it

```bash
wink link-manager entry list-syndication-entries --status PUBLISHED
wink link-manager entry create-transactional-url-syndication-entry --identifier <transactional-url> --dry-run
wink link-manager entry sort-syndication-entry-list --data @order.json --dry-run
```

The identifier is the id of a studio link (a list uses `create-transactional-list-syndication-entry`). Read the entries, then write `order.json` as a list of `{ "id": "<entry>", "index": <position> }`, with the order from the user. The preview shows a `PATCH`.

## 2. Shorten and rename a link

```bash
wink link-manager shortened-url is-slug-unique --unique-id <slug> --dry-run
wink link-manager shortened-url consume-external-url --url <url> --dry-run
wink link-manager shortened-url show <shortened-url>
wink link-manager shortened-url update <shortened-url> --data @short.json --dry-run
```

Ask the user for the slug and check it first. `update` replaces the link: write `short.json` from the `show` answer, with `descriptions`, `title`, `type` and `uniqueId` kept, and change only the slug.

## 3. Schedule an Instagram post and check it

```bash
wink settings customization show-primary-application-configuration
wink social settings show-managed-social-settings
wink social post create-managed-social-post --data @post.json --dry-run
wink social post search-managed-social-post-calendar --data @range.json --dry-run
```

`post.json` needs `customizationIdentifier` (from the first command), `platform` INSTAGRAM, `postType`, `type`, `scheduledDate`, `timezone`, `toneOfVoice` and `descriptions`, all from the user. `range.json` is `{ "startDate": "<date>", "endDate": "<date>" }`.
