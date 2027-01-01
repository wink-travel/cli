<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet add-on

Add on operations

```text
wink extranet add-on [command]
```

Options:

```text
  -h, --help[=true|false]   help for add-on
```


## wink extranet add-on add-multimedia

Attaches an existing image or video reference to the add-on by providing media metadata

```text
wink extranet add-on add-multimedia <add-on> [flags]
```

```text
Attaches an existing image or video reference to the add-on by providing media metadata. Binary upload is handled separately. Requires INVENTORY:WRITE permission.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/multimedia
```

Examples:

```text
  wink extranet add-on add-multimedia <add-on> --data @body.json
```

Options:

```text
      --angle text                   field angle of the body: text
      --category text                field category of the body: text
      --data string                  the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]         show the request that would be sent, and send nothing
      --height number                field height of the body: a whole number (required)
  -h, --help[=true|false]            help for add-multimedia
      --identifier text              field identifier of the body: text (required)
      --is-landscape[=true|false]    field isLandscape of the body: true or false
      --lifestyle-type text          field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --multimedia-identifier text   field multimediaIdentifier of the body: text (required)
      --published[=true|false]       field published of the body: true or false
      --sort number                  field sort of the body: a whole number (required)
      --source text                  field source of the body: text; one of YOUTUBE, CDN (required)
      --type text                    field type of the body: text; one of IMAGE, VIDEO, AUDIO, RAW (required)
      --width number                 field width of the body: a whole number (required)
```


## wink extranet add-on create

Creates a new add-on for the property with the provided details

```text
wink extranet add-on create [flags]
```

```text
Creates a new add-on for the property with the provided details. Returns the created add-on record. An active add-on on a venue category that no published, active venue can sell is rejected with 400 and a code of NO_PUBLISHED_VENUE, VENUE_DRAFT or VENUE_INACTIVE. Requires INVENTORY:WRITE permission on the property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/add-on
```

Examples:

```text
  wink extranet add-on create --data @body.json
```

Options:

```text
      --active[=true|false]               field active of the body: true or false (required)
      --applicable-end date               field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date             field applicableStart of the body: a date, YYYY-MM-DD
      --category text                     field category of the body: text; one of GUEST_ROOM, ADD_ON, MEETING_ROOM, RESTAURANT, SPA, ATTRACTION, PLACE, ACTIVITY
      --closes text                       field closes of the body: text
      --commissionable[=true|false]       field commissionable of the body: true or false (required)
      --data string                       the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]              show the request that would be sent, and send nothing
      --featured-ind[=true|false]         field featuredInd of the body: true or false (required)
  -h, --help[=true|false]                 help for create
      --mandatory[=true|false]            field mandatory of the body: true or false (required)
      --max-pax number                    field maxPax of the body: a whole number
      --min-pax number                    field minPax of the body: a whole number
      --name text                         field name of the body: text (required)
      --opens text                        field opens of the body: text
      --pricing-type text                 field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR (required)
      --requires-time-slot[=true|false]   field requiresTimeSlot of the body: true or false (required)
      --sort number                       field sort of the body: a whole number
```


## wink extranet add-on create-draft

Creates an empty DRAFT add-on under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet add-on create-draft [flags]
```

```text
Creates an empty DRAFT add-on under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the add-on stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/draft
```

Examples:

```text
  wink extranet add-on create-draft
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft
```


## wink extranet add-on list

Retrieves a list of all add-ons configured for the specified property

```text
wink extranet add-on list [flags]
```

```text
Retrieves a list of all add-ons configured for the specified property. Requires INVENTORY:READ permission on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/list
```

Examples:

```text
  wink extranet add-on list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet add-on patch-active

Incrementally updates only the active availability flag of an add-on

```text
wink extranet add-on patch-active <add-on> [flags]
```

```text
Incrementally updates only the active availability flag of an add-on. Draft-friendly. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/active
```

Examples:

