<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet scheduler

Scheduler operations

```text
wink extranet scheduler [command]
```

Options:

```text
  -h, --help[=true|false]   help for scheduler
```


## wink extranet scheduler create-schedule-item

Creates a new calendar item (schedule event) for a piece of inventory such as a meeting room, restaurant, spa, activity, attraction or place

```text
wink extranet scheduler create-schedule-item <inventory> [flags]
```

```text
Creates a new calendar item (schedule event) for a piece of inventory such as a meeting room, restaurant, spa, activity, attraction or place. The item is persisted and returned with a generated identifier. Supports recurring events via the recurrenceRule parameter.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/schedule/{inventoryIdentifier}
```

Examples:

```text
  wink extranet scheduler create-schedule-item <inventory> --data @body.json
```

Options:

```text
      --attendees number          field attendees of the body: a whole number (required)
      --booking-identifier text   field bookingIdentifier of the body: text (required)
      --data string               the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]      show the request that would be sent, and send nothing
      --end time                  field end of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --end-timezone text         field endTimezone of the body: text (required)
  -h, --help[=true|false]         help for create-schedule-item
      --is-all-day[=true|false]   field isAllDay of the body: true or false (required)
      --recurrence-id text        field recurrenceId of the body: text
      --recurrence-rule text      field recurrenceRule of the body: text
      --start time                field start of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --start-timezone text       field startTimezone of the body: text (required)
      --type text                 field type of the body: text; one of GUEST_ROOM, ADD_ON, MEETING_ROOM, RESTAURANT, SPA, ATTRACTION, PLACE, ACTIVITY (required)
```


## wink extranet scheduler list-schedule-items

Returns all calendar items for a piece of inventory (meeting room, restaurant, spa, activity, attraction or place) that fall within the requested start and end date range

```text
wink extranet scheduler list-schedule-items <inventory> [flags]
```

```text
Returns all calendar items for a piece of inventory (meeting room, restaurant, spa, activity, attraction or place) that fall within the requested start and end date range. This operation is useful for displaying a calendar view of availability and bookings.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/schedule/{inventoryIdentifier}/list
```

Examples:

```text
  wink extranet scheduler list-schedule-items <inventory> --start <start> --end <end>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --end time               query parameter end: a date and time, such as 2026-01-31T09:30:00Z (required)
  -h, --help[=true|false]      help for list-schedule-items
      --start time             query parameter start: a date and time, such as 2026-01-31T09:30:00Z (required)
```


## wink extranet scheduler remove-schedule-item

Removes a calendar item identified by its identifier from the inventory's schedule

```text
wink extranet scheduler remove-schedule-item <identifier> [flags]
```

```text
Removes a calendar item identified by its identifier from the inventory's schedule. The operation is permanent and cannot be undone. Returns the deleted item.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/schedule/{inventoryIdentifier}/item/{identifier}
```

Examples:

```text
  wink extranet scheduler remove-schedule-item <identifier> --inventory <inventory>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-schedule-item
      --inventory string       inventory of the path
```


## wink extranet scheduler update-schedule-item

Updates an existing calendar item identified by its identifier on a piece of inventory

```text
wink extranet scheduler update-schedule-item <identifier> [flags]
```

```text
Updates an existing calendar item identified by its identifier on a piece of inventory. Allows modifying the event timing, timezone, and attendee count. Returns the updated item.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/schedule/{inventoryIdentifier}/item/{identifier}
```

Examples:

```text
  wink extranet scheduler update-schedule-item <identifier> --inventory <inventory> --data @body.json
```

Options:

```text
      --attendees number          field attendees of the body: a whole number (required)
      --data string               the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]      show the request that would be sent, and send nothing
      --end time                  field end of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --end-timezone text         field endTimezone of the body: text (required)
  -h, --help[=true|false]         help for update-schedule-item
      --inventory string          inventory of the path
      --is-all-day[=true|false]   field isAllDay of the body: true or false (required)
      --start time                field start of the body: a date and time, such as 2026-01-31T09:30:00Z (required)
      --start-timezone text       field startTimezone of the body: text (required)
```
