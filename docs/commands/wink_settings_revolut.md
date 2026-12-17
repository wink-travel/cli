<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings revolut

Revolut operations

```text
wink settings revolut [command]
```

Options:

```text
  -h, --help[=true|false]   help for revolut
```


## wink settings revolut add-payout-account

Add a Revolut revtag payout destination to an existing managing entity

```text
wink settings revolut add-payout-account [flags]
```

```text
Add a Revolut revtag payout destination to an existing managing entity. The Revolut counterparty is created eagerly; if the revtag/name is invalid, the request fails.

POST /api/managing-entity/{managingEntityIdentifier}/revolut-payout-account
```

Examples:

```text
  wink settings revolut add-payout-account --data @body.json
```

Options:

```text
      --account-holder-name text   field accountHolderName of the body: text (required)
      --currency-code text         field currencyCode of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for add-payout-account
      --profile-type text          field profileType of the body: text; one of personal, business (required)
      --revtag text                field revtag of the body: text (required)
```


## wink settings revolut remove-payout-account

Remove an existing Revolut revtag payout destination from a managing entity

```text
wink settings revolut remove-payout-account <revolut-payout-account> [flags]
```

```text
Remove an existing Revolut revtag payout destination from a managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/revolut-payout-account/{revolutPayoutAccountIdentifier}
```

Examples:

```text
  wink settings revolut remove-payout-account <revolut-payout-account>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-payout-account
```


## wink settings revolut upsert-payout-account

Update an existing Revolut revtag payout destination

```text
wink settings revolut upsert-payout-account <revolut-payout-account> [flags]
```

```text
Update an existing Revolut revtag payout destination. Re-creates the Revolut counterparty eagerly to validate the new revtag/name. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/revolut-payout-account/{revolutPayoutAccountIdentifier}
```

Examples:

```text
  wink settings revolut upsert-payout-account <revolut-payout-account> --data @body.json
```

Options:

```text
      --account-holder-name text   field accountHolderName of the body: text (required)
      --currency-code text         field currencyCode of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for upsert-payout-account
      --if-match string            only if the record still has this version: its version field, sent as the If-Match header
      --profile-type text          field profileType of the body: text; one of personal, business (required)
      --revtag text                field revtag of the body: text (required)
```