```text
  wink extranet add-on patch-active <add-on> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet add-on patch-configuration

Incrementally updates only the configuration section (name, category and venue, pricing type, base and discounted price, time-slot requirement, mandatory flag, active flag, commissionable flag, featured indicator) of an add-on

```text
wink extranet add-on patch-configuration <add-on> [flags]
```

```text
Incrementally updates only the configuration section (name, category and venue, pricing type, base and discounted price, time-slot requirement, mandatory flag, active flag, commissionable flag, featured indicator) of an add-on. Draft-friendly: an incomplete add-on persists as a DRAFT and is promoted to PUBLISHED once complete. Send the add-on's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/configuration
```

Examples:

```text
  wink extranet add-on patch-configuration <add-on> --data @body.json
```

Options:

```text
      --active[=true|false]               field active of the body: true or false (required)
      --category text                     field category of the body: text; one of GUEST_ROOM, ADD_ON, MEETING_ROOM, RESTAURANT, SPA, ATTRACTION, PLACE, ACTIVITY
      --commissionable[=true|false]       field commissionable of the body: true or false (required)
      --data string                       the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]              show the request that would be sent, and send nothing
      --featured-ind[=true|false]         field featuredInd of the body: true or false (required)
  -h, --help[=true|false]                 help for patch-configuration
      --if-match string                   only if the record still has this version: its version field, sent as the If-Match header
      --mandatory[=true|false]            field mandatory of the body: true or false (required)
      --name text                         field name of the body: text (required)
      --pricing-type text                 field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR (required)
      --requires-time-slot[=true|false]   field requiresTimeSlot of the body: true or false (required)
```


## wink extranet add-on patch-descriptions

Incrementally updates only the localized descriptions section of an add-on

```text
wink extranet add-on patch-descriptions <add-on> [flags]
```

```text
Incrementally updates only the localized descriptions section of an add-on. Draft-friendly; promotes a DRAFT to PUBLISHED once the add-on becomes complete. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/descriptions
```

Examples:

```text
  wink extranet add-on patch-descriptions <add-on> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet add-on patch-eligibility

Incrementally updates only the eligibility section (room-type and rate-plan availability restrictions; empty means available to all) of an add-on

```text
wink extranet add-on patch-eligibility <add-on> [flags]
```

```text
Incrementally updates only the eligibility section (room-type and rate-plan availability restrictions; empty means available to all) of an add-on. Draft-friendly. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/eligibility
```

Examples:

```text
  wink extranet add-on patch-eligibility <add-on> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-eligibility
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet add-on patch-multimedia

Replaces the full ordered media list of an add-on

```text
wink extranet add-on patch-multimedia <add-on> [flags]
```

```text
Replaces the full ordered media list of an add-on. Draft-friendly; promotes a DRAFT to PUBLISHED once the add-on becomes complete. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/multimedia-section
```

Examples:

```text
  wink extranet add-on patch-multimedia <add-on> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet add-on patch-restrictions

Incrementally updates only the restrictions section (date-range availability restrictions and min/max group size; empty or omitted date ranges means available on every date, 0 min/max pax means no restriction) of an add-on

```text
wink extranet add-on patch-restrictions <add-on> [flags]
```

```text
Incrementally updates only the restrictions section (date-range availability restrictions and min/max group size; empty or omitted date ranges means available on every date, 0 min/max pax means no restriction) of an add-on. Draft-friendly. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/restrictions
```

Examples:

```text
  wink extranet add-on patch-restrictions <add-on> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-restrictions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --max-pax number         field maxPax of the body: a whole number
      --min-pax number         field minPax of the body: a whole number
```


## wink extranet add-on patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an add-on

```text
wink extranet add-on patch-schedule <add-on> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an add-on. Draft-friendly. Send the add-on's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/schedule
```

Examples:

```text
  wink extranet add-on patch-schedule <add-on> --data @body.json
```

Options:

```text
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --closes text                             field closes of the body: text
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
  -h, --help[=true|false]                       help for patch-schedule
      --if-match string                         only if the record still has this version: its version field, sent as the If-Match header
      --opens text                              field opens of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false (required)
```


## wink extranet add-on remove

Removes the specified add-on from the property

```text
wink extranet add-on remove <add-on> [flags]
```

```text
Removes the specified add-on from the property. Returns confirmation of the deletion. Requires INVENTORY:WRITE permission on the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}
```

Examples:

