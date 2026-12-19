# Worked examples

All commands need an account in force: see the `wink-cli` skill. Ids and values are placeholders: ask the user.

## 1. Find a supplier and ask to connect

```bash
wink studio available-supplier list-unique-cities
wink studio available-supplier list-latest-suppliers
wink studio sales-channel show <supplier-managing-entity>
wink studio connect-with-supplier show-request <supplier-managing-entity>
```

Check first that there is no channel (404) and no request yet. Ask the user for the message. The preview shows a `POST` to `/studio/sales-channel/request` with `introductoryMessage`, `requestType` and `supplierIdentifier`:

```bash
wink studio connect-with-supplier create-request --supplier-identifier <supplier> --request-type DIRECT_CONNECTION --introductory-message "<message from the user>" --dry-run
```

If the request was rejected, `re-apply-supplier-request <request>` works only after the 90-day cool-off; preview it the same way.

## 2. Make a link and check its cards

Write `link.json` with `name`, `supplierIdentifier`, `keywords` and `descriptions` (each `description`, `language`, `name`), all from the user. Optionally focus it on a room type and rate plan from `list-room-types`.

```bash
wink studio link-transactional list-room-types --supplier-identifier <supplier>
wink studio link-transactional create-supplier-url --data @link.json --dry-run
wink studio link-transactional list-supplier-urls
wink studio link-transactional show-cards <transactional-url>
```

The preview shows a `POST` to `/studio/transactional-url`. After creating, `show-cards` returns the signed cards; an empty answer means no photo or no live template.

## 3. Build a curated list and reorder it

```bash
wink studio transactional-list create-seller-inventory-list-with-supplier --data @list.json --dry-run
wink studio transactional-list add-supplier-item-to-seller-inventory-list <list> --data @supplier.json --dry-run
wink studio transactional-list show-seller-inventory-list <list>
wink studio transactional-list sort-seller-inventory-list-items <list> --data @order.json --dry-run
```

`list.json` is `{ "name": "<name>", "supplierIdentifier": "<supplier>" }`, `supplier.json` is `{ "supplierIdentifier": "<supplier>" }`. Read the list, then write `order.json` with `items`, each as `{ "item": { "hotelIdentifier", "itemIdentifier", "itemType" }, "position" }`. Only a CURATED list accepts these; a saved-search list does not.
