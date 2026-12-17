<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink webhooks

Webhooks operations

```text
wink webhooks [command]
```

Options:

```text
  -h, --help[=true|false]   help for webhooks
```


## wink webhooks create

Registers a new webhook subscription for the managing entity and returns the persisted record

```text
wink webhooks create [flags]
```

```text
Registers a new webhook subscription for the managing entity and returns the persisted record. The `secret` is returned only in this response.

POST /api/managing-entity/{managingEntityIdentifier}/webhook
```

Examples:

```text
  wink webhooks create --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
      --event-url text         field eventUrl of the body: text (required)
  -h, --help[=true|false]      help for create
      --name text              field name of the body: text (required)
```


## wink webhooks delete

Permanently removes the webhook identified by its id from the managing entity

```text
wink webhooks delete <id> [flags]
```

```text
Permanently removes the webhook identified by its id from the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/webhook/{id}
```

Examples:

```text
  wink webhooks delete <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for delete
```


## wink webhooks list

Returns every webhook registered by the given managing entity

```text
wink webhooks list [flags]
```

```text
Returns every webhook registered by the given managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/list
```

Examples:

```text
  wink webhooks list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink webhooks list-event-types

Returns the full set of subscribable event types as identifier/name pairs, so callers know which triggers a webhook can listen for

```text
wink webhooks list-event-types [flags]
```

```text
Returns the full set of subscribable event types as identifier/name pairs, so callers know which triggers a webhook can listen for.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/event/list
```

Examples:

```text
  wink webhooks list-event-types
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-event-types
```


## wink webhooks rotate-secret

Generates a new signing secret

```text
wink webhooks rotate-secret <id> [flags]
```

```text
Generates a new signing secret. The previous secret keeps verifying deliveries for 24 hours so you can roll your servers; both signatures are present in `Wink-Signature` during that window.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/{id}/rotate-secret
```

Examples:

```text
  wink webhooks rotate-secret <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for rotate-secret
```


## wink webhooks show

Returns a single webhook by its identifier within the given managing entity

```text
wink webhooks show <id> [flags]
```

```text
Returns a single webhook by its identifier within the given managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/{id}
```

Examples:

```text
  wink webhooks show <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink webhooks update

Applies the supplied changes to an existing webhook identified by its id and returns the updated record

```text
wink webhooks update <id> [flags]
```

```text
Applies the supplied changes to an existing webhook identified by its id and returns the updated record.

PATCH /api/managing-entity/{managingEntityIdentifier}/webhook/{id}
```

Examples:

```text
  wink webhooks update <id> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
      --event-url text         field eventUrl of the body: text (required)
  -h, --help[=true|false]      help for update
      --name text              field name of the body: text (required)
```
