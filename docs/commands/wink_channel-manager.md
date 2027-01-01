<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink channel-manager

Channel manager operations

```text
wink channel-manager [command]
```

Options:

```text
  -h, --help[=true|false]   help for channel-manager
```


## wink channel-manager list-properties

Returns a page of the properties your channel-manager account is connected to

```text
wink channel-manager list-properties [flags]
```

```text
Returns a page of the properties your channel-manager account is connected to. Page is zero-based and size is capped at 100 records per page.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/list
```

Examples:

```text
  wink channel-manager list-properties
```

Options:

```text
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for list-properties
      --page number             query parameter page: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             query parameter size: a whole number
```


## wink channel-manager list-property-bookings

Returns all bookings for the given property last updated between startDate and endDate (not booking creation date - a booking created before startDate but modified within the window, e.g. cancelled, is included); when endDate is omitted it defaults to startDate plus one day

```text
wink channel-manager list-property-bookings <property> [flags]
```

```text
Returns all bookings for the given property last updated between startDate and endDate (not booking creation date - a booking created before startDate but modified within the window, e.g. cancelled, is included); when endDate is omitted it defaults to startDate plus one day.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/{propertyIdentifier}/booking/list
```

Examples:

```text
  wink channel-manager list-property-bookings <property> --start-date <start-date>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end-date time          query parameter endDate: a date and time, such as 2026-01-31T09:30:00Z
  -h, --help[=true|false]      help for list-property-bookings
      --start-date time        query parameter startDate: a date and time, such as 2026-01-31T09:30:00Z (required)
```


## wink channel-manager ping

Health-check endpoint that validates your credentials and returns the API version plus your account's name and status

```text
wink channel-manager ping [flags]
```

```text
Health-check endpoint that validates your credentials and returns the API version plus your account's name and status.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/ping
```

Examples:

```text
  wink channel-manager ping
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for ping
```


## wink channel-manager show-property

Returns the given property's details together with its full list of room-level master rates

```text
wink channel-manager show-property <property> [flags]
```

```text
Returns the given property's details together with its full list of room-level master rates.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/{propertyIdentifier}
```

Examples:

```text
  wink channel-manager show-property <property>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-property
```


## wink channel-manager show-property-booking

Returns the single booking identified by the given booking ID for the given property

```text
wink channel-manager show-property-booking <booking> [flags]
```

```text
Returns the single booking identified by the given booking ID for the given property.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/{propertyIdentifier}/booking/{bookingIdentifier}
```

Examples:

```text
  wink channel-manager show-property-booking <booking> --property <property>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-property-booking
      --property string        property of the path
```


## wink channel-manager show-property-room-rates

Returns the room rate plus every daily rate and availability entry for the given property and master rate within the requested startDate-to-endDate range

```text
wink channel-manager show-property-room-rates <master-rate> [flags]
```

```text
Returns the room rate plus every daily rate and availability entry for the given property and master rate within the requested startDate-to-endDate range.

GET /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/{propertyIdentifier}/master-rate/{masterRateIdentifier}
```

Examples:

```text
  wink channel-manager show-property-room-rates <master-rate> --property <property> --start-date <start-date> --end-date <end-date>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end-date date          query parameter endDate: a date, YYYY-MM-DD (required)
  -h, --help[=true|false]      help for show-property-room-rates
      --property string        property of the path
      --start-date date        query parameter startDate: a date, YYYY-MM-DD (required)
```


## wink channel-manager update-rates

Bulk-updates daily price, availability and stay restrictions for the given property and master rate over a date range; amount is optional, so the call can adjust quantity alone, and currency defaults to the property's currency when omitted

```text
wink channel-manager update-rates <master-rate> [flags]
```

```text
Bulk-updates daily price, availability and stay restrictions for the given property and master rate over a date range; amount is optional, so the call can adjust quantity alone, and currency defaults to the property's currency when omitted.

PUT /supply/managing-entity/{managingEntityIdentifier}/channel-manager/property/{propertyIdentifier}/master-rate/{masterRateIdentifier}
```

Examples:

```text
  wink channel-manager update-rates <master-rate> --property <property> --data @body.json
```

Options:

```text
      --amount number                      field amount of the body: a number
      --closed-on-arrival[=true|false]     field closedOnArrival of the body: true or false
      --closed-on-departure[=true|false]   field closedOnDeparture of the body: true or false
      --currency-code text                 field currencyCode of the body: text
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
      --end-date date                      field endDate of the body: a date, YYYY-MM-DD (required)
  -h, --help[=true|false]                  help for update-rates
      --master[=true|false]                field master of the body: true or false
      --max-length-of-stay number          field maxLengthOfStay of the body: a whole number
      --max-occupancy number               field maxOccupancy of the body: a whole number
      --min-length-of-stay number          field minLengthOfStay of the body: a whole number
      --min-occupancy number               field minOccupancy of the body: a whole number
      --property string                    property of the path
      --quantity number                    field quantity of the body: a whole number
      --start-date date                    field startDate of the body: a date, YYYY-MM-DD (required)
```
