<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet channel-manager

Channel manager operations

```text
wink extranet channel-manager [command]
```

Options:

```text
  -h, --help[=true|false]   help for channel-manager
```


## wink extranet channel-manager update

Assigns the channel manager that owns this property's rates; the chosen channel manager only gains rate access once selected here

```text
wink extranet channel-manager update [flags]
```

```text
Assigns the channel manager that owns this property's rates; the chosen channel manager only gains rate access once selected here. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/channel-manager
```

Examples:

```text
  wink extranet channel-manager update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
