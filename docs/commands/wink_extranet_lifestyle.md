<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet lifestyle

Lifestyle operations

```text
wink extranet lifestyle [command]
```

Options:

```text
  -h, --help[=true|false]   help for lifestyle
```


## wink extranet lifestyle list

Returns the lifestyle types currently assigned to the property, or an empty set when none are configured

```text
wink extranet lifestyle list [flags]
```

```text
Returns the lifestyle types currently assigned to the property, or an empty set when none are configured.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/lifestyles
```

Examples:

```text
  wink extranet lifestyle list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet lifestyle update

Replaces the property's assigned lifestyle types with the supplied selection

```text
wink extranet lifestyle update [flags]
```

```text
Replaces the property's assigned lifestyle types with the supplied selection. See [supported lifestyles](#operation/showLifestyles). Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/property/lifestyles
```

Examples:

```text
  wink extranet lifestyle update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```
