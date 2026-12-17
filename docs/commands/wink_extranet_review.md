<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet review

Review operations

```text
wink extranet review [command]
```

Options:

```text
  -h, --help[=true|false]   help for review
```


## wink extranet review search

Returns a paginated, filterable grid of guest reviews for the property, including filters by date, guest name, rating, and approval status

```text
wink extranet review search [flags]
```

```text
Returns a paginated, filterable grid of guest reviews for the property, including filters by date, guest name, rating, and approval status. Results are wrapped in a standard Spring Page envelope.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/review/grid
```

Examples:

```text
  wink extranet review search --data @body.json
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


## wink extranet review show

Loads a single guest review by its identifier, including the guest's text, ratings, images, and the hotel's response if any

```text
wink extranet review show <review> [flags]
```

```text
Loads a single guest review by its identifier, including the guest's text, ratings, images, and the hotel's response if any.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/review/{reviewIdentifier}
```

Examples:

```text
  wink extranet review show <review>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet review show-count

Returns the total number of guest reviews recorded for the property

```text
wink extranet review show-count [flags]
```

```text
Returns the total number of guest reviews recorded for the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/review/count
```

Examples:

```text
  wink extranet review show-count
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-count
```
