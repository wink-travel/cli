<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet daily-rate

Daily rate operations

```text
wink extranet daily-rate [command]
```

Options:

```text
  -h, --help[=true|false]   help for daily-rate
```


## wink extranet daily-rate bulk-update-rate

Apply uniform rate and availability changes across all days in a date range for a single master rate

```text
wink extranet daily-rate bulk-update-rate <master-rate> [flags]
```

```text
Apply uniform rate and availability changes across all days in a date range for a single master rate. Use this to quickly update nightly rate, availability limits, and occupancy restrictions across multiple dates.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}/rate/bulk
```

Examples:

```text
  wink extranet daily-rate bulk-update-rate <master-rate> --data @body.json
```

Options:

```text
      --closed-on-arrival[=true|false]     field closedOnArrival of the body: true or false (required)
      --closed-on-departure[=true|false]   field closedOnDeparture of the body: true or false (required)
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
      --end-date date                      field endDate of the body: a date, YYYY-MM-DD (required)
  -h, --help[=true|false]                  help for bulk-update-rate
      --master[=true|false]                field master of the body: true or false (required)
      --max-length-of-stay number          field maxLengthOfStay of the body: a whole number
      --min-length-of-stay number          field minLengthOfStay of the body: a whole number
      --number-of-units number             field numberOfUnits of the body: a whole number
      --rate-source text                   field rateSource of the body: text (required)
      --start-date date                    field startDate of the body: a date, YYYY-MM-DD (required)
```


## wink extranet daily-rate list-channels

Returns the property's sales channels as selectable options so you can choose which one to run rate and availability tests against

```text
wink extranet daily-rate list-channels [flags]
```

```text
Returns the property's sales channels as selectable options so you can choose which one to run rate and availability tests against.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sandbox/channel/list
```

Examples:

```text
  wink extranet daily-rate list-channels
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-channels
```


## wink extranet daily-rate search

Retrieve a paginated grid of daily rates for a single master rate

```text
wink extranet daily-rate search <master-rate> [flags]
```

```text
Retrieve a paginated grid of daily rates for a single master rate. Supports filtering and pagination via the State request body.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}/rate/grid
```

Examples:

```text
  wink extranet daily-rate search <master-rate> --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
```


## wink extranet daily-rate search-descriptive-inventories

Runs a sandbox search against the selected sales channel and returns the available and unavailable rooms, with descriptive daily rate detail, so the property can verify its rates resolve correctly

```text
wink extranet daily-rate search-descriptive-inventories [flags]
```

```text
Runs a sandbox search against the selected sales channel and returns the available and unavailable rooms, with descriptive daily rate detail, so the property can verify its rates resolve correctly.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sandbox/room/list
```

Examples:

```text
  wink extranet daily-rate search-descriptive-inventories --data @body.json
```

Options:

```text
      --booking-date date      field bookingDate of the body: a date, YYYY-MM-DD
      --continent text         field continent of the body: text
      --currency text          field currency of the body: text (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for search-descriptive-inventories
      --ip-number text         field ipNumber of the body: text
      --latitude number        field latitude of the body: a number
      --longitude number       field longitude of the body: a number
      --promotion text         field promotion of the body: text
      --sell-end-date date     field sellEndDate of the body: a date, YYYY-MM-DD
      --sell-start-date date   field sellStartDate of the body: a date, YYYY-MM-DD
      --stay-end-date date     field stayEndDate of the body: a date, YYYY-MM-DD (required)
      --stay-start-date date   field stayStartDate of the body: a date, YYYY-MM-DD (required)
      --timezone text          field timezone of the body: text
```


## wink extranet daily-rate search-hotel-rates

Retrieve all daily rates across every master rate at a property for a specified date range

```text
wink extranet daily-rate search-hotel-rates [flags]
```

```text
Retrieve all daily rates across every master rate at a property for a specified date range.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/rates/dates
```

Examples:

```text
  wink extranet daily-rate search-hotel-rates --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end-date date          field endDate of the body: a date, YYYY-MM-DD (required)
  -h, --help[=true|false]      help for search-hotel-rates
      --start-date date        field startDate of the body: a date, YYYY-MM-DD (required)
```


## wink extranet daily-rate search-master-rate-rates

Retrieve all daily rates for a single master rate (room type + rate plan) over a specified date range

```text
wink extranet daily-rate search-master-rate-rates <master-rate> [flags]
```

```text
Retrieve all daily rates for a single master rate (room type + rate plan) over a specified date range.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/{masterRateIdentifier}/rates/dates
```

Examples:

```text
  wink extranet daily-rate search-master-rate-rates <master-rate> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end-date date          field endDate of the body: a date, YYYY-MM-DD (required)
  -h, --help[=true|false]      help for search-master-rate-rates
      --start-date date        field startDate of the body: a date, YYYY-MM-DD (required)
```


## wink extranet daily-rate update-list

Apply per-day rate and availability changes using an explicit list of keyed daily rate updates

```text
wink extranet daily-rate update-list [flags]
```

```text
Apply per-day rate and availability changes using an explicit list of keyed daily rate updates. Each update identifies a specific date and master rate, then applies custom changes for that day. This endpoint supports updates to deltaQuantity with idempotency keys to safely adjust inventory over time.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/rate/update
```

Examples:

```text
  wink extranet daily-rate update-list --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-list
```
