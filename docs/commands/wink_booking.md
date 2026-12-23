<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink booking

Bookings of the property, in short

```text
wink booking [command]
```

Options:

```text
  -h, --help[=true|false]   help for booking
```


## wink booking cancel

Cancel a booking on behalf of the property

```text
wink booking cancel <booking> [flags]
```

```text
Cancel a booking on behalf of the property.

A shortcut for "wink extranet booking cancel-hotel-booking": the same request, and the same question before anything that is hard to undo.

Cancels the booking on behalf of the property, recording the supplied cancellation detail and the acting user.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/cancel
```

Examples:

```text
  wink booking cancel <booking> --data @body.json
```

Options:

```text
      --cancellation-type text   field cancellationType of the body: text; one of DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT, DISCRETIONARY (required)
      --data string              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for cancel
      --reason text              field reason of the body: text (required)
```


## wink booking get

Show one booking of the property

```text
wink booking get <booking> [flags]
```

```text
Show one booking of the property.

A shortcut for "wink extranet booking show-hotel-booking": the same request, and the same question before anything that is hard to undo.

Returns a single booking owned by the property, throwing 404 if no matching booking exists for the given identifiers.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}
```

Examples:

```text
  wink booking get <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for get
```


## wink booking list

List the bookings of the property, by state or by traveler

```text
wink booking list [flags]
```

```text
List the bookings of the property, by state or by traveler.

A shortcut for "wink extranet booking list-hotel-bookings": the same request, and the same question before anything that is hard to undo.

Returns a paginated list of bookings for the property, filterable by booking state and a free-text search on traveler email or name.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/list
```

Examples:

```text
  wink booking list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
      --max-results number     query parameter maxResults: a whole number
      --page-number number     query parameter pageNumber: a whole number
      --search text            query parameter search: text
      --state text             query parameter state: text; one of PAST, PRESENT, FUTURE, CANCELLED, CANCELLED_BY_GUEST, CANCELLED_BY_HOTEL, CANCELLED_BY_ENGINE, ACTIVE
```


## wink booking resend-confirmation

Send the confirmation email of a booking to the traveler again

```text
wink booking resend-confirmation <booking> [flags]
```

```text
Send the confirmation email of a booking to the traveler again.

A shortcut for "wink extranet booking resend-confirmation-email": the same request, and the same question before anything that is hard to undo.

Re-sends the booking confirmation email to the traveler in the default language.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/resend
```

Examples:

```text
  wink booking resend-confirmation <booking>
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for resend-confirmation
```
