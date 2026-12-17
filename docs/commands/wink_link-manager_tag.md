<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink link-manager tag

Tag operations

```text
wink link-manager tag [command]
```

Options:

```text
  -h, --help[=true|false]   help for tag
```


## wink link-manager tag create-syndication-category

Creates a new syndication category for the managing entity and returns the persisted record

```text
wink link-manager tag create-syndication-category [flags]
```

```text
Creates a new syndication category for the managing entity and returns the persisted record.

POST /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/category
```

Examples:

```text
  wink link-manager tag create-syndication-category --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-syndication-category
      --name text              field name of the body: text (required)
```


## wink link-manager tag list-syndication-categories

Returns all syndication categories owned by the managing entity, used to tag and filter WinkLinks content

```text
wink link-manager tag list-syndication-categories [flags]
```

```text
Returns all syndication categories owned by the managing entity, used to tag and filter WinkLinks content.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/category/list
```

Examples:

```text
  wink link-manager tag list-syndication-categories
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-syndication-categories
```


## wink link-manager tag remove-syndication-category

Removes the syndication category identified by its identifier from the managing entity

```text
wink link-manager tag remove-syndication-category <syndication-category> [flags]
```

```text
Removes the syndication category identified by its identifier from the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/category/{syndicationCategoryIdentifier}
```

Examples:

```text
  wink link-manager tag remove-syndication-category <syndication-category>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-syndication-category
```


## wink link-manager tag show-syndication-category

Returns a single syndication category by its identifier within the managing entity

```text
wink link-manager tag show-syndication-category <syndication-category> [flags]
```

```text
Returns a single syndication category by its identifier within the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/category/{syndicationCategoryIdentifier}
```

Examples:

```text
  wink link-manager tag show-syndication-category <syndication-category>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-syndication-category
```


## wink link-manager tag update-syndication-category

Updates an existing syndication category identified by its identifier and returns the updated record

```text
wink link-manager tag update-syndication-category <syndication-category> [flags]
```

```text
Updates an existing syndication category identified by its identifier and returns the updated record.

PUT /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/category/{syndicationCategoryIdentifier}
```

Examples:

```text
  wink link-manager tag update-syndication-category <syndication-category> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-syndication-category
      --name text              field name of the body: text (required)
```
