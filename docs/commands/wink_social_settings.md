<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink social settings

Settings operations

```text
wink social settings [command]
```

Options:

```text
  -h, --help[=true|false]   help for settings
```


## wink social settings create-managed-social-settings

Creates the initial managed-social settings for the managing entity and returns the persisted configuration

```text
wink social settings create-managed-social-settings [flags]
```

```text
Creates the initial managed-social settings for the managing entity and returns the persisted configuration.

POST /api/managing-entity/{managingEntityIdentifier}/social/settings
```

Examples:

```text
  wink social settings create-managed-social-settings --data @body.json
```

Options:

```text
      --auto-approve[=true|false]          field autoApprove of the body: true or false
      --customization-identifier text      field customizationIdentifier of the body: text (required)
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
  -h, --help[=true|false]                  help for create-managed-social-settings
      --notification-email text            field notificationEmail of the body: text (required)
      --notification-name text             field notificationName of the body: text (required)
      --number-of-posts-per-month number   field numberOfPostsPerMonth of the body: a whole number
      --place-id text                      field placeId of the body: text
```


## wink social settings show-managed-social-settings

Returns the managed-social settings configured for the given managing entity

```text
wink social settings show-managed-social-settings [flags]
```

```text
Returns the managed-social settings configured for the given managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/social/settings
```

Examples:

```text
  wink social settings show-managed-social-settings
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-managed-social-settings
```


## wink social settings update-managed-social-settings

Applies partial changes to the managing entity's existing managed-social settings and returns the updated configuration

```text
wink social settings update-managed-social-settings [flags]
```

```text
Applies partial changes to the managing entity's existing managed-social settings and returns the updated configuration.

PATCH /api/managing-entity/{managingEntityIdentifier}/social/settings
```

Examples:

```text
  wink social settings update-managed-social-settings --data @body.json
```

Options:

```text
      --auto-approve[=true|false]          field autoApprove of the body: true or false
      --customization-identifier text      field customizationIdentifier of the body: text (required)
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
  -h, --help[=true|false]                  help for update-managed-social-settings
      --notification-email text            field notificationEmail of the body: text (required)
      --notification-name text             field notificationName of the body: text (required)
      --number-of-posts-per-month number   field numberOfPostsPerMonth of the body: a whole number
      --place-id text                      field placeId of the body: text
```
