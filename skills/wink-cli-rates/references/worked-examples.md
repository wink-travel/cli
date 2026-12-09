# Worked examples

All commands need an account in force (`wink account current`; exit 5 means select one with the user). Ids below are placeholders.

## 1. Close a weekend on one room type

```bash
wink extranet master-rate list --jq '.[] | {id, name}'
wink extranet daily-rate search-master-rate-rates <master-rate> --start-date 2027-03-05 --end-date 2027-03-07
```

Read the rows for the rate, the source and the current flags. Write `close.json` with the same `rate` and `rateSource`, the three dates, and the closed flags set as the user wants, and `"master": true`. Then:

```bash
wink extranet daily-rate bulk-update-rate <master-rate> --data @close.json --dry-run
```

Check `method` is `PUT`, the url ends in `/master-rate/<id>/rate/bulk`, and the body holds the dates you meant. Tell the user "close arrivals 5 to 7 March on <name> on <account>". After approval run it without `--dry-run`, then read the range again.

## 2. Change a rate plan safely

```bash
wink extranet rate-plan show <rate-plan> > plan.json
wink extranet inventory-usage show-rate-plan-usage <rate-plan>
```

Edit `plan.json` (keep every required field, drop nothing). Note the `version` in the `show` answer, then:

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

Copy the `modifier` and `descriptions` shape from an existing promotion, set `ratePlanIdentifiers` to the plan, `type` to `DISCOUNT` and `enabled` to `false` first so nothing sells yet:

```bash
wink extranet promotion create --data @promo.json --dry-run
```

After approval create it, then enable it with an update (`show` it, set `enabled` to true, `wink extranet promotion update <rate-modifier> --data @promo.json --dry-run`, approval, run).
