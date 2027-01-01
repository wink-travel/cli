<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink travel-agent booking

Booking operations

```text
wink travel-agent booking [command]
```

Options:

```text
  -h, --help[=true|false]   help for booking
```


## wink travel-agent booking cancel

(deprecated) Cancels the agency's booking using the supplied cancellation reason and returns the updated booking once processing completes

```text
wink travel-agent booking cancel <booking> [flags]
```

```text
Deprecated by the platform.

Cancels the agency's booking using the supplied cancellation reason and returns the updated booking once processing completes. Only an agency that both acquired and disburses the payment may use a cancellation type other than CANCELLATION.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/CancelBooking` gRPC rpc instead, which requires an idempotency key.

PATCH /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/{bookingIdentifier}
```

Examples:

```text
  wink travel-agent booking cancel <booking> --data @body.json
```

Options:

```text
      --cancellation-type text   field cancellationType of the body: text; one of DUPLICATE, CANCELLATION, NO_SHOW, CC_INVALID, CC_INSUFFICIENT, DISCRETIONARY (required)
      --data string              the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]     show the request that would be sent, and send nothing
  -h, --help[=true|false]        help for cancel
      --reason text              field reason of the body: text (required)
```


## wink travel-agent booking create-agent-booking

(deprecated) Books inventory on behalf of the agent identified by the managing entity, debiting their TripPay balance for the booking amount and returning the resulting confirmations

```text
wink travel-agent booking create-agent-booking [flags]
```

```text
Deprecated by the platform.

Books inventory on behalf of the agent identified by the managing entity, debiting their TripPay balance for the booking amount and returning the resulting confirmations.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/CreateBooking` gRPC rpc instead, which requires an idempotency key so a retry cannot double-book and double-debit.

POST /api/managing-entity/{managingEntityIdentifier}/booking/agent
```

Examples:

```text
  wink travel-agent booking create-agent-booking --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --display-currency text   field displayCurrency of the body: text (required)
      --display-language text   field displayLanguage of the body: text (required)
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for create-agent-booking
      --source-url text         field sourceUrl of the body: text (required)
      --trace-id text           field traceId of the body: text
```


## wink travel-agent booking immediate-group-refund

(deprecated) Issue an immediate full refund for all bookings in a group facilitated by the agency, with no time limit

```text
wink travel-agent booking immediate-group-refund <group> [flags]
```

```text
Deprecated by the platform.

Issue an immediate full refund for all bookings in a group facilitated by the agency, with no time limit. The platform fee is refunded too, whatever the date. A booking the agency did not both acquire and disburse comes back with an error.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/RefundBookings` gRPC rpc instead, which requires an idempotency key so a retry cannot refund the group twice.

PATCH /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/group/{groupIdentifier}/immediate-refund
```

Examples:

```text
  wink travel-agent booking immediate-group-refund <group> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --description text       field description of the body: text (required)
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for immediate-group-refund
```


## wink travel-agent booking immediate-refund

(deprecated) Issue an immediate full refund for a single agency booking, with no time limit

```text
wink travel-agent booking immediate-refund <booking> [flags]
```

```text
Deprecated by the platform.

Issue an immediate full refund for a single agency booking, with no time limit. The platform fee is refunded too, whatever the date. Only for the booking's own agency, when it both acquired and disburses the payment.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/RefundBooking` gRPC rpc instead, which requires an idempotency key so a retry cannot refund twice.

PATCH /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/{bookingIdentifier}/immediate-refund
```

Examples:

```text
  wink travel-agent booking immediate-refund <booking> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --description text       field description of the body: text (required)
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for immediate-refund
```


## wink travel-agent booking resend-confirmation-email

(deprecated) Re-sends the booking confirmation email to the traveler for the agency's booking

```text
wink travel-agent booking resend-confirmation-email <booking> [flags]
```

```text
Deprecated by the platform.

Re-sends the booking confirmation email to the traveler for the agency's booking.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/ResendConfirmation` gRPC rpc instead.

PATCH /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/{bookingIdentifier}/resend
```

Examples:

```text
  wink travel-agent booking resend-confirmation-email <booking> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for resend-confirmation-email
```


## wink travel-agent booking search

(deprecated) Returns a paginated, filterable grid of bookings the agency facilitated, excluding failed bookings

```text
wink travel-agent booking search [flags]
```

```text
Deprecated by the platform.

Returns a paginated, filterable grid of bookings the agency facilitated, excluding failed bookings.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/SearchBookings` gRPC rpc instead.

POST /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/grid
```

Examples:

```text
  wink travel-agent booking search --data @body.json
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


## wink travel-agent booking show

(deprecated) Returns a single booking by its identifier, scoped to the agency that facilitated it

```text
wink travel-agent booking show <booking> [flags]
```

```text
Deprecated by the platform.

Returns a single booking by its identifier, scoped to the agency that facilitated it.

**Deprecated — removed after Thu, 01 Oct 2026 00:00:00 GMT.** Use the `wink.partner.v1.Booking/GetBooking` gRPC rpc instead.

GET /api/managing-entity/{managingEntityIdentifier}/travel-agent/booking/{bookingIdentifier}
```

Examples:

```text
  wink travel-agent booking show <booking>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
