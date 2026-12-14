<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings manager

Manager operations

```text
wink settings manager [command]
```

Options:

```text
  -h, --help[=true|false]   help for manager
```


## wink settings manager accept-invite

Accepts the invite to manager a property or account

```text
wink settings manager accept-invite <account-id> [flags]
```

```text
Accepts the invite to manager a property or account.

POST /api/manager/invite/{managingEntityIdentifier}/accept
```

Examples:

```text
  wink settings manager accept-invite <account-id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for accept-invite
```


## wink settings manager invite

Send a user an invitation to co-manage this account

```text
wink settings manager invite [flags]
```

```text
Send a user an invitation to co-manage this account.

PATCH /api/managing-entity/{managingEntityIdentifier}/manager/invite
```

Examples:

```text
  wink settings manager invite --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --email text             field email of the body: text (required)
  -h, --help[=true|false]      help for invite
```


## wink settings manager list-invites

List the pending manager invitations addressed to the authenticated user across all accounts

```text
wink settings manager list-invites [flags]
```

```text
List the pending manager invitations addressed to the authenticated user across all accounts.

GET /api/manager/invite/list
```

Examples:

```text
  wink settings manager list-invites
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-invites
```


## wink settings manager reject-invite

Remove manager by specified identifier

```text
wink settings manager reject-invite <account-id> [flags]
```

```text
Remove manager by specified identifier

DELETE /api/manager/invite/{managingEntityIdentifier}/reject
```

Examples:

```text
  wink settings manager reject-invite <account-id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for reject-invite
```


## wink settings manager remove-company-user

Revoke a manager's access to this account, identified by their email address

```text
wink settings manager remove-company-user <email> [flags]
```

```text
Revoke a manager's access to this account, identified by their email address.

DELETE /api/managing-entity/{managingEntityIdentifier}/manager/{email}
```

Examples:

```text
  wink settings manager remove-company-user <email>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-company-user
```


## wink settings manager show-invite-count

Count the pending manager invitations addressed to the authenticated user across all accounts

```text
wink settings manager show-invite-count [flags]
```

```text
Count the pending manager invitations addressed to the authenticated user across all accounts.

GET /api/manager/invite/count
```

Examples:

```text
  wink settings manager show-invite-count
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-invite-count
```


## wink settings manager update-grants

Replace an existing manager's per-section grants to widen or narrow their access

```text
wink settings manager update-grants <manager-user> [flags]
```

```text
Replace an existing manager's per-section grants to widen or narrow their access. The account owner is exempt — change that via ownership transfer. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/manager/{managerUserIdentifier}/grants
```

Examples:

```text
  wink settings manager update-grants <manager-user> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-grants
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
