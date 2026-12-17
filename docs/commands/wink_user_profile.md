<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink user profile

Profile operations

```text
wink user profile [command]
```

Options:

```text
  -h, --help[=true|false]   help for profile
```


## wink user profile show

Retrieves the authenticated user's complete profile including personal details, preferences, and contact information

```text
wink user profile show [flags]
```

```text
Retrieves the authenticated user's complete profile including personal details, preferences, and contact information. Returns HTTP 404 if no profile exists.

GET /api/profile
```

Examples:

```text
  wink user profile show
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink user profile show-user-profile

Returns the authenticated user's profile data

```text
wink user profile show-user-profile [flags]
```

```text
Returns the authenticated user's profile data.

GET /api/user-settings/profile
```

Examples:

```text
  wink user profile show-user-profile
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-user-profile
```


## wink user profile update

Updates the authenticated user's profile with the provided information

```text
wink user profile update [flags]
```

```text
Updates the authenticated user's profile with the provided information. Persists personal details, preferences, and sharing settings. Returns the updated profile.

PUT /api/profile
```

Examples:

```text
  wink user profile update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
      --share[=true|false]     field share of the body: true or false (required)
```


## wink user profile update-user-profile

Updates the authenticated user's profile with the supplied values and returns the saved profile

```text
wink user profile update-user-profile [flags]
```

```text
Updates the authenticated user's profile with the supplied values and returns the saved profile.

PATCH /api/user-settings/profile
```

Examples:

```text
  wink user profile update-user-profile --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --first-name text        field firstName of the body: text (required)
  -h, --help[=true|false]      help for update-user-profile
      --last-name text         field lastName of the body: text (required)
      --username text          field username of the body: text (required)
```
