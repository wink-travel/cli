<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet booking

Booking operations

```text
wink extranet booking [command]
```

Options:

```text
  -h, --help[=true|false]   help for booking
```


## wink extranet booking cancel-hotel-booking

Cancels the booking on behalf of the property, recording the supplied cancellation detail and the acting user

```text
wink extranet booking cancel-hotel-booking <booking> [flags]
```

```text
Cancels the booking on behalf of the property, recording the supplied cancellation detail and the acting user.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/cancel
```

Examples:

```text
  wink extranet booking cancel-hotel-booking <booking> --data @body.json
```

Options:

```text
      --cancellation-type text   field cancellationType of the body: text; one of DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT, DISCRETIONARY (required)
      --data string              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for cancel-hotel-booking
      --reason text              field reason of the body: text (required)
```


## wink extranet booking generate-report

Streams a generated PDF report of the booking's details as a file attachment

```text
wink extranet booking generate-report <booking> [flags]
```

```text
Streams a generated PDF report of the booking's details as a file attachment.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/report/pdf
```

Examples:

```text
  wink extranet booking generate-report <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for generate-report
```


## wink extranet booking is-cancellable

Reports whether the booking (or its group) can still be cancelled by the property, taking cancellation policy and timing into account

```text
wink extranet booking is-cancellable <booking> [flags]
```

```text
Reports whether the booking (or its group) can still be cancelled by the property, taking cancellation policy and timing into account.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/cancellable
```

Examples:

```text
  wink extranet booking is-cancellable <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for is-cancellable
```


## wink extranet booking list-active-affiliates

Returns the distinct affiliates (and their channel type) that have driven bookings to the property as key/value pairs, useful for building filter dropdowns

```text
wink extranet booking list-active-affiliates [flags]
```

```text
Returns the distinct affiliates (and their channel type) that have driven bookings to the property as key/value pairs, useful for building filter dropdowns.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/owner/list
```

Examples:

```text
  wink extranet booking list-active-affiliates
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-active-affiliates
```


## wink extranet booking list-active-master-rates

Returns the distinct master rates that have been booked at the property as key/value pairs, useful for building filter dropdowns over your dataset

```text
wink extranet booking list-active-master-rates [flags]
```

```text
Returns the distinct master rates that have been booked at the property as key/value pairs, useful for building filter dropdowns over your dataset.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/roomrate/list
```

Examples:

```text
  wink extranet booking list-active-master-rates
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-active-master-rates
```


## wink extranet booking list-hotel-bookings

Returns a paginated list of bookings for the property, filterable by booking state and a free-text search on traveler email or name

```text
wink extranet booking list-hotel-bookings [flags]
```

```text
Returns a paginated list of bookings for the property, filterable by booking state and a free-text search on traveler email or name.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/list
```

Examples:

```text
  wink extranet booking list-hotel-bookings
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-hotel-bookings
      --max-results number     query parameter maxResults: a whole number
      --page-number number     query parameter pageNumber: a whole number
      --search text            query parameter search: text
      --state text             query parameter state: text; one of PAST, PRESENT, FUTURE, CANCELLED, CANCELLED_BY_GUEST, CANCELLED_BY_HOTEL, CANCELLED_BY_ENGINE, ACTIVE
```


## wink extranet booking request-refund

Submits a property-initiated request for a partial refund of funds attributed to the property; the request is queued for admin approval rather than refunded immediately

```text
wink extranet booking request-refund <booking> [flags]
```

```text
Submits a property-initiated request for a partial refund of funds attributed to the property; the request is queued for admin approval rather than refunded immediately.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/request-refund
```

Examples:

```text
  wink extranet booking request-refund <booking> --data @body.json
```

Options:

```text
      --cancel-on-refund text   field cancelOnRefund of the body: text; one of NONE, CANCEL_ON_SUCCESSFUL_REFUND, CANCEL_REGARDLESS (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --description text        field description of the body: text (required)
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for request-refund
      --type text               field type of the body: text; one of DUPLICATE, FRAUDULENT, REQUESTED_BY_CUSTOMER, GUEST_COMPLAINT, GUEST_BOOKED_INCORRECT_DATE, GUEST_SICK, OVERBOOKING, EMERGENCY, FLIGHT_CANCELLED, DEATH_IN_FAMILY, OTHER, EXPIRED_UNCAPTURED_CHARGE, AVAILABILITY_CHECK_FAILED (required)
```


## wink extranet booking resend-confirmation-email

Re-sends the booking confirmation email to the traveler in the default language

```text
wink extranet booking resend-confirmation-email <booking> [flags]
```

```text
Re-sends the booking confirmation email to the traveler in the default language.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}/resend
```

Examples:

```text
  wink extranet booking resend-confirmation-email <booking> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for resend-confirmation-email
```


## wink extranet booking respond-to-review

Lets a hotelier post a public reply to a guest review for the given managing entity, attributing the response to the authenticated user

```text
wink extranet booking respond-to-review <review> [flags]
```

```text
Lets a hotelier post a public reply to a guest review for the given managing entity, attributing the response to the authenticated user.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/review/{reviewIdentifier}/response
```

Examples:

```text
  wink extranet booking respond-to-review <review> --data @body.json
```

Options:

```text
      --approved-image[=true|false]   field approvedImage of the body: true or false (required)
      --approved-text[=true|false]    field approvedText of the body: true or false (required)
      --data string                   the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for respond-to-review
      --response-from-hotel text      field responseFromHotel of the body: text (required)
```


## wink extranet booking search-hotel-bookings

Returns a page of bookings driven by a rich filter/sort state payload, automatically scoped to the property and excluding failed bookings

```text
wink extranet booking search-hotel-bookings [flags]
```

```text
Returns a page of bookings driven by a rich filter/sort state payload, automatically scoped to the property and excluding failed bookings.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/booking/grid
```

Examples:

```text
  wink extranet booking search-hotel-bookings --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-hotel-bookings
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
```


## wink extranet booking show-hotel-booking

Returns a single booking owned by the property, throwing 404 if no matching booking exists for the given identifiers

```text
wink extranet booking show-hotel-booking <booking> [flags]
```

```text
Returns a single booking owned by the property, throwing 404 if no matching booking exists for the given identifiers.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/{bookingIdentifier}
```

Examples:

```text
  wink extranet booking show-hotel-booking <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-hotel-booking
```


## wink extranet booking show-overview

Returns grouped sales metrics summarising the property's bookings for dashboard display

```text
wink extranet booking show-overview [flags]
```

```text
Returns grouped sales metrics summarising the property's bookings for dashboard display.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/booking/overview
```

Examples:

```text
  wink extranet booking show-overview
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-overview
```
