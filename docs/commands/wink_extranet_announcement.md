<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet announcement

Announcement operations

```text
wink extranet announcement [command]
```

Options:

```text
  -h, --help[=true|false]   help for announcement
```


## wink extranet announcement create

Creates a new date-based announcement for the given property from the supplied request

```text
wink extranet announcement create [flags]
```

```text
Creates a new date-based announcement for the given property from the supplied request. Announcements can be scheduled for specific date ranges or configured to always display. Requires CONTENT:WRITE on the managing entity. Returns HTTP 201 with the created announcement including its generated identifier.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/announcement
```

Examples:

```text
  wink extranet announcement create --data @body.json
```

Options:

```text
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
      --end-date date              field endDate of the body: a date, YYYY-MM-DD
  -h, --help[=true|false]          help for create
      --show-always[=true|false]   field showAlways of the body: true or false
      --show-title[=true|false]    field showTitle of the body: true or false
      --start-date date            field startDate of the body: a date, YYYY-MM-DD
```


## wink extranet announcement list

Returns all announcements configured for the given property

```text
wink extranet announcement list [flags]
```

```text
Returns all announcements configured for the given property. Requires CONTENT:READ on the managing entity. Returns an empty array if no announcements are configured.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/list
```

Examples:

```text
  wink extranet announcement list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet announcement pause

Pauses an announcement of the given property

```text
wink extranet announcement pause <announcement> [flags]
```

```text
Pauses an announcement of the given property. A paused announcement is kept and still listed to the property with paused=true, but it is not shown to travelers until it is unpaused. Pausing an announcement that is already paused changes nothing. Requires CONTENT:WRITE on the managing entity.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/{announcementIdentifier}/pause
```

Examples:

```text
  wink extranet announcement pause <announcement>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for pause
```


## wink extranet announcement remove

Permanently removes an announcement by its identifier from the given property

```text
wink extranet announcement remove <announcement> [flags]
```

```text
Permanently removes an announcement by its identifier from the given property. After deletion, the announcement is no longer visible to travelers. The removed announcement record is returned for audit and event sourcing purposes. Requires CONTENT:WRITE on the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/{announcementIdentifier}
```

Examples:

```text
  wink extranet announcement remove <announcement>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet announcement show

Returns a single announcement by its identifier, including all configured dates, content in all languages, and visibility settings

```text
wink extranet announcement show <announcement> [flags]
```

```text
Returns a single announcement by its identifier, including all configured dates, content in all languages, and visibility settings. Requires CONTENT:READ on the managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/{announcementIdentifier}
```

Examples:

```text
  wink extranet announcement show <announcement>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet announcement unpause

Unpauses an announcement of the given property, so travelers see it again under its existing dates (or always, when showAlways is set)

```text
wink extranet announcement unpause <announcement> [flags]
```

```text
Unpauses an announcement of the given property, so travelers see it again under its existing dates (or always, when showAlways is set). Unpausing an announcement that is not paused changes nothing. Requires CONTENT:WRITE on the managing entity.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/{announcementIdentifier}/unpause
```

Examples:

```text
  wink extranet announcement unpause <announcement>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for unpause
```


## wink extranet announcement update

Updates an existing announcement identified by its identifier for the given property

```text
wink extranet announcement update <announcement> [flags]
```

```text
Updates an existing announcement identified by its identifier for the given property. All fields in the request replace the corresponding announcement fields. Requires CONTENT:WRITE on the managing entity.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/announcement/{announcementIdentifier}
```

Examples:

```text
  wink extranet announcement update <announcement> --data @body.json
```

Options:

```text
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
      --end-date date              field endDate of the body: a date, YYYY-MM-DD
  -h, --help[=true|false]          help for update
      --show-always[=true|false]   field showAlways of the body: true or false
      --show-title[=true|false]    field showTitle of the body: true or false
      --start-date date            field startDate of the body: a date, YYYY-MM-DD
```
