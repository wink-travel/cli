<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink payment admin-ledger

Admin ledger operations

```text
wink payment admin-ledger [command]
```

Options:

```text
  -h, --help[=true|false]   help for admin-ledger
```


## wink payment admin-ledger create-manual-ledger-entry

Records a completed payout sent by bank transfer or any other rail: a withdrawal, its ledger entries and a notification to the account

```text
wink payment admin-ledger create-manual-ledger-entry [flags]
```

```text
Records a completed payout sent by bank transfer or any other rail: a withdrawal, its ledger entries and a notification to the account. Repeating a request with the same account and externalTransactionId returns the recorded payout; a different amount or currency is a 409. An amount above the available balance is a 422 unless allowOverdraft is set and a note is given.

POST /api/administration/ledger/manual-entry
```

Examples:

```text
  wink payment admin-ledger create-manual-ledger-entry --data @body.json
```

Options:

```text
      --account-identifier text        field accountIdentifier of the body: text (required)
      --allow-overdraft[=true|false]   field allowOverdraft of the body: true or false
      --amount number                  field amount of the body: a number (required)
      --bank-account-identifier text   field bankAccountIdentifier of the body: text
      --currency-code text             field currencyCode of the body: text (required)
      --data string                    the JSON request body: @file, - for standard input, or the JSON itself
      --destination-description text   field destinationDescription of the body: text
      --dry-run[=true|false]           show the request that would be sent, and send nothing
      --external-transaction-id text   field externalTransactionId of the body: text
      --funds-type text                field fundsType of the body: text; one of COMMISSION, AFFILIATE_AGENCY_FEE, SUPPLIER_AGENCY_FEE, TRANSACTION_FEE, FX_FEE, PLATFORM_FEE, SALE, TRIP_PAY, STRIPE_REFUND_FEE, ACQUIRING_FEE (required)
      --fx-fee-amount number           field fxFeeAmount of the body: a number
      --gross-amount number            field grossAmount of the body: a number
  -h, --help[=true|false]              help for create-manual-ledger-entry
      --note text                      field note of the body: text
      --paid-at date                   field paidAt of the body: a date, YYYY-MM-DD
      --payout-method text             field payoutMethod of the body: text; one of BANK_TRANSFER, REVOLUT, WISE, STRIPE, ISSUING_CARD, OTHER
      --reference-code text            field referenceCode of the body: text
      --revolut-payment-id text        field revolutPaymentId of the body: text
      --settled-through date           field settledThrough of the body: a date, YYYY-MM-DD
      --transfer-fee-amount number     field transferFeeAmount of the body: a number
```
