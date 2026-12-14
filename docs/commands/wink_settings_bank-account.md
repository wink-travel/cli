<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings bank-account

Bank account operations

```text
wink settings bank-account [command]
```

Options:

```text
  -h, --help[=true|false]   help for bank-account
```


## wink settings bank-account add

Add a bank account to an existing managing entity

```text
wink settings bank-account add [flags]
```

```text
Add a bank account to an existing managing entity.

POST /api/managing-entity/{managingEntityIdentifier}/bank-account
```

Examples:

```text
  wink settings bank-account add --data @body.json
```

Options:

```text
      --account-holder-name text   field accountHolderName of the body: text (required)
      --account-number text        field accountNumber of the body: text (required)
      --country-code text          field countryCode of the body: text (required)
      --currency-code text         field currencyCode of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for add
      --routing-number text        field routingNumber of the body: text
      --swift-code text            field swiftCode of the body: text
```


## wink settings bank-account remove

Remove an existing bank account from a managing entity

```text
wink settings bank-account remove <bank-account> [flags]
```

```text
Remove an existing bank account from a managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/bank-account/{bankAccountIdentifier}
```

Examples:

```text
  wink settings bank-account remove <bank-account>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink settings bank-account upsert

Update an existing bank account for a managing entity

```text
wink settings bank-account upsert <bank-account> [flags]
```

```text
Update an existing bank account for a managing entity. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/bank-account/{bankAccountIdentifier}
```

Examples:

```text
  wink settings bank-account upsert <bank-account> --data @body.json
```

Options:

```text
      --account-holder-name text   field accountHolderName of the body: text (required)
      --account-number text        field accountNumber of the body: text (required)
      --country-code text          field countryCode of the body: text (required)
      --currency-code text         field currencyCode of the body: text (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for upsert
      --if-match string            only if the record still has this version: its version field, sent as the If-Match header
      --routing-number text        field routingNumber of the body: text
      --swift-code text            field swiftCode of the body: text
```
