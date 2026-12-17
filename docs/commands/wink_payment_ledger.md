<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink payment ledger

Ledger operations

```text
wink payment ledger [command]
```

Options:

```text
  -h, --help[=true|false]   help for ledger
```


## wink payment ledger list-aggregate-cancellation-data

Returns aggregated cancellation state counts across the managing entity's bookings

```text
wink payment ledger list-aggregate-cancellation-data [flags]
```

```text
Returns aggregated cancellation state counts across the managing entity's bookings.

GET /api/managing-entity/{managingEntityIdentifier}/booking/aggregate/cancellation
```

Examples:

```text
  wink payment ledger list-aggregate-cancellation-data
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-aggregate-cancellation-data
```


## wink payment ledger list-aggregate-funds

Returns total aggregate funds for the managing entity, optionally filtered by financial state; when accountFundsOnly is true only funds earned by this account as a beneficiary are summed, otherwise the full booking amounts it participated in

```text
wink payment ledger list-aggregate-funds [flags]
```

```text
Returns total aggregate funds for the managing entity, optionally filtered by financial state; when accountFundsOnly is true only funds earned by this account as a beneficiary are summed, otherwise the full booking amounts it participated in.

GET /api/managing-entity/{managingEntityIdentifier}/booking/funds
```

Examples:

```text
  wink payment ledger list-aggregate-funds
```

Options:

```text
      --account-funds-only[=true|false]   query parameter accountFundsOnly: true or false
      --dry-run[=true|false]              show the request that would be sent, and send nothing
  -h, --help[=true|false]                 help for list-aggregate-funds
      --state text                        query parameter state: text; one of UPCOMING, ACTIVE, COMPLETED, REQUESTING_REFUND, FUNDS_AVAILABLE
```


## wink payment ledger list-available-balances

Returns the ledger balance per currency for the given managing entity

```text
wink payment ledger list-available-balances [flags]
```

```text
Returns the ledger balance per currency for the given managing entity. This is the authoritative source of truth for the withdrawal flow. Hotels are denominated in their local/source currency (e.g., THB); other beneficiaries in the internal currency (USD). A balance may be NEGATIVE when Stripe acquiring/refund fees debited to the account exceed its credits; such a balance nets against future credits and is not withdrawable. Read the entry's `withdrawable` flag rather than assuming a returned balance can be paid out.

GET /api/managing-entity/{managingEntityIdentifier}/payment/ledger/balance
```

Examples:

```text
  wink payment ledger list-available-balances
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-available-balances
```


## wink payment ledger list-available-funds

Returns the currently available (withdrawable) funds aggregated per beneficiary for the managing entity's bookings

```text
wink payment ledger list-available-funds [flags]
```

```text
Returns the currently available (withdrawable) funds aggregated per beneficiary for the managing entity's bookings.

GET /api/managing-entity/{managingEntityIdentifier}/booking/aggregate/beneficiary/available-funds
```

Examples:

```text
  wink payment ledger list-available-funds
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-available-funds
```


## wink payment ledger list-beneficiary-payment-amounts

Returns payment amounts aggregated per beneficiary across the managing entity's bookings

```text
wink payment ledger list-beneficiary-payment-amounts [flags]
```

```text
Returns payment amounts aggregated per beneficiary across the managing entity's bookings.

GET /api/managing-entity/{managingEntityIdentifier}/booking/aggregate/beneficiary
```

Examples:

```text
  wink payment ledger list-beneficiary-payment-amounts
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-beneficiary-payment-amounts
```


## wink payment ledger list-transaction-history

Returns a page of ledger entries for the given managing entity, ordered newest first

```text
wink payment ledger list-transaction-history [flags]
```

```text
Returns a page of ledger entries for the given managing entity, ordered newest first. Entries include debits (payouts), credits (commissions/adjustments), and the associated metadata. Supports pagination via page and size parameters (defaults 0 and 20).

GET /api/managing-entity/{managingEntityIdentifier}/payment/ledger/transactions
```

Examples:

```text
  wink payment ledger list-transaction-history
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-transaction-history
      --page number            query parameter page: a whole number
      --size number            query parameter size: a whole number
```


## wink payment ledger search-bookings

Returns a paged grid of the managing entity's bookings together with aggregate funds, driven by the supplied pageable/filter state and optionally narrowed to a financial state

```text
wink payment ledger search-bookings [flags]
```

```text
Returns a paged grid of the managing entity's bookings together with aggregate funds, driven by the supplied pageable/filter state and optionally narrowed to a financial state.

POST /api/managing-entity/{managingEntityIdentifier}/booking/grid
```

Examples:

```text
  wink payment ledger search-bookings --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-bookings
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --state text              query parameter state: text; one of UPCOMING, ACTIVE, COMPLETED, REQUESTING_REFUND, FUNDS_AVAILABLE
      --take number             field take of the body: a whole number
```
