<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet calendar-sync

Calendar sync operations

```text
wink extranet calendar-sync [command]
```

Options:

```text
  -h, --help[=true|false]   help for calendar-sync
```


## wink extranet calendar-sync caldav

Returns the property's confirmed bookings rendered in iCalendar (iCal/ICS) format

```text
wink extranet calendar-sync caldav [flags]
```

```text
Returns the property's confirmed bookings rendered in iCalendar (iCal/ICS) format. Subscribe to this feed URL from your calendar application (Google Calendar, Apple Calendar, Outlook, etc.) to display bookings as calendar events. Requires an access token with permission to read the property's bookings.

GET /api/cal/property/{managingEntityIdentifier}/booking/list
```

Examples:

```text
  wink extranet calendar-sync caldav
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for caldav
```


## wink extranet calendar-sync generate-cal-dav-auth

Generates a new CalDAV authentication passkey for the property

```text
wink extranet calendar-sync generate-cal-dav-auth [flags]
```

```text
Generates a new CalDAV authentication passkey for the property. The updated feed URL and passkey are returned immediately. Any previously issued passkey and calendar subscriptions using the old passkey will stop working and must be resubscribed with the new details.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/caldav/auth/regen
```

Examples:

```text
  wink extranet calendar-sync generate-cal-dav-auth
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for generate-cal-dav-auth
```


## wink extranet calendar-sync show-cal-dav-auth

Retrieves the existing CalDAV connection details (authentication passkey and iCalendar feed URL) for the specified property

```text
wink extranet calendar-sync show-cal-dav-auth [flags]
```

```text
Retrieves the existing CalDAV connection details (authentication passkey and iCalendar feed URL) for the specified property. Returns 404 if the property has not yet configured CalDAV integration.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/caldav/auth
```

Examples:

```text
  wink extranet calendar-sync show-cal-dav-auth
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-cal-dav-auth
```
