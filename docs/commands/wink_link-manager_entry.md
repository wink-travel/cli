<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink link-manager entry

Entry operations

```text
wink link-manager entry [command]
```

Options:

```text
  -h, --help[=true|false]   help for entry
```


## wink link-manager entry consume-syndication-entry-url

Reads the Open Graph data of a web page to prefill a new WinkLinks entry

```text
wink link-manager entry consume-syndication-entry-url [flags]
```

```text
Reads the Open Graph data of a web page to prefill a new WinkLinks entry. Nothing is stored. A page that cannot be read answers with an empty object.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/consume-url
```

Examples:

```text
  wink link-manager entry consume-syndication-entry-url --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for consume-syndication-entry-url
      --url text               field url of the body: text (required)
```


## wink link-manager entry copy-shortened-url

Creates a WinkLinks entry by cloning the target of an existing shortened URL

```text
wink link-manager entry copy-shortened-url <shortened-url> [flags]
```

```text
Creates a WinkLinks entry by cloning the target of an existing shortened URL.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/{shortenedUrlIdentifier}/copy
```

Examples:

```text
  wink link-manager entry copy-shortened-url <shortened-url> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for copy-shortened-url
      --identifier text        field identifier of the body: text (required)
```


## wink link-manager entry create-syndication-entry

Creates a new WinkLinks entry from a fully specified upsert payload

```text
wink link-manager entry create-syndication-entry [flags]
```

```text
Creates a new WinkLinks entry from a fully specified upsert payload.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry
```

Examples:

```text
  wink link-manager entry create-syndication-entry --data @body.json
```

Options:

```text
      --card-size text          field cardSize of the body: text; one of FROM_SETTINGS, BANNER, BOOK, DETAIL
      --content-url text        field contentUrl of the body: text (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --disabled[=true|false]   field disabled of the body: true or false
      --display text            field display of the body: text; one of FROM_SETTINGS, FROM_LAYOUT, BANNER, BANNER_INTELLIGENT
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for create-syndication-entry
      --lock-code text          field lockCode of the body: text
      --publish-date time       field publishDate of the body: a date and time, such as 2026-01-31T09:30:00Z
      --publish-status text     field publishStatus of the body: text; one of PUBLISHED, ARCHIVED
      --sort number             field sort of the body: a whole number (required)
      --title text              field title of the body: text (required)
      --type text               field type of the body: text; one of WEB_LINK, MAP, GRID, CARD, FILE, QUOTE, POST, LOCKED (required)
      --unique-id text          field uniqueId of the body: text
```


## wink link-manager entry create-transactional-list-syndication-entry

Syndicates a transactional list into a new WinkLinks grid entry

```text
wink link-manager entry create-transactional-list-syndication-entry [flags]
```

```text
Syndicates a transactional list into a new WinkLinks grid entry.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/transactional-list/syndication/entry
```

Examples:

```text
  wink link-manager entry create-transactional-list-syndication-entry --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-transactional-list-syndication-entry
      --identifier text        field identifier of the body: text (required)
```


## wink link-manager entry create-transactional-url-syndication-entry

Syndicates a shareable supplier URL into a new WinkLinks entry

```text
wink link-manager entry create-transactional-url-syndication-entry [flags]
```

```text
Syndicates a shareable supplier URL into a new WinkLinks entry.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/transactional-url/syndication/entry
```

Examples:

```text
  wink link-manager entry create-transactional-url-syndication-entry --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-transactional-url-syndication-entry
      --identifier text        field identifier of the body: text (required)
      --kind text              field kind of the body: text; one of TRANSACTIONAL_URL, TRANSACTIONAL_URL_MAP
```


## wink link-manager entry list-syndication-entries

Lists the account's WinkLinks entries, optionally filtered by publication status

```text
wink link-manager entry list-syndication-entries [flags]
```

```text
Lists the account's WinkLinks entries, optionally filtered by publication status.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/list
```

Examples:

```text
  wink link-manager entry list-syndication-entries
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-syndication-entries
      --status text            query parameter status: text; one of PUBLISHED, ARCHIVED
```


## wink link-manager entry remove-syndication-entry

Permanently removes a WinkLinks entry by its identifier

```text
wink link-manager entry remove-syndication-entry <syndicated-item> [flags]
```

```text
Permanently removes a WinkLinks entry by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/{syndicatedItemIdentifier}
```

Examples:

```text
  wink link-manager entry remove-syndication-entry <syndicated-item>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-syndication-entry
```


## wink link-manager entry show-syndication-entry

Loads a single WinkLinks entry by its identifier

```text
wink link-manager entry show-syndication-entry <syndicated-item> [flags]
```

```text
Loads a single WinkLinks entry by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/{syndicatedItemIdentifier}
```

Examples:

```text
  wink link-manager entry show-syndication-entry <syndicated-item>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-syndication-entry
```


## wink link-manager entry sort-syndication-entry-list

Applies new display slots to the entry list from the supplied id/position pairs

```text
wink link-manager entry sort-syndication-entry-list [flags]
```

```text
Applies new display slots to the entry list from the supplied id/position pairs.

PATCH /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/list/sort
```

Examples:

```text
  wink link-manager entry sort-syndication-entry-list --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for sort-syndication-entry-list
```


## wink link-manager entry update-syndication-entry

Replaces an existing WinkLinks entry's content by its identifier

```text
wink link-manager entry update-syndication-entry <syndicated-item> [flags]
```

```text
Replaces an existing WinkLinks entry's content by its identifier.

PUT /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/entry/{syndicatedItemIdentifier}
```

Examples:

```text
  wink link-manager entry update-syndication-entry <syndicated-item> --data @body.json
```

Options:

```text
      --card-size text          field cardSize of the body: text; one of FROM_SETTINGS, BANNER, BOOK, DETAIL
      --content-url text        field contentUrl of the body: text (required)
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --disabled[=true|false]   field disabled of the body: true or false
      --display text            field display of the body: text; one of FROM_SETTINGS, FROM_LAYOUT, BANNER, BANNER_INTELLIGENT
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for update-syndication-entry
      --lock-code text          field lockCode of the body: text
      --publish-date time       field publishDate of the body: a date and time, such as 2026-01-31T09:30:00Z
      --publish-status text     field publishStatus of the body: text; one of PUBLISHED, ARCHIVED
      --sort number             field sort of the body: a whole number (required)
      --title text              field title of the body: text (required)
      --type text               field type of the body: text; one of WEB_LINK, MAP, GRID, CARD, FILE, QUOTE, POST, LOCKED (required)
      --unique-id text          field uniqueId of the body: text
```
