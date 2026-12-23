<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink webhook

Webhooks, in short (all of them are under "wink webhooks")

```text
wink webhook [command]
```

Options:

```text
  -h, --help[=true|false]   help for webhook
```


## wink webhook create

Register a webhook

```text
wink webhook create [flags]
```

```text
Register a webhook.

A shortcut for "wink webhooks create": the same request, and the same question before anything that is hard to undo.

Registers a new webhook subscription for the managing entity and returns the persisted record. The `secret` is returned only in this response.

POST /api/managing-entity/{managingEntityIdentifier}/webhook
```

Examples:

```text
  wink webhook create --data @body.json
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


## wink webhook deliveries

List the deliveries of the webhooks

```text
wink webhook deliveries [flags]
```

```text
List the deliveries of the webhooks.

A shortcut for "wink webhooks delivery search": the same request, and the same question before anything that is hard to undo.

Pages through the deliveries (event x webhook endpoint) belonging to this managing entity, optionally scoped to one webhook. Filter on `status`.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/grid
```

Examples:

```text
  wink webhook deliveries --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for deliveries
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
      --webhook-id text         query parameter webhookId: text
```


## wink webhook list

List the webhooks of the account

```text
wink webhook list [flags]
```

```text
List the webhooks of the account.

A shortcut for "wink webhooks list": the same request, and the same question before anything that is hard to undo.

Returns every webhook registered by the given managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/list
```

Examples:

```text
  wink webhook list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink webhook redeliver

Send a dead or cancelled delivery again

```text
wink webhook redeliver <delivery> [flags]
```

```text
Send a dead or cancelled delivery again.

A shortcut for "wink webhooks delivery redeliver": the same request, and the same question before anything that is hard to undo.

Resets a single DEAD or CANCELLED delivery back to PENDING, due immediately. Rejects a delivery that is already scheduled (PENDING/RETRYING).

POST /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/{deliveryId}/redeliver
```

Examples:

```text
  wink webhook redeliver <delivery>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for redeliver
```


## wink webhook rotate-secret

Replace the signing secret of a webhook

```text
wink webhook rotate-secret <id> [flags]
```

```text
Replace the signing secret of a webhook.

A shortcut for "wink webhooks rotate-secret": the same request, and the same question before anything that is hard to undo.

Generates a new signing secret. The previous secret keeps verifying deliveries for 24 hours so you can roll your servers; both signatures are present in `Wink-Signature` during that window.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/{id}/rotate-secret
```

Examples:

```text
  wink webhook rotate-secret <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for rotate-secret
```


## wink webhook test

Send a test event to a webhook

```text
wink webhook test <id> [flags]
```

```text
Send a test event to a webhook.

A shortcut for "wink webhooks delivery send-test-event": the same request, and the same question before anything that is hard to undo.

Writes a synthetic, already-DISPATCHED outbox letter addressed to the caller and one PENDING delivery for the chosen webhook, bypassing fan-out. Use this to verify a subscriber endpoint end to end.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/{id}/test
```

Examples:

```text
  wink webhook test <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for test
```
