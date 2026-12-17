<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink link-manager shortened-url

Shortened url operations

```text
wink link-manager shortened-url [command]
```

Options:

```text
  -h, --help[=true|false]   help for shortened-url
```


## wink link-manager shortened-url consume-external-url

Scrapes Open Graph metadata from an external URL and creates a shortened URL entry from it

```text
wink link-manager shortened-url consume-external-url [flags]
```

```text
Scrapes Open Graph metadata from an external URL and creates a shortened URL entry from it.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/consume-external-url
```

Examples:

```text
  wink link-manager shortened-url consume-external-url --data @body.json
```

Options:

```text
      --create-post[=true|false]   field createPost of the body: true or false
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for consume-external-url
      --url text                   field url of the body: text (required)
```


## wink link-manager shortened-url is-slug-unique

Returns whether the proposed URL slug is free to use for the given entity before creation

```text
wink link-manager shortened-url is-slug-unique [flags]
```

```text
Returns whether the proposed URL slug is free to use for the given entity before creation.

POST /api/shortened-url/unique
```

Examples:

```text
  wink link-manager shortened-url is-slug-unique --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --entity-id text         field entityId of the body: text
  -h, --help[=true|false]      help for is-slug-unique
      --unique-id text         field uniqueId of the body: text (required)
```


## wink link-manager shortened-url list

Lists every shortened URL owned by the managing entity

```text
wink link-manager shortened-url list [flags]
```

```text
Lists every shortened URL owned by the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/list
```

Examples:

```text
  wink link-manager shortened-url list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink link-manager shortened-url remove

Permanently removes a shortened URL by its identifier

```text
wink link-manager shortened-url remove <shortened-url> [flags]
```

```text
Permanently removes a shortened URL by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/{shortenedUrlIdentifier}
```

Examples:

```text
  wink link-manager shortened-url remove <shortened-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink link-manager shortened-url show

Loads a single shortened URL by its identifier

```text
wink link-manager shortened-url show <shortened-url> [flags]
```

```text
Loads a single shortened URL by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/{shortenedUrlIdentifier}
```

Examples:

```text
  wink link-manager shortened-url show <shortened-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink link-manager shortened-url update

Edits an existing shortened URL's slug and target by its identifier

```text
wink link-manager shortened-url update <shortened-url> [flags]
```

```text
Edits an existing shortened URL's slug and target by its identifier.

PUT /api/managing-entity/{managingEntityIdentifier}/wink-links/shortened-url/{shortenedUrlIdentifier}
```

Examples:

```text
  wink link-manager shortened-url update <shortened-url> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --entity-id text         field entityId of the body: text
  -h, --help[=true|false]      help for update
      --title text             field title of the body: text (required)
      --type text              field type of the body: text; one of TRANSACTIONAL_URL_SLUG, AFFILIATE_ACCOUNT_SLUG, SYNDICATED_ITEM_SLUG, URL (required)
      --unique-id text         field uniqueId of the body: text (required)
      --url text               field url of the body: text
```
