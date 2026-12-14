<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio analytics

Analytics operations

```text
wink studio analytics [command]
```

Options:

```text
  -h, --help[=true|false]   help for analytics
```


## wink studio analytics list-share-analytics

Returns time-series line charts of share activity for the given managing entity; requires ANALYTICS:READ permission

```text
wink studio analytics list-share-analytics [flags]
```

```text
Returns time-series line charts of share activity for the given managing entity; requires ANALYTICS:READ permission.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/shares/list
```

Examples:

```text
  wink studio analytics list-share-analytics
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-share-analytics
```


## wink studio analytics show-account-link-share-analytics

Returns the managing entity's account link clicks, views and Book Now bookings over the last 7, 30 or 90 days, optionally narrowed to one destination: IBE is the clicks that opened the booking engine (Book Now), BIO is Link-in-bio, ANY is both

```text
wink studio analytics show-account-link-share-analytics [flags]
```

```text
Returns the managing entity's account link clicks, views and Book Now bookings over the last 7, 30 or 90 days, optionally narrowed to one destination: IBE is the clicks that opened the booking engine (Book Now), BIO is Link-in-bio, ANY is both. Clicks recorded before links were tracked per entity (2026-10-06) cannot be attributed to the account link and are not included under any destination. Link-in-bio is not a booking source, so BIO reports no bookings; requires ANALYTICS:READ permission.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/shares/account-link
```

Examples:

```text
  wink studio analytics show-account-link-share-analytics
```

Options:

```text
      --destination text       query parameter destination: text; one of ANY, IBE, BIO
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-account-link-share-analytics
      --period text            query parameter period: text; one of LAST_7_DAYS, LAST_30_DAYS, LAST_90_DAYS
```


## wink studio analytics show-affiliate-booking-analytics

Computes comprehensive booking and revenue analytics aggregated across all of the affiliate company's properties over the specified period

```text
wink studio analytics show-affiliate-booking-analytics [flags]
```

```text
Computes comprehensive booking and revenue analytics aggregated across all of the affiliate company's properties over the specified period.

POST /api/managing-entity/{managingEntityIdentifier}/studio/booking/analytics
```

Examples:

```text
  wink studio analytics show-affiliate-booking-analytics --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-affiliate-booking-analytics
      --type text              field type of the body: text; one of HOUR, DAY, MONTH, YEAR (required)
      --units number           field units of the body: a whole number
```


## wink studio analytics show-aggregate-share-analytics

Returns the aggregate, lifetime share metrics for the given managing entity; requires ANALYTICS:READ permission

```text
wink studio analytics show-aggregate-share-analytics [flags]
```

```text
Returns the aggregate, lifetime share metrics for the given managing entity; requires ANALYTICS:READ permission.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/shares/lifetime
```

Examples:

```text
  wink studio analytics show-aggregate-share-analytics
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-aggregate-share-analytics
```


## wink studio analytics show-booking-overview

Returns aggregated sales metrics summarizing the affiliate company's current booking status, including confirmed, pending, and cancelled bookings

```text
wink studio analytics show-booking-overview [flags]
```

```text
Returns aggregated sales metrics summarizing the affiliate company's current booking status, including confirmed, pending, and cancelled bookings.

GET /api/managing-entity/{managingEntityIdentifier}/studio/booking/overview
```

Examples:

```text
  wink studio analytics show-booking-overview
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-booking-overview
```


## wink studio analytics show-bookings-by-source

Returns visits, bookings, cancellations and revenue per booking source (LINK, BOOK\_NOW\_LINK, EMBED\_REDIRECT, EMBED\_MODAL, MCP\_AGENT, WINKLINKS) over the last 7, 30 or 90 days; requires ANALYTICS:READ permission

```text
wink studio analytics show-bookings-by-source [flags]
```

```text
Returns visits, bookings, cancellations and revenue per booking source (LINK, BOOK_NOW_LINK, EMBED_REDIRECT, EMBED_MODAL, MCP_AGENT, WINKLINKS) over the last 7, 30 or 90 days; requires ANALYTICS:READ permission. The path managing entity is the source owner, and what that means differs per source: the link's owner for LINK, the account for BOOK_NOW_LINK, the hotel's managing entity for EMBED_REDIRECT, the customization's owner for EMBED_MODAL and MCP_AGENT, and the WinkLinks page's account for WINKLINKS. Only attributed sources are listed: DIRECT and unstamped bookings carry no source owner and cannot be reached per owner without a full scan, so a screen compares the attributed total with the existing booking analytics total. The figures are a floor and unverified, because a source claim is unauthenticated within a hotel. The window is capped at 90 days and revenue is in USD. attributionSince is the moment bookings started carrying a source; it is null when tracking is off, and earlier bookings are not attributed.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/bookings/by-source
```

Examples:

```text
  wink studio analytics show-bookings-by-source
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-bookings-by-source
      --period text            query parameter period: text; one of LAST_7_DAYS, LAST_30_DAYS, LAST_90_DAYS
```


## wink studio analytics show-hotel-booking-analytics

Computes booking and revenue analytics for a single hotel over the specified period, with amounts converted to USD

```text
wink studio analytics show-hotel-booking-analytics <hotel> [flags]
```

```text
Computes booking and revenue analytics for a single hotel over the specified period, with amounts converted to USD.

POST /api/managing-entity/{managingEntityIdentifier}/studio/hotel/{hotelIdentifier}/booking/analytics
```

Examples:

```text
  wink studio analytics show-hotel-booking-analytics <hotel> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-hotel-booking-analytics
      --type text              field type of the body: text; one of HOUR, DAY, MONTH, YEAR (required)
      --units number           field units of the body: a whole number
```


## wink studio analytics show-transactional-url-share-analytics

Returns one shareable link's clicks and shares over the last 7, 30 or 90 days: totals, a daily chart, shares by platform, and the top referrers and countries; requires ANALYTICS:READ permission

```text
wink studio analytics show-transactional-url-share-analytics <transactional-url> [flags]
```

```text
Returns one shareable link's clicks and shares over the last 7, 30 or 90 days: totals, a daily chart, shares by platform, and the top referrers and countries; requires ANALYTICS:READ permission. Events are matched to the managing entity as well as the link, so another account's link reads as empty. Views are not included: a link opened directly records a click and no view, so the two cannot be compared. Clicks and shares recorded before links were tracked individually are not attributed to any link.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/shares/transactional-url/{transactionalUrlIdentifier}
```

Examples:

```text
  wink studio analytics show-transactional-url-share-analytics <transactional-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-transactional-url-share-analytics
      --period text            query parameter period: text; one of LAST_7_DAYS, LAST_30_DAYS, LAST_90_DAYS
```


## wink studio analytics show-transactional-url-sparklines

Returns the daily clicks of every shareable link the managing entity owns over the last 7, 30 or 90 days, keyed by link, in one response so a list of links needs one request, not one per link

```text
wink studio analytics show-transactional-url-sparklines [flags]
```

```text
Returns the daily clicks of every shareable link the managing entity owns over the last 7, 30 or 90 days, keyed by link, in one response so a list of links needs one request, not one per link. Each series has one point per day of the window, oldest first, zero on a day without a click. A link with no click in the window is absent: draw it flat. Shares and views are not counted. Requires ANALYTICS:READ permission.

GET /api/managing-entity/{managingEntityIdentifier}/studio/analytics/shares/transactional-url/sparklines
```

Examples:

```text
  wink studio analytics show-transactional-url-sparklines
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-transactional-url-sparklines
      --period text            query parameter period: text; one of LAST_7_DAYS, LAST_30_DAYS, LAST_90_DAYS
```
