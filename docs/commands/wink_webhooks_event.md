<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink webhooks event

Event operations

```text
wink webhooks event [command]
```

Options:

```text
  -h, --help[=true|false]   help for event
```


## wink webhooks event search

Pages through the outbox events addressed to this managing entity (all subscriptions)

```text
wink webhooks event search [flags]
```

```text
Pages through the outbox events addressed to this managing entity (all subscriptions). Filter on `type`, `status`, `occurredAt`.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/event/grid
```

Examples:

```text
  wink webhooks event search --data @body.json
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


## wink webhooks event show

One outbox event including the exact JSON body delivered to subscribers

```text
wink webhooks event show <event> [flags]
```

```text
One outbox event including the exact JSON body delivered to subscribers.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/event/{eventId}
```

Examples:

```text
  wink webhooks event show <event>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
