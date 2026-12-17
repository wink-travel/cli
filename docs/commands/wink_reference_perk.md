<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink reference perk

Perk operations

```text
wink reference perk [command]
```

Options:

```text
  -h, --help[=true|false]   help for perk
```


## wink reference perk list

Retrieves every perk available in the platform's reference data, sorted by display order (ascending)

```text
wink reference perk list [flags]
```

```text
Retrieves every perk available in the platform's reference data, sorted by display order (ascending). Each perk includes a unique identifier, guarantee status, platform tier, and localized descriptions in multiple languages. This endpoint is public and does not require authentication.

GET /reference-data/perk/list
```

Examples:

```text
  wink reference perk list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```
