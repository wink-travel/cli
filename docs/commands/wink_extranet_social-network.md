<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet social-network

Social network operations

```text
wink extranet social-network [command]
```

Options:

```text
  -h, --help[=true|false]   help for social-network
```


## wink extranet social-network list

Returns the property's configured social network links, or an empty set when none are set

```text
wink extranet social-network list [flags]
```

```text
Returns the property's configured social network links, or an empty set when none are set.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/social-networks
```

Examples:

```text
  wink extranet social-network list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet social-network update-socials

Replaces the property's social network links with the supplied set

```text
wink extranet social-network update-socials [flags]
```

```text
Replaces the property's social network links with the supplied set. Refer to [Social Networks](#tag/Social-Networks) for a list of all supported social networks. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/social-networks
```

Examples:

```text
  wink extranet social-network update-socials --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-socials
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
