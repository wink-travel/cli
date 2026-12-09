# Worked examples

Ids are placeholders. Most commands need an account in force (see the `wink-cli` skill); the `user analytics` ones take none.

## 1. How did the property do lately

```bash
wink extranet booking show-overview
wink extranet analytics show-property-booking-analytics --type DAY --units 30
```

Run the overview first; it needs no options. Then the period answer. Look at the returned JSON before quoting figures, and state the period the answer reports; the help does not define how `--type` and `--units` combine.

## 2. Where do bookings come from, as a table

```bash
wink studio analytics show-bookings-by-source --period LAST_30_DAYS
```

Read the shape, then pick the fields for `-o table --columns <a>,<b>` or a `--jq` filter. Tell the user the figures are a floor and unverified and that only attributed sources are listed (both from the command's help).

## 3. Rank against others

```bash
wink user analytics search-leaderboard --type COUNTRY --currency-code USD --page 0 --size 10
wink user analytics show-leaderboard-by-owner --owner-identifier <owner> --currency-code USD
```

The first gives a page of `content`; add `--paginate` for all pages. The second returns one entry for the owner; both are `POST` requests, but per the `--dry-run` preview they carry only the search body.
