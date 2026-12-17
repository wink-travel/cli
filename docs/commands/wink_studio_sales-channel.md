<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio sales-channel

Sales channel operations

```text
wink studio sales-channel [command]
```

Options:

```text
  -h, --help[=true|false]   help for sales-channel
```


## wink studio sales-channel search

Returns a paginated, filterable grid of the affiliate's sales channels

```text
wink studio sales-channel search [flags]
```

```text
Returns a paginated, filterable grid of the affiliate's sales channels.

POST /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/grid
```

Examples:

```text
  wink studio sales-channel search --data @body.json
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


## wink studio sales-channel show

Loads the single sales channel linking the affiliate to the given supplier, or 404 if none exists

```text
wink studio sales-channel show <supplier-managing-entity> [flags]
```

```text
Loads the single sales channel linking the affiliate to the given supplier, or 404 if none exists.

GET /api/managing-entity/{managingEntityIdentifier}/studio/sales-channel/supplier/{supplierManagingEntityIdentifier}
```

Examples:

```text
  wink studio sales-channel show <supplier-managing-entity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
