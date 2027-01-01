<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink user booking

Booking operations

```text
wink user booking [command]
```

Options:

```text
  -h, --help[=true|false]   help for booking
```


## wink user booking cancel

Cancels a single booking on behalf of the authenticated traveler, applying the cancellation policy and any resulting refund

```text
wink user booking cancel <booking> [flags]
```

```text
Cancels a single booking on behalf of the authenticated traveler, applying the cancellation policy and any resulting refund. The cancellation detail captures the reason; its type must be CANCELLATION.

PATCH /api/booking/{bookingIdentifier}
```

Examples:

```text
  wink user booking cancel <booking> --data @body.json
```

Options:

```text
      --cancellation-type text   field cancellationType of the body: text; one of DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT, DISCRETIONARY (required)
      --data string              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for cancel
      --reason text              field reason of the body: text (required)
```


## wink user booking cancel-group-booking

Cancels every booking under a group identifier, or only those for a specific hotel when hotelIdentifier is supplied

```text
wink user booking cancel-group-booking <group> [flags]
```

```text
Cancels every booking under a group identifier, or only those for a specific hotel when hotelIdentifier is supplied. Returns the cancelled bookings, or an empty list when all were already cancelled. The cancellation type must be CANCELLATION.

PATCH /api/booking/group/{groupIdentifier}
```

Examples:

```text
  wink user booking cancel-group-booking <group> --data @body.json
```

Options:

```text
      --cancellation-type text   field cancellationType of the body: text; one of DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT, DISCRETIONARY (required)
      --data string              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for cancel-group-booking
      --hotel-identifier text    query parameter hotelIdentifier: text
      --reason text              field reason of the body: text (required)
```


## wink user booking list

Returns a page of all bookings belonging to the authenticated user, controlled by the page and size query parameters

```text
wink user booking list [flags]
```

```text
Returns a page of all bookings belonging to the authenticated user, controlled by the page and size query parameters.

GET /api/booking/list
```

Examples:

```text
  wink user booking list
```

Options:

```text
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for list
      --page number             query parameter page: a whole number
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --size number             query parameter size: a whole number
```


## wink user booking list-by-group-id

Returns every booking the authenticated user holds under a single group identifier, such as a multi-room or multi-property reservation

```text
wink user booking list-by-group-id <group> [flags]
```

```text
Returns every booking the authenticated user holds under a single group identifier, such as a multi-room or multi-property reservation.

GET /api/booking/group/{groupIdentifier}
```

Examples:

```text
  wink user booking list-by-group-id <group>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-by-group-id
```


## wink user booking list-by-review-state

Returns the authenticated user's bookings filtered by review status, for example those still needing a guest review

```text
wink user booking list-by-review-state [flags]
```

```text
Returns the authenticated user's bookings filtered by review status, for example those still needing a guest review.

GET /api/booking/review/list
```

Examples:

```text
  wink user booking list-by-review-state
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-by-review-state
      --state text             query parameter state: text; one of NEEDS_REVIEW, REVIEWED
```


## wink user booking list-by-state

Returns the authenticated user's bookings filtered by temporal state, such as FUTURE or PAST stays

```text
wink user booking list-by-state [flags]
```

```text
Returns the authenticated user's bookings filtered by temporal state, such as FUTURE or PAST stays.

GET /api/booking/state
```

Examples:

```text
  wink user booking list-by-state
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-by-state
      --state text             query parameter state: text; one of PAST, PRESENT, FUTURE, CANCELLED, CANCELLED_BY_GUEST, CANCELLED_BY_HOTEL, CANCELLED_BY_ENGINE, ACTIVE
```


## wink user booking list-by-transaction-id

Returns the authenticated user's bookings tied to a given Stripe checkout session identifier, useful for reconciling a single payment that produced multiple bookings

```text
wink user booking list-by-transaction-id <stripe-session> [flags]
```

```text
Returns the authenticated user's bookings tied to a given Stripe checkout session identifier, useful for reconciling a single payment that produced multiple bookings. A session that belongs to another user returns an empty list, the same as an unknown session.

GET /api/booking/tx/{stripeSessionIdentifier}
```

Examples:

```text
  wink user booking list-by-transaction-id <stripe-session>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-by-transaction-id
```


## wink user booking preview-group-refund

Read-only preview of the refund for cancelling a group booking, optionally scoped to one hotel, reporting per-booking refundability and the aggregate

```text
wink user booking preview-group-refund <group> [flags]
```

```text
Read-only preview of the refund for cancelling a group booking, optionally scoped to one hotel, reporting per-booking refundability and the aggregate. Nothing is cancelled.

GET /api/booking/group/{groupIdentifier}/refund-preview
```

Examples:

```text
  wink user booking preview-group-refund <group>
```

Options:

```text
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for preview-group-refund
      --hotel-identifier text   query parameter hotelIdentifier: text
```


## wink user booking preview-refund

Read-only preview of the refund and cancellation policy for cancelling a single booking, so the traveler is informed before confirming

```text
wink user booking preview-refund <booking> [flags]
```

```text
Read-only preview of the refund and cancellation policy for cancelling a single booking, so the traveler is informed before confirming. Nothing is cancelled.

GET /api/booking/{bookingIdentifier}/refund-preview
```

Examples:

```text
  wink user booking preview-refund <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for preview-refund
```


## wink user booking resend-confirmation-email

Re-sends the confirmation email for the given booking to the authenticated traveler

```text
wink user booking resend-confirmation-email <booking> [flags]
```

```text
Re-sends the confirmation email for the given booking to the authenticated traveler. Accepts an empty request body.

PATCH /api/booking/{bookingIdentifier}/resend
```

Examples:

```text
  wink user booking resend-confirmation-email <booking> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for resend-confirmation-email
```


## wink user booking search

Returns a page of the authenticated user's bookings matching the supplied query state, excluding failed bookings

```text
wink user booking search [flags]
```

```text
Returns a page of the authenticated user's bookings matching the supplied query state, excluding failed bookings.

POST /api/booking/grid
```

Examples:

```text
  wink user booking search --data @body.json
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


## wink user booking show

Returns a single booking owned by the authenticated user, looked up by its booking identifier

```text
wink user booking show <booking> [flags]
```

```text
Returns a single booking owned by the authenticated user, looked up by its booking identifier. Responds 404 when no matching booking exists for the user.

GET /api/booking/{bookingIdentifier}
```

Examples:

```text
  wink user booking show <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
