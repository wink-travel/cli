<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink user analytics

Analytics operations

```text
wink user analytics [command]
```

Options:

```text
  -h, --help[=true|false]   help for analytics
```


## wink user analytics create-chart-request

Creates and persists a new analytics chart owned by the authenticated user with the specified name, sort priority, and visualization configuration

```text
wink user analytics create-chart-request [flags]
```

```text
Creates and persists a new analytics chart owned by the authenticated user with the specified name, sort priority, and visualization configuration. The chart must be filtered on a hotel or account the caller may read analytics of, or on the caller; a chart without such a filter, or with a filter on anything else, is refused unless the caller is a platform administrator.

POST /api/chart
```

Examples:

```text
  wink user analytics create-chart-request --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-chart-request
      --name text              field name of the body: text (required)
      --sort number            field sort of the body: a whole number
```


## wink user analytics list-booking-analytics

Returns all booking line charts the authenticated caller has created

```text
wink user analytics list-booking-analytics [flags]
```

```text
Returns all booking line charts the authenticated caller has created. A saved chart whose hotel, account or user filter the caller may no longer chart, or that has no such filter, is left out.

GET /api/analytics/booking/list
```

Examples:

```text
  wink user analytics list-booking-analytics
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-booking-analytics
```


## wink user analytics list-chart-requests

Returns a list of all analytics charts saved by the authenticated user, sorted by sort priority

```text
wink user analytics list-chart-requests [flags]
```

```text
Returns a list of all analytics charts saved by the authenticated user, sorted by sort priority.

GET /api/chart/list
```

Examples:

```text
  wink user analytics list-chart-requests
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-chart-requests
```


## wink user analytics remove-chart-request

Permanently removes a saved analytics chart by its identifier

```text
wink user analytics remove-chart-request <chart> [flags]
```

```text
Permanently removes a saved analytics chart by its identifier. Only the chart's owner can delete it. Returns a confirmation with success status.

DELETE /api/chart/{chartIdentifier}
```

Examples:

```text
  wink user analytics remove-chart-request <chart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-chart-request
```


## wink user analytics search-booking-analytics

Returns a paginated, filterable grid of the caller's saved booking line charts

```text
wink user analytics search-booking-analytics [flags]
```

```text
Returns a paginated, filterable grid of the caller's saved booking line charts. A saved chart whose hotel, account or user filter the caller may no longer chart, or that has no such filter, is left out.

POST /api/analytics/booking/grid
```

Examples:

```text
  wink user analytics search-booking-analytics --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-booking-analytics
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
```


## wink user analytics search-leaderboard

Return a paged sales leaderboard scoped to a geographic level such as continent, country or city

```text
wink user analytics search-leaderboard [flags]
```

```text
Return a paged sales leaderboard scoped to a geographic level such as continent, country or city.

POST /api/analytics/leaderboard/list
```

Examples:

```text
  wink user analytics search-leaderboard --data @body.json
```

Options:

```text
      --currency-code text         field currencyCode of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
      --grouping-identifier text   field groupingIdentifier of the body: text
  -h, --help[=true|false]          help for search-leaderboard
      --page number                field page of the body: a whole number (required)
      --paginate[=true|false]      fetch every page of the list and merge them into one
      --size number                field size of the body: a whole number (required)
      --type text                  field type of the body: text; one of GLOBAL, CONTINENT, COUNTRY, CITY (required)
```


## wink user analytics show-chart-request

Retrieves a single analytics chart by its identifier

```text
wink user analytics show-chart-request <chart> [flags]
```

```text
Retrieves a single analytics chart by its identifier. Access is restricted to the chart's owner.

GET /api/chart/{chartIdentifier}
```

Examples:

```text
  wink user analytics show-chart-request <chart>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-chart-request
```


## wink user analytics show-leaderboard-by-owner

Return the single leaderboard entry for one specific affiliate owner

```text
wink user analytics show-leaderboard-by-owner [flags]
```

```text
Return the single leaderboard entry for one specific affiliate owner.

POST /api/analytics/leaderboard
```

Examples:

```text
  wink user analytics show-leaderboard-by-owner --data @body.json
```

Options:

```text
      --currency-code text      field currencyCode of the body: text (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for show-leaderboard-by-owner
      --owner-identifier text   field ownerIdentifier of the body: text (required)
```


## wink user analytics update-chart-request

Updates an existing analytics chart with a new name, sort priority, or visualization configuration

```text
wink user analytics update-chart-request <chart> [flags]
```

```text
Updates an existing analytics chart with a new name, sort priority, or visualization configuration. Only the chart's owner can update it. The same filter rules as for creating a chart apply.

PUT /api/chart/{chartIdentifier}
```

Examples:

```text
  wink user analytics update-chart-request <chart> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-chart-request
      --name text              field name of the body: text (required)
      --sort number            field sort of the body: a whole number
```
