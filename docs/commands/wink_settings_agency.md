<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings agency

Agency operations

```text
wink settings agency [command]
```

Options:

```text
  -h, --help[=true|false]   help for agency
```


## wink settings agency remove-manager-agency

Clear the managing agency from this account, ending its commission entitlement

```text
wink settings agency remove-manager-agency [flags]
```

```text
Clear the managing agency from this account, ending its commission entitlement.

DELETE /api/managing-entity/{managingEntityIdentifier}/manager/agency
```

Examples:

```text
  wink settings agency remove-manager-agency
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-manager-agency
```


## wink settings agency update-manager-agency

Designate another platform entity as the managing agency for this account

```text
wink settings agency update-manager-agency [flags]
```

```text
Designate another platform entity as the managing agency for this account. This grants no access to the account but entitles the agency to a commission. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/manager/agency
```

Examples:

```text
  wink settings agency update-manager-agency --data @body.json
```

Options:

```text
      --commission-in-percent number      field commissionInPercent of the body: a number (required)
      --data string                       the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]              show the request that would be sent, and send nothing
  -h, --help[=true|false]                 help for update-manager-agency
      --if-match string                   only if the record still has this version: its version field, sent as the If-Match header
      --managing-entity-identifier text   field managingEntityIdentifier of the body: text (required)
```
