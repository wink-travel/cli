<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet recognition

Recognition operations

```text
wink extranet recognition [command]
```

Options:

```text
  -h, --help[=true|false]   help for recognition
```


## wink extranet recognition create

Adds a new recognition to the given property from the supplied request

```text
wink extranet recognition create [flags]
```

```text
Adds a new recognition to the given property from the supplied request. Requires CONTENT:WRITE and returns 201 with the updated property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition
```

Examples:

```text
  wink extranet recognition create --data @body.json
```

Options:

```text
      --as-of-date date                         field asOfDate of the body: a date, YYYY-MM-DD
      --category text                           field category of the body: text; one of THIRD_PARTY_REVIEW, PUBLICATION, AWARD (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --date date                               field date of the body: a date, YYYY-MM-DD
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
  -h, --help[=true|false]                       help for create
      --max-rating number                       field maxRating of the body: a number
      --official-appointment-ind[=true|false]   field officialAppointmentInd of the body: true or false
      --provider text                           field provider of the body: text (required)
      --rating number                           field rating of the body: a number (required)
      --rating-symbol text                      field ratingSymbol of the body: text
      --source-url text                         field sourceUrl of the body: text
      --type text                               field type of the body: text; one of STAR_RATING, NUMERIC_RATING, PERCENT_RATING (required)
```


## wink extranet recognition list

Returns every recognition (awards, ratings, articles and more) attached to the given property

```text
wink extranet recognition list [flags]
```

```text
Returns every recognition (awards, ratings, articles and more) attached to the given property. Requires CONTENT:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition/list
```

Examples:

```text
  wink extranet recognition list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet recognition list-by-category

Returns the property's recognitions filtered to a single category, such as AWARD or REVIEW

```text
wink extranet recognition list-by-category <category> [flags]
```

```text
Returns the property's recognitions filtered to a single category, such as AWARD or REVIEW. Requires CONTENT:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition/{category}/list
```

Examples:

```text
  wink extranet recognition list-by-category <category>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-by-category
```


## wink extranet recognition remove

Removes a recognition by its identifier from the given property

```text
wink extranet recognition remove <recognition> [flags]
```

```text
Removes a recognition by its identifier from the given property. Requires CONTENT:WRITE on the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition/{recognitionIdentifier}
```

Examples:

```text
  wink extranet recognition remove <recognition>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet recognition show

Returns a single recognition by its identifier for the given property

```text
wink extranet recognition show <recognition> [flags]
```

```text
Returns a single recognition by its identifier for the given property. Requires CONTENT:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition/{recognitionIdentifier}
```

Examples:

```text
  wink extranet recognition show <recognition>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet recognition update

Updates an existing recognition identified by its identifier on the given property

```text
wink extranet recognition update <recognition> [flags]
```

```text
Updates an existing recognition identified by its identifier on the given property. Requires CONTENT:WRITE on the managing entity. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/property/recognition/{recognitionIdentifier}
```

Examples:

```text
  wink extranet recognition update <recognition> --data @body.json
```

Options:

```text
      --as-of-date date                         field asOfDate of the body: a date, YYYY-MM-DD
      --category text                           field category of the body: text; one of THIRD_PARTY_REVIEW, PUBLICATION, AWARD (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --date date                               field date of the body: a date, YYYY-MM-DD
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
  -h, --help[=true|false]                       help for update
      --if-match string                         only if the record still has this version: its version field, sent as the If-Match header
      --max-rating number                       field maxRating of the body: a number
      --official-appointment-ind[=true|false]   field officialAppointmentInd of the body: true or false
      --provider text                           field provider of the body: text (required)
      --rating number                           field rating of the body: a number (required)
      --rating-symbol text                      field ratingSymbol of the body: text
      --source-url text                         field sourceUrl of the body: text
      --type text                               field type of the body: text; one of STAR_RATING, NUMERIC_RATING, PERCENT_RATING (required)
```
