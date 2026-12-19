---
name: wink-cli-analytics
description: Use when the user wants numbers about their bookings or sales on the Wink Platform, for example "how many bookings did we get this month", "show the booking overview", "where do my bookings come from", "how do we rank against other affiliates", "export a bookings report as CSV" or "show my saved charts". The commands are scattered over several groups (extranet analytics, extranet booking show-overview, extranet report, studio analytics, user analytics), so this skill teaches how to find them. Not for handling an individual booking, looking one up, confirming or cancelling it (wink-cli-reservations), rates, availability or promotions (wink-cli-rates), channels and affiliates as relationships, which stay with wink-cli-distribution, property content (wink-cli-property), finding suppliers, connection requests and shareable links (wink-cli-studio), or webhooks and account administration (wink-cli-settings).
license: Apache-2.0
compatibility: Requires the wink CLI on PATH and network access to the Wink Platform.
metadata:
  version: "1.0.2"
---

# wink-cli-analytics

The `wink-cli` skill applies first: sign-in, the account in force, discovery, `--dry-run` and exit codes. This skill adds only where the analytics commands are and how to shape their output. Almost everything here only reads, even when the method is `POST`.

## Job 1: find the command

There is no analytics group. Search across all groups, then read the one you pick.

```bash
wink commands --search analytics
wink commands --search overview
wink commands --search report
wink schema extranet analytics show-property-booking-analytics
```

- `extranet ...` commands act on the selected account; their help speaks of "a single property".
- `studio analytics ...` commands act on the selected account as an affiliate company (their help says "affiliate company" or "hotel"); `show-hotel-booking-analytics` takes a `<hotel>` id. Affiliate-wide siblings: `studio analytics show-booking-overview` (confirmed, pending and cancelled bookings) and `show-affiliate-booking-analytics` (same `--type`/`--units` body, "aggregated across all of the affiliate company's properties").
- `user analytics ...` commands take no account: `--account` is refused with "this operation takes no account". They cover the caller's saved charts and the sales leaderboard.

## Job 2: booking overview and a period

1. `extranet booking show-overview` returns "grouped sales metrics summarising the property's bookings for dashboard display". No options.
2. For a chosen period, `extranet analytics show-property-booking-analytics` (a `POST` that only reads): `--type` is HOUR, DAY, MONTH or YEAR and `--units` a whole number. The help does not say how the two combine into a period; read the answer and tell the user what period it covers rather than assuming "last 30 days".
3. `studio analytics show-hotel-booking-analytics <hotel>` takes the same body and converts amounts to USD, per its help.

```bash
wink extranet booking show-overview
wink extranet analytics show-property-booking-analytics --type DAY --units 30
wink studio analytics show-hotel-booking-analytics <hotel> --type MONTH --units 3
```

## Job 3: where bookings come from

`studio analytics show-bookings-by-source` gives visits, bookings, cancellations and revenue per booking source. Its help says: window capped at 90 days, revenue in USD, only attributed sources are listed, and the figures "are a floor and unverified". Pass that caveat on when you report numbers. `--period` is LAST_7_DAYS, LAST_30_DAYS or LAST_90_DAYS. Share activity (`studio analytics list-share-analytics`, "time-series line charts of share activity") is a different question, how often links are shared, not where bookings come from.

```bash
wink studio analytics show-bookings-by-source --period LAST_30_DAYS
wink studio analytics show-booking-overview
```

## Job 4: leaderboard

`user analytics search-leaderboard` needs `--type` (GLOBAL, CONTINENT, COUNTRY or CITY), `--currency-code`, `--page` and `--size`; `--grouping-identifier` narrows the level (its meaning is not stated in the help; ask the user). The answer is paged (`content`, `totalPages`); `--paginate` fetches every page. `show-leaderboard-by-owner` returns one entry for an `--owner-identifier`.

```bash
wink user analytics search-leaderboard --type COUNTRY --currency-code USD --page 0 --size 10
wink user analytics show-leaderboard-by-owner --owner-identifier <owner> --currency-code USD
```

## Job 5: tables, exports and comparing

Shape the answer with the global flags instead of copying numbers by hand: `--jq`, `--template`, `-o table --columns a,b`, `-o yaml`. The answers' fields are not listed by `wink schema` for most of these commands, so run once, look at the JSON, then write the filter; adjust the names below to the shape returned.

```bash
wink user analytics search-leaderboard --type GLOBAL --currency-code USD --page 0 --size 20 --jq '.content'
wink user analytics search-leaderboard --type GLOBAL --currency-code USD --page 0 --size 20 -o table --columns <a>,<b>
```

To compare two sources or periods, run both commands, say which period or source each answer covers, and compare only figures in the same currency (the studio ones are USD).

CSV export: `extranet report generate-property-report` takes `--report-name`, `--report-data-type` (PROPERTY, USER, BOOKING or ACCOUNT) and a body with `fieldNames` and `state`; `wink schema` shows their shape, but not which fields exist, so ask the user which fields and state they want; do not invent values. Preview it first:

```bash
wink extranet report generate-property-report --data @report.json --dry-run
```

```json
{ "reportName": "<name>", "reportDataType": "BOOKING", "fieldNames": ["<field>"], "state": "<state>" }
```

The dry-run shows a `POST` to `/extranet/report/csv` with exactly that body; the help says it "generates a CSV report" of the property's bookings and that it "excludes failed bookings", so its counts can differ from an overview; it does not say where the file goes. A single booking's PDF is a different command, `extranet booking generate-report <booking>`: per its help it streams a generated PDF of that booking's details as a file attachment, and it is not a report job.

## Job 6: saved charts

`user analytics` keeps the signed-in user's saved charts (not the account's). Read first: `list-chart-requests` returns all of them sorted by priority and gives the `<chart>` id; `show-chart-request` returns one (owner only). `list-booking-analytics` lists the booking line charts the caller created.

```bash
wink user analytics list-chart-requests
wink user analytics show-chart-request <chart>
```

Create or replace: the body needs `name` and `details` (free-form in the schema, so ask the user what the chart should show or copy `details` from `show-chart-request`); `sort` is an optional integer. `update-chart-request` is a `PUT`: send the whole body, `name` and `details` included, and leave out read-only fields the show answer carries (such as the id).

```json
{ "name": "<chart name>", "sort": 1, "details": {} }
```

```bash
wink user analytics create-chart-request --data @chart.json --dry-run
wink user analytics update-chart-request <chart> --data @chart.json --dry-run
wink user analytics remove-chart-request <chart> --dry-run
```

## Safety

Reading needs no `--yes`: none of the read commands above is destructive. This lists the destructive commands across every group and keeps the ones of this area; it surfaces them all:

```bash
wink commands --json | jq -r '.[] | select(.destructive) | .command' | grep -E 'analytics|report|chart'
```

The one in this area is `user analytics remove-chart-request` (permanently removes a saved chart, asks first). `create-chart-request` and `update-chart-request` change charts without asking, so preview them (Job 6) and say whose charts they are, the signed-in user's and not the account's, before running. `generate-property-report` has the preview shown in Job 5.

More: [references/worked-examples.md](references/worked-examples.md).
