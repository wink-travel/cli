---
name: wink-cli-studio
description: Use when the user is an affiliate who resells hotels of other companies and wants the newest suppliers, to search the available suppliers by city or country, to make a shareable link for a supplier, or to keep hotels in a curated list, for example "I am an affiliate looking for suppliers", "I resell for other companies", "browse recent suppliers", "ask a supplier to sell for them", "request a partnership with a supplier", "has the connection been answered", "apply again after a rejection", "a link for my clients", "arrange items in a list", "put suppliers in a different order". Covers studio available-supplier, property-search, connect-with-supplier, sales-channel, link-transactional and transactional-list. Not for the property's own side of sales channels and affiliates (wink-cli-distribution), reports and numbers (wink-cli-analytics), bookings (wink-cli-reservations), account administration (wink-cli-settings), or WinkLinks pages, shortened URLs and social posts (no skill covers them yet).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.0"
---

# wink-cli-studio

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to the affiliate side. Every command acts on the selected account, which is the affiliate company, not the property.

```bash
wink commands --group studio --search "supplier"
wink commands --group studio --search "list"
wink schema studio property-search search-latest
```

Ask the user for every value: messages, dates, adults, names. Never invent them.

## Job 1: find suppliers or properties to sell

1. Browse: `available-supplier list-latest-suppliers` (newest, at most 100 per request), `list-unique-cities`, `list-unique-countries`. `available-supplier search` takes a grid body (`filter`, `sort`, `skip`, `take`); `show` returns one supplier.
2. Price: `property-search` (`search-latest`, `search-by-filters`, `search-by-saved-list`) prices each property for an itinerary. The body needs `userSession.itinerary` with a `startDate` and the adults (in `room` or `items`): ask for the dates and the adults (a whole number, unquoted in the body). A property that cannot be priced is still in the page with `available` false and no price: say so, do not treat it as missing.
3. `list-searchable-cities`, `-countries`, `-continents` and `-categories` list what you can sell, to build `criteria`.

```bash
wink studio available-supplier list-latest-suppliers
wink studio available-supplier show <supplier-managing-entity>
wink studio property-search search-latest --data @search.json --dry-run
```

```json
{ "userSession": { "itinerary": { "startDate": "<date>", "endDate": "<date>", "room": { "adults": <adults> } } } }
```

## Job 2: ask a supplier to connect, and follow the request

1. `sales-channel show <supplier>` says whether a channel to that supplier exists (404 if none). `connect-with-supplier list-requests` returns every request (`id`, `status`, `ownerName`); `show-request <supplier>` returns the one for a supplier.
2. `create-request` needs `introductoryMessage`, `requestType` (only DIRECT_CONNECTION is listed) and `supplierIdentifier`. Ask the user for the message; preview, then send.
3. `re-apply-supplier-request <request>` re-submits a rejected request and works only after the 90-day cool-off. Use the request `id`, not the supplier id.
4. `remove-request` is destructive.

```bash
wink studio connect-with-supplier list-requests
wink studio connect-with-supplier create-request --supplier-identifier <supplier> --request-type DIRECT_CONNECTION --introductory-message "<message from the user>" --dry-run
wink studio connect-with-supplier re-apply-supplier-request <sales-channel-request> --dry-run
```

## Job 3: make a shareable link for a supplier

1. `create-supplier-url` needs `name`, `supplierIdentifier`, `keywords` and `descriptions` (each with `description`, `language`, `name`). Ask for them.
2. `list-room-types --supplier-identifier <supplier>` gives the room types and rate plans that can focus a link; `patch-filter` sets them, and sending neither makes the link hotel-level.
3. Change one section with `patch-configuration`, `patch-descriptions`, `patch-filter` or `patch-multimedia-theme`: read `show-supplier-url` and send its `version`, if the answer has one, as `--if-match` (a stale one is a 409); with none, leave it out and say the change is not guarded against a concurrent edit. `patch-descriptions` replaces all descriptions.
4. `show-cards` returns signed social cards, empty when the link has no photo or no template is live. `remove-supplier-url` is permanent.

```bash
wink studio link-transactional create-supplier-url --data @link.json --dry-run
wink studio link-transactional show-cards <transactional-url>
wink studio link-transactional patch-descriptions <transactional-url> --data @descriptions.json --if-match <version> --dry-run
```

## Job 4: group suppliers in a curated list

1. `list-seller-inventory-lists --source CURATED` (or SEARCH, RANKED) lists them. `create-seller-inventory-list-with-supplier` starts a curated list with a supplier (`name`, `supplierIdentifier`).
2. Only CURATED lists take `add-item-to-…`, `add-supplier-item-to-…`, `move-…`, `copy-…`, `sort-…`; a saved-search list does not. Only GUEST_ROOM items can be added by `add-item`. The same room twice is a 409.
3. An item is addressed by `--list`, `--item-type`, `--hotel` and the item id. `sort` takes `items`, each an `item` and a `position`.

```bash
wink studio transactional-list list-seller-inventory-lists --source CURATED
wink studio transactional-list add-supplier-item-to-seller-inventory-list <list> --data @supplier.json --dry-run
wink studio transactional-list sort-seller-inventory-list-items <list> --data @order.json --dry-run
```

## Safety

```bash
wink commands --json | jq -r '.[] | select(.destructive and .group == "studio") | .command'
```

Destructive: `connect-with-supplier remove-request`, `link-transactional remove-supplier-url`, `transactional-list remove-seller-inventory-list` (the auto-created FAVORITE list returns 409) and `remove-item-from-seller-inventory-list`. Not marked destructive, so nothing asks first: `create-request`, `re-apply-supplier-request`, `create-supplier-url`, `update-supplier-url` (a `PUT` whose body requires `name`, `supplierIdentifier`, `keywords` and `descriptions` again), every `patch-*`, and the list `add`, `copy-item-to-seller-inventory-list`, `create-seller-inventory-list-with-supplier`, `move`, `sort` and `update` commands. Before any of them say what changes and on which account (`wink account current`).

Preview each destructive command with `--dry-run` first (the preview shows the method, the URL and `destructive: true`) and run it only after the user approves:

```bash
wink studio connect-with-supplier remove-request <sales-channel-request> --dry-run
```

More: [references/worked-examples.md](references/worked-examples.md).
