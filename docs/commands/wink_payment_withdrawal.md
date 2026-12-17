<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink payment withdrawal

Withdrawal operations

```text
wink payment withdrawal [command]
```

Options:

```text
  -h, --help[=true|false]   help for withdrawal
```


## wink payment withdrawal estimate-fees

Calculates the fee breakdown for a full-balance withdrawal to the chosen payout destination

```text
wink payment withdrawal estimate-fees [flags]
```

```text
Calculates the fee breakdown for a full-balance withdrawal to the chosen payout destination. Returns gross amount, transfer fee, FX fee (if applicable), and net payout amount. This is a read-only preview — no funds are moved and no withdrawal is initiated.

GET /api/managing-entity/{managingEntityIdentifier}/payment/withdrawal/estimate
```

Examples:

```text
  wink payment withdrawal estimate-fees --destination-identifier <destination-identifier> --destination-kind <destination-kind>
```

Options:

```text
      --destination-identifier text   query parameter destinationIdentifier: text (required)
      --destination-kind text         query parameter destinationKind: text; one of BANK_ACCOUNT, REVOLUT_PAYOUT_ACCOUNT (required)
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for estimate-fees
```


## wink payment withdrawal initiate

Initiates a full-balance withdrawal to the chosen payout destination on the given managing entity

```text
wink payment withdrawal initiate [flags]
```

```text
Initiates a full-balance withdrawal to the chosen payout destination on the given managing entity. The user must specify which destination (BankAccount or RevolutPayoutAccount) to send funds to. Processed via Revolut Business; the beneficiary will receive funds within 1-3 business days for bank rails or instantly for Revolut-to-Revolut. Initial status is PENDING; the withdrawal transitions to PROCESSING once Revolut confirms, and COMPLETED when the payout arrives.

POST /api/managing-entity/{managingEntityIdentifier}/payment/withdrawal
```

Examples:

```text
  wink payment withdrawal initiate --destination-identifier <destination-identifier> --destination-kind <destination-kind>
```

Options:

```text
      --destination-identifier text   query parameter destinationIdentifier: text (required)
      --destination-kind text         query parameter destinationKind: text; one of BANK_ACCOUNT, REVOLUT_PAYOUT_ACCOUNT (required)
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for initiate
```


## wink payment withdrawal list-history

Returns all withdrawal records for the given managing entity, ordered most recent first

```text
wink payment withdrawal list-history [flags]
```

```text
Returns all withdrawal records for the given managing entity, ordered most recent first. Includes full fee breakdowns and status for each withdrawal.

GET /api/managing-entity/{managingEntityIdentifier}/payment/withdrawal
```

Examples:

```text
  wink payment withdrawal list-history
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-history
```


## wink payment withdrawal show

Returns a single withdrawal record by identifier, including its full fee breakdown, current status, and timestamps

```text
wink payment withdrawal show <withdrawal> [flags]
```

```text
Returns a single withdrawal record by identifier, including its full fee breakdown, current status, and timestamps. Use this to track a specific withdrawal's progress.

GET /api/managing-entity/{managingEntityIdentifier}/payment/withdrawal/{withdrawalId}
```

Examples:

```text
  wink payment withdrawal show <withdrawal>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
