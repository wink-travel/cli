---
name: wink-cli-rates
description: Use when the user wants to see or change prices and availability on the Wink Platform, for example "what are my rates for March", "close or block these dates", "change the master rate", "set the price for the weekend", "add a rate plan" or "run a spring promotion". Covers the daily rate grid, master rates (room type plus rate plan), rate plans, promotions and promotion bundles. Not for property content or rooms (wink-cli-property), reservations (wink-cli-reservations), which channels sell a master rate or switching a promotion on or off per channel (wink-cli-distribution), booking numbers and reports (wink-cli-analytics), or webhooks and account admin (wink-cli-settings).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.3"
---

# wink-cli-rates

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run`, `--yes` and exit codes. This skill adds only what is particular to rates. All commands here are account-scoped and live in the `extranet` group.

Find commands at runtime, never from memory:

```bash
wink commands --group extranet --search "rate"
wink schema extranet daily-rate bulk-update-rate
```

Vocabulary: a **master rate** is one room type sold under one rate plan, and it is the id that daily rates hang on. A **rate plan** holds meals, stay and sell windows, length of stay and cancellation policy. A **promotion** is a discount or premium on top of rates. Ids of these three are not interchangeable.

## Job 1: read the rate grid for a date range

1. List the master rates and pick the id (and its `name`):

```bash
wink extranet master-rate list --jq '.[] | {id, name, enabled}'
```

2. Read one master rate's days. Dates are `YYYY-MM-DD`; both are required:

```bash
wink extranet daily-rate search-master-rate-rates <master-rate> --start-date 2027-03-01 --end-date 2027-03-07
```

For every master rate at once use `wink extranet daily-rate search-hotel-rates` (same two dates). `wink extranet daily-rate search` is a paged grid and takes `skip`/`take` in its body. Keep long answers short with `--jq`.

## Job 2: change rates or availability for a range

1. Read the current days first (Job 1) and take the currency of the `rate` value (`amount`, `currency`) and the `rateSource` from the rows.
2. Write `bulk.json`. One body changes every day in the range, for one master rate:

```json
{"startDate": "2027-03-01", "endDate": "2027-03-07", "master": true, "rateSource": "<as in the grid>", "closedOnArrival": false, "closedOnDeparture": false, "numberOfUnits": 5, "rate": "<as in the grid>"}
```

`master`, `rateSource`, `closedOnArrival`, `closedOnDeparture` and both dates are required. The `5` for `numberOfUnits` is a stand-in so the preview runs: use the grid's value. `bulk-update-rate` is a `PUT` and its help does not say what an omitted field does, so read `numberOfUnits` and the other optional fields (`minLengthOfStay`, `maxLengthOfStay` and the rate modifiers) back from the grid and repeat the current ones, as well as the two closed flags, when you only mean to change the rate.

3. Preview, show the user the master rate, the dates and what changes, then run:

```bash
wink extranet daily-rate bulk-update-rate <master-rate> --data @bulk.json --dry-run
wink extranet daily-rate bulk-update-rate <master-rate> --data @bulk.json
```

4. Read the range again (Job 1) to confirm. For different values on different days use `wink extranet daily-rate update-list --data @file.json`: its body is a list, one item per day of a room and rate plan, whose shape `wink schema extranet daily-rate update-list` gives. Ask the user for any value you do not know, and preview it with `--dry-run` first. To stop selling a whole master rate, use `toggle`; it does not ask first, so get the user's approval yourself:

```bash
wink extranet daily-rate update-list --data @days.json --dry-run
wink extranet master-rate toggle <master-rate> --data '{"enabled":false}' --dry-run
```

## Job 3: create or change a rate plan

1. List and read: `wink extranet rate-plan list --jq '.[] | {id, name}'`, then `wink extranet rate-plan show <rate-plan> > plan.json`. Note the `version` if the answer has one.
2. Create needs a body (`--data @plan.json`) with `name`, `enabled`, `cancellationPolicyIdentifier`, `prepaid`, `loyaltyPointsAccrue` and every meal flag (`breakfast`, `brunch`, `lunch`, `dinner`, `allInclusive`, `allInclusivePlusAlcohol`). Find the cancellation policy id with `wink commands --search "cancellation policy"`. Update is a full `PUT` with the same required fields: send the whole plan, edited, not only the changed field. **Delete the read-only fields from the file first** (`id`, `version`, `createdDate`, and anything not listed by `wink schema extranet rate-plan update`): the CLI refuses a body with a field the command does not take (exit 2, `"id" is not a field of this body`). Keep the version for `--if-match`.
3. **Update takes `--if-match`**: pass the `version` you noted from the `show` answer. A stale version is refused (409 or 412), so read again and redo your edit instead of retrying. If `show` has no `version`, leave `--if-match` out.

```bash
wink extranet rate-plan create --data @plan.json --dry-run
wink extranet rate-plan update <rate-plan> --data @plan.json --if-match <version> --dry-run
```

4. `wink extranet inventory-usage show-rate-plan-usage <rate-plan>` lists the sales channels that sell the plan; master rates and packages are not covered by it, check them separately (`master-rate list`). The `remove` help says it must not be in use by master rates, packages or add-ons, and it asks first:

```bash
wink extranet rate-plan remove <rate-plan> --dry-run
```

## Job 4: add or change a promotion

1. Read what exists: `wink extranet promotion list --jq '.[] | {id, name, enabled, type}'`.
2. Create: required are `name`, `enabled`, `type` (`DISCOUNT` or `PREMIUM`), `pricingType` (for example `PER_NIGHT`, `PER_STAY`), `descriptions` and `modifier`. Scope it with `ratePlanIdentifiers` or `masterRateIdentifiers`; the many `*RateQualifier` fields narrow who and when. `wink schema extranet promotion create` shows the shape of `modifier` and `descriptions`; `wink extranet promotion show <id>` of an existing promotion shows real values. Ask the user for the discount and the wording.
3. Update is a full `PUT`: start from `show`, and delete `id` and any other field `wink schema extranet promotion update` does not list (the CLI refuses it otherwise, exit 2). Grouped promotions are `promotion-bundle` (`wink commands --group extranet --search "bundle"`): create and update take `name`, `enabled` and `itemIdentifiers` (promotion ids).

```bash
wink extranet promotion create --data @promo.json --dry-run
wink extranet promotion update <rate-modifier> --data @promo.json --dry-run
wink extranet promotion-bundle create-rate-modifier-bundle --data @bundle.json --dry-run
wink extranet promotion-bundle update-rate-modifier-bundle <rate-modifier-bundle> --data @bundle.json --dry-run
```

More: [references/worked-examples.md](references/worked-examples.md).

## Safety

List the destructive commands here and treat each as needing explicit approval:

```bash
wink commands --group extranet --json | jq '.[] | select(.destructive)'
```

`rate-plan remove`, `promotion remove-rate-modifier` and `promotion-bundle remove-rate-modifier-bundle` are among them: preview each with `--dry-run` (it shows `destructive: true`). Rate changes are not marked destructive, so nothing asks first: before running one, say which master rate, which dates and which account will change, and check the account with `wink account current`.
