<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet analytics

Analytics operations

```text
wink extranet analytics [command]
```

Options:

```text
  -h, --help[=true|false]   help for analytics
```


## wink extranet analytics show-property-booking-analytics

Computes comprehensive booking and revenue analytics for a single property over the specified time period, including booking counts, cancellations, and revenue by service type

```text
wink extranet analytics show-property-booking-analytics [flags]
```

```text
Computes comprehensive booking and revenue analytics for a single property over the specified time period, including booking counts, cancellations, and revenue by service type.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/booking/analytics
```

Examples:

```text
  wink extranet analytics show-property-booking-analytics --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-property-booking-analytics
      --type text              field type of the body: text; one of HOUR, DAY, MONTH, YEAR (required)
      --units number           field units of the body: a whole number
```