```text
  wink extranet add-on remove <add-on>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet add-on remove-multimedia

Removes a media entry from the add-on by detaching it but not deleting the asset file

```text
wink extranet add-on remove-multimedia <multimedia> [flags]
```

```text
Removes a media entry from the add-on by detaching it but not deleting the asset file. Returns the updated add-on. Requires INVENTORY:WRITE permission.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet add-on remove-multimedia <multimedia> --add-on <add-on>
```

Options:

```text
      --add-on string          add-on of the path
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-multimedia
```


## wink extranet add-on show

Retrieves a single add-on belonging to the property by its identifier

```text
wink extranet add-on show <add-on> [flags]
```

```text
Retrieves a single add-on belonging to the property by its identifier. Requires INVENTORY:READ permission on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}
```

Examples:

```text
  wink extranet add-on show <add-on>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet add-on update

Replaces the specified add-on with the supplied details

```text
wink extranet add-on update <add-on> [flags]
```

```text
Replaces the specified add-on with the supplied details. Returns the updated add-on record. An active add-on on a venue category that no published, active venue can sell is rejected with 400 and a code of NO_PUBLISHED_VENUE, VENUE_DRAFT or VENUE_INACTIVE. Requires INVENTORY:WRITE permission on the property. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}
```

Examples:

```text
  wink extranet add-on update <add-on> --data @body.json
```

Options:

```text
      --active[=true|false]               field active of the body: true or false (required)
      --applicable-end date               field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date             field applicableStart of the body: a date, YYYY-MM-DD
      --category text                     field category of the body: text; one of GUEST_ROOM, ADD_ON, MEETING_ROOM, RESTAURANT, SPA, ATTRACTION, PLACE, ACTIVITY
      --closes text                       field closes of the body: text
      --commissionable[=true|false]       field commissionable of the body: true or false (required)
      --data string                       the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]              show the request that would be sent, and send nothing
      --featured-ind[=true|false]         field featuredInd of the body: true or false (required)
  -h, --help[=true|false]                 help for update
      --if-match string                   only if the record still has this version: its version field, sent as the If-Match header
      --mandatory[=true|false]            field mandatory of the body: true or false (required)
      --max-pax number                    field maxPax of the body: a whole number
      --min-pax number                    field minPax of the body: a whole number
      --name text                         field name of the body: text (required)
      --opens text                        field opens of the body: text
      --pricing-type text                 field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR (required)
      --requires-time-slot[=true|false]   field requiresTimeSlot of the body: true or false (required)
      --sort number                       field sort of the body: a whole number
```


## wink extranet add-on update-multimedia

Updates the metadata (title, description, alt text) of a media entry already attached to the add-on

```text
wink extranet add-on update-multimedia <multimedia> [flags]
```

```text
Updates the metadata (title, description, alt text) of a media entry already attached to the add-on. Requires INVENTORY:WRITE permission.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet add-on update-multimedia <multimedia> --add-on <add-on> --data @body.json
```

Options:

```text
      --add-on string                add-on of the path
      --angle text                   field angle of the body: text
      --category text                field category of the body: text
      --data string                  the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]         show the request that would be sent, and send nothing
      --height number                field height of the body: a whole number (required)
  -h, --help[=true|false]            help for update-multimedia
      --identifier text              field identifier of the body: text (required)
      --is-landscape[=true|false]    field isLandscape of the body: true or false
      --lifestyle-type text          field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --multimedia-identifier text   field multimediaIdentifier of the body: text (required)
      --published[=true|false]       field published of the body: true or false
      --sort number                  field sort of the body: a whole number (required)
      --source text                  field source of the body: text; one of YOUTUBE, CDN (required)
      --type text                    field type of the body: text; one of IMAGE, VIDEO, AUDIO, RAW (required)
      --width number                 field width of the body: a whole number (required)
```


## wink extranet add-on upload-binary-media

Uploads one or more multipart image or video files to the Wink CDN and attaches them to the add-on

```text
wink extranet add-on upload-binary-media <add-on> [flags]
```

```text
Uploads one or more multipart image or video files to the Wink CDN and attaches them to the add-on. Returns the updated add-on with the new media. Requires INVENTORY:WRITE permission.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/add-on/{addOnIdentifier}/multimedia
```

Examples:

```text
  wink extranet add-on upload-binary-media <add-on> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-binary-media
```
