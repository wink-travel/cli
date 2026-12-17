<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio available-supplier

Available supplier operations

```text
wink studio available-supplier [command]
```

Options:

```text
  -h, --help[=true|false]   help for available-supplier
```


## wink studio available-supplier list-latest-suppliers

Retrieve a paginated list of the most recently added suppliers

```text
wink studio available-supplier list-latest-suppliers [flags]
```

```text
Retrieve a paginated list of the most recently added suppliers. Useful for discovering new properties. Limited to 100 entries per request.

GET /api/managing-entity/{managingEntityIdentifier}/studio/supplier/list
```

Examples:

```text
  wink studio available-supplier list-latest-suppliers
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-latest-suppliers
      --page number            query parameter page: a whole number
      --size number            query parameter size: a whole number
```


## wink studio available-supplier list-unique-cities

Retrieve a list of distinct cities where active suppliers are located

```text
wink studio available-supplier list-unique-cities [flags]
```

```text
Retrieve a list of distinct cities where active suppliers are located. Useful for geographic filtering in the supplier browser.

GET /api/managing-entity/{managingEntityIdentifier}/studio/supplier/city/list
```

Examples:

```text
  wink studio available-supplier list-unique-cities
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-unique-cities
```


## wink studio available-supplier list-unique-countries

Retrieve a list of distinct countries where active suppliers are located

```text
wink studio available-supplier list-unique-countries [flags]
```

```text
Retrieve a list of distinct countries where active suppliers are located. Useful for geographic filtering and market exploration.

GET /api/managing-entity/{managingEntityIdentifier}/studio/supplier/country/list
```

Examples:

```text
  wink studio available-supplier list-unique-countries
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-unique-countries
```


## wink studio available-supplier search

Return a paginated list of available suppliers filtered by the supplied search and filter criteria

```text
wink studio available-supplier search [flags]
```

```text
Return a paginated list of available suppliers filtered by the supplied search and filter criteria. Results include property details, location, ratings, and availability metrics.

POST /api/managing-entity/{managingEntityIdentifier}/studio/supplier/grid
```

Examples:

```text
  wink studio available-supplier search --data @body.json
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


## wink studio available-supplier show

Retrieve complete details for a specific supplier, including property information, location, ratings, amenities, and availability metrics

```text
wink studio available-supplier show <supplier-managing-entity> [flags]
```

```text
Retrieve complete details for a specific supplier, including property information, location, ratings, amenities, and availability metrics.

GET /api/managing-entity/{managingEntityIdentifier}/studio/supplier/{supplierManagingEntityIdentifier}
```

Examples:

```text
  wink studio available-supplier show <supplier-managing-entity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```
