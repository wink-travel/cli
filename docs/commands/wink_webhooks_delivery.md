<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink webhooks delivery

Delivery operations

```text
wink webhooks delivery [command]
```

Options:

```text
  -h, --help[=true|false]   help for delivery
```


## wink webhooks delivery cancel

Cancels a delivery so it will not be attempted again unless redelivered

```text
wink webhooks delivery cancel <delivery> [flags]
```

```text
Cancels a delivery so it will not be attempted again unless redelivered. Rejects a delivery that already succeeded.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/{deliveryId}/cancel
```

Examples:

```text
  wink webhooks delivery cancel <delivery>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for cancel
```


## wink webhooks delivery redeliver

Resets a single DEAD or CANCELLED delivery back to PENDING, due immediately

```text
wink webhooks delivery redeliver <delivery> [flags]
```

```text
Resets a single DEAD or CANCELLED delivery back to PENDING, due immediately. Rejects a delivery that is already scheduled (PENDING/RETRYING).

POST /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/{deliveryId}/redeliver
```

Examples:

```text
  wink webhooks delivery redeliver <delivery>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for redeliver
```


## wink webhooks delivery redeliver-dead

Bulk-resets every DEAD delivery for one webhook back to PENDING, due immediately

```text
wink webhooks delivery redeliver-dead <id> [flags]
```

```text
Bulk-resets every DEAD delivery for one webhook back to PENDING, due immediately.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/{id}/redeliver-dead
```

Examples:

```text
  wink webhooks delivery redeliver-dead <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for redeliver-dead
```


## wink webhooks delivery search

Pages through the deliveries (event x webhook endpoint) belonging to this managing entity, optionally scoped to one webhook

```text
wink webhooks delivery search [flags]
```

```text
Pages through the deliveries (event x webhook endpoint) belonging to this managing entity, optionally scoped to one webhook. Filter on `status`.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/grid
```

Examples:

```text
  wink webhooks delivery search --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
      --webhook-id text         query parameter webhookId: text
```


## wink webhooks delivery send-test-event

Writes a synthetic, already-DISPATCHED outbox letter addressed to the caller and one PENDING delivery for the chosen webhook, bypassing fan-out

```text
wink webhooks delivery send-test-event <id> [flags]
```

```text
Writes a synthetic, already-DISPATCHED outbox letter addressed to the caller and one PENDING delivery for the chosen webhook, bypassing fan-out. Use this to verify a subscriber endpoint end to end.

POST /api/managing-entity/{managingEntityIdentifier}/webhook/{id}/test
```

Examples:

```text
  wink webhooks delivery send-test-event <id>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for send-test-event
```


## wink webhooks delivery show

One delivery, including its full attempt history

```text
wink webhooks delivery show <delivery> [flags]
```

```text
One delivery, including its full attempt history.

GET /api/managing-entity/{managingEntityIdentifier}/webhook/delivery/{deliveryId}
```

Examples:

```text
  wink webhooks delivery show <delivery>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
