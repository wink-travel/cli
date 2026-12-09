# Worked examples

All commands need an account in force: see the `wink-cli` skill. Ids below are placeholders.

## 1. Close a weekend on one room type

```bash
wink extranet master-rate list --jq '.[] | {id, name}'
wink extranet daily-rate search-master-rate-rates <master-rate> --start-date 2027-03-05 --end-date 2027-03-07
```

Read the rows for the rate, the source and the current flags. Write `close.json` with `startDate` and `endDate`, the same `rate` and `rateSource`, the closed flags set as the user wants, and `"master": true`. Copy the remaining current values (`numberOfUnits`, length-of-stay limits, modifiers) from the grid. The help does not say which flags or which `numberOfUnits` value mean "off sale": ask the user. Then:

```bash
wink extranet daily-rate bulk-update-rate <master-rate> --data @close.json --dry-run
```

Check `method` is `PUT`, the url ends in `/master-rate/<id>/rate/bulk`, and the body holds the dates you meant. Tell the user "close arrivals 5 to 7 March on <name> on <account>". After approval run it without `--dry-run`, then read the range again.

## 2. Change a rate plan safely

```bash
wink extranet rate-plan show <rate-plan> > plan.json
wink extranet inventory-usage show-rate-plan-usage <rate-plan>
```

Note the `version` in the `show` answer, then edit `plan.json`: keep every required field, but delete the read-only ones (`id`, `version`, `createdDate`), or the CLI refuses the body with exit 2. Then:

```bash
wink extranet rate-plan update <rate-plan> --data @plan.json --if-match <version> --dry-run
```

The dry-run output shows an `If-Match` header with that version. After approval, run without `--dry-run`. On a 409 or 412 someone changed the plan: run `show` again, redo the edit on the fresh copy, and ask the user again if the difference matters.

## 3. Launch a promotion on one rate plan

```bash
wink extranet rate-plan list --jq '.[] | {id, name}'
wink extranet promotion list --jq '.[] | {id, name, type}'
wink extranet promotion show <rate-modifier>
```

Copy the `modifier` and `descriptions` shape from an existing promotion and set `ratePlanIdentifiers` to the plan. `type` (`DISCOUNT` or `PREMIUM`) and whether it starts `enabled` are the user's choice: ask.

```bash
wink extranet promotion create --data @promo.json --dry-run
```

After approval create it. To change it later, `show` it, delete `id` and other read-only fields, edit, then `wink extranet promotion update <rate-modifier> --data @promo.json --dry-run`, approval, run.
