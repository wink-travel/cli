<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink social post

Post operations

```text
wink social post [command]
```

Options:

```text
  -h, --help[=true|false]   help for post
```


## wink social post create-managed-social-post

Creates a new managed social post for the account, recording the authenticated user as its author

```text
wink social post create-managed-social-post [flags]
```

```text
Creates a new managed social post for the account, recording the authenticated user as its author.

POST /api/managing-entity/{managingEntityIdentifier}/social/post
```

Examples:

```text
  wink social post create-managed-social-post --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text (required)
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for create-managed-social-post
      --platform text                   field platform of the body: text; one of WINK_LINKS, FACEBOOK, INSTAGRAM (required)
      --post-type text                  field postType of the body: text; one of TRANSACTIONAL, AWARENESS, SENTIMENT (required)
      --scheduled-date time             field scheduledDate of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --timezone text                   field timezone of the body: text (required)
      --tone-of-voice text              field toneOfVoice of the body: text; one of NEUTRAL, FRIENDLY, LUXURY, FOODIE, ADVENTUROUS, FAMILY, ROMANTIC, HUMOROUS, ECO, LOCAL_INSIDER, INCLUSIVE, BUDGET (required)
      --type text                       field type of the body: text; one of MANUAL, TRANSACTIONAL, AWARENESS, SENTIMENT (required)
```


## wink social post search-managed-social-post-calendar

Returns the account's posts falling within the requested date range for calendar display

```text
wink social post search-managed-social-post-calendar [flags]
```

```text
Returns the account's posts falling within the requested date range for calendar display.

POST /api/managing-entity/{managingEntityIdentifier}/social/post/calendar
```

Examples:

```text
  wink social post search-managed-social-post-calendar --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end-date time          field endDate of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
  -h, --help[=true|false]      help for search-managed-social-post-calendar
      --start-date time        field startDate of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
```


## wink social post search-managed-social-posts

Returns a paginated page of scheduled posts for the account driven by the supplied search/filter state

```text
wink social post search-managed-social-posts [flags]
```

```text
Returns a paginated page of scheduled posts for the account driven by the supplied search/filter state.

POST /api/managing-entity/{managingEntityIdentifier}/social/post/grid
```

Examples:

```text
  wink social post search-managed-social-posts --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for search-managed-social-posts
      --paginate[=true|false]   fetch every page of the list and merge them into one
      --skip number             field skip of the body: a whole number
      --take number             field take of the body: a whole number
      --term text               field term of the body: text
```


## wink social post show-managed-social-post

Returns a single managed social post by its identifier for the account

```text
wink social post show-managed-social-post <post> [flags]
```

```text
Returns a single managed social post by its identifier for the account.

GET /api/managing-entity/{managingEntityIdentifier}/social/post/{postIdentifier}
```

Examples:

```text
  wink social post show-managed-social-post <post>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-managed-social-post
```


## wink social post update-managed-social-post

Updates an existing managed social post identified by its identifier with the supplied content

```text
wink social post update-managed-social-post <post> [flags]
```

```text
Updates an existing managed social post identified by its identifier with the supplied content.

PATCH /api/managing-entity/{managingEntityIdentifier}/social/post/{postIdentifier}
```

Examples:

```text
  wink social post update-managed-social-post <post> --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text (required)
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for update-managed-social-post
      --platform text                   field platform of the body: text; one of WINK_LINKS, FACEBOOK, INSTAGRAM (required)
      --post-type text                  field postType of the body: text; one of TRANSACTIONAL, AWARENESS, SENTIMENT (required)
      --scheduled-date time             field scheduledDate of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --timezone text                   field timezone of the body: text (required)
      --tone-of-voice text              field toneOfVoice of the body: text; one of NEUTRAL, FRIENDLY, LUXURY, FOODIE, ADVENTUROUS, FAMILY, ROMANTIC, HUMOROUS, ECO, LOCAL_INSIDER, INCLUSIVE, BUDGET (required)
      --type text                       field type of the body: text; one of MANUAL, TRANSACTIONAL, AWARENESS, SENTIMENT (required)
```


## wink social post update-managed-social-post-status

Bulk-updates the status (e.g. scheduled, paused, cancelled) of one or more posts for the account

```text
wink social post update-managed-social-post-status [flags]
```

```text
Bulk-updates the status (e.g. scheduled, paused, cancelled) of one or more posts for the account.

PATCH /api/managing-entity/{managingEntityIdentifier}/social/post/status
```

Examples:

```text
  wink social post update-managed-social-post-status --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-managed-social-post-status
      --mode text              field mode of the body: text; one of ALL, PAGE
      --status text            field status of the body: text; one of DRAFT, PENDING_APPROVAL, APPROVED, REJECTED, PAUSED, PUBLISHED, FAILED (required)
```
