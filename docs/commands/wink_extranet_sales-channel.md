<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet sales-channel

Sales channel operations

```text
wink extranet sales-channel [command]
```

Options:

```text
  -h, --help[=true|false]   help for sales-channel
```


## wink extranet sales-channel create

Creates a new sales channel relationship for the given property from the supplied request and returns the persisted channel

```text
wink extranet sales-channel create [flags]
```

```text
Creates a new sales channel relationship for the given property from the supplied request and returns the persisted channel.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account
```

Examples:

```text
  wink extranet sales-channel create --data @body.json
```

Options:

```text
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for create
      --owner-identifier text      field ownerIdentifier of the body: text (required)
      --supplier-identifier text   field supplierIdentifier of the body: text (required)
```


## wink extranet sales-channel list-accounts

Returns all sales channels owned by the given property, covering both generic channels and specific affiliate relationships

```text
wink extranet sales-channel list-accounts [flags]
```

```text
Returns all sales channels owned by the given property, covering both generic channels and specific affiliate relationships.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/list
```

Examples:

```text
  wink extranet sales-channel list-accounts
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-accounts
```


## wink extranet sales-channel list-context-rate-modifier-bundle-pairs

Returns the property's sales channels as selectable key/value pairs, each flagged to show whether the given rate modifier bundle (promo bundle) is currently enabled on that channel

```text
wink extranet sales-channel list-context-rate-modifier-bundle-pairs <rate-modifier-bundle> [flags]
```

```text
Returns the property's sales channels as selectable key/value pairs, each flagged to show whether the given rate modifier bundle (promo bundle) is currently enabled on that channel.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/rate-modifier-bundle/{rateModifierBundleIdentifier}/list
```

Examples:

```text
  wink extranet sales-channel list-context-rate-modifier-bundle-pairs <rate-modifier-bundle>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-context-rate-modifier-bundle-pairs
```


## wink extranet sales-channel list-context-rate-modifier-pairs

Returns the property's sales channels as selectable key/value pairs, each flagged to show whether the given rate modifier (promo) is currently enabled on that channel

```text
wink extranet sales-channel list-context-rate-modifier-pairs <rate-modifier> [flags]
```

```text
Returns the property's sales channels as selectable key/value pairs, each flagged to show whether the given rate modifier (promo) is currently enabled on that channel.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/rate-modifier/{rateModifierIdentifier}/list
```

Examples:

```text
  wink extranet sales-channel list-context-rate-modifier-pairs <rate-modifier>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-context-rate-modifier-pairs
```


## wink extranet sales-channel remove

Permanently deletes the sales channel identified by the given ID and returns the removed channel

```text
wink extranet sales-channel remove <sales-channel> [flags]
```

```text
Permanently deletes the sales channel identified by the given ID and returns the removed channel.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/{salesChannelIdentifier}
```

Examples:

```text
  wink extranet sales-channel remove <sales-channel>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet sales-channel show

Returns the single sales channel identified by the given ID, or a 404 error if it cannot be found

```text
wink extranet sales-channel show <sales-channel> [flags]
```

```text
Returns the single sales channel identified by the given ID, or a 404 error if it cannot be found.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/{salesChannelIdentifier}
```

Examples:

```text
  wink extranet sales-channel show <sales-channel>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet sales-channel toggle-promo-availability

Enables or disables the given rate modifier (promo) across a batch of the property's sales channels in one call, based on the supplied update requests

```text
wink extranet sales-channel toggle-promo-availability <rate-modifier> [flags]
```

```text
Enables or disables the given rate modifier (promo) across a batch of the property's sales channels in one call, based on the supplied update requests.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/rate-modifier/{rateModifierIdentifier}/list
```

Examples:

```text
  wink extranet sales-channel toggle-promo-availability <rate-modifier> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for toggle-promo-availability
```


## wink extranet sales-channel toggle-promo-bundle-availability

Enables or disables the given rate modifier bundle (promo bundle) across a batch of the property's sales channels in one call, based on the supplied update requests

```text
wink extranet sales-channel toggle-promo-bundle-availability <rate-modifier-bundle> [flags]
```

```text
Enables or disables the given rate modifier bundle (promo bundle) across a batch of the property's sales channels in one call, based on the supplied update requests.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/rate-modifier-bundle/{rateModifierBundleIdentifier}/list
```

Examples:

```text
  wink extranet sales-channel toggle-promo-bundle-availability <rate-modifier-bundle> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for toggle-promo-bundle-availability
```


## wink extranet sales-channel update

Updates the configuration of the sales channel identified by the given ID for the given property from the supplied request

```text
wink extranet sales-channel update <sales-channel> [flags]
```

```text
Updates the configuration of the sales channel identified by the given ID for the given property from the supplied request. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/sales/account/{salesChannelIdentifier}
```

Examples:

```text
  wink extranet sales-channel update <sales-channel> --data @body.json
```

Options:

```text
      --blacklisted[=true|false]   field blacklisted of the body: true or false (required)
      --commission number          field commission of the body: a number (required)
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
      --enabled[=true|false]       field enabled of the body: true or false (required)
  -h, --help[=true|false]          help for update
      --if-match string            only if the record still has this version: its version field, sent as the If-Match header
      --percent-discount number    field percentDiscount of the body: a number (required)
```
