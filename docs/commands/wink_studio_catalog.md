<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio catalog

Catalog operations

```text
wink studio catalog [command]
```

Options:

```text
  -h, --help[=true|false]   help for catalog
```


## wink studio catalog list-embeddable-inventories

Lists the managing entity's campaign inventory that can be rendered by Wink Web Components

```text
wink studio catalog list-embeddable-inventories [flags]
```

```text
Lists the managing entity's campaign inventory that can be rendered by Wink Web Components.

GET /api/managing-entity/{managingEntityIdentifier}/studio/embeddable-inventory/list
```

Examples:

```text
  wink studio catalog list-embeddable-inventories
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-embeddable-inventories
```
