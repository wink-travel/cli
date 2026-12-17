<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet meeting-room

Meeting room operations

```text
wink extranet meeting-room [command]
```

Options:

```text
  -h, --help[=true|false]   help for meeting-room
```


## wink extranet meeting-room create

Persists a new meeting room for the property and returns the created record

```text
wink extranet meeting-room create [flags]
```

```text
Persists a new meeting room for the property and returns the created record.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room
```

Examples:

```text
  wink extranet meeting-room create --data @body.json
```

Options:

```text
      --access text                             field access of the body: text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --area number                             field area of the body: a number (required)
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dedicated-ind[=true|false]              field dedicatedInd of the body: true or false (required)
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --featured-ind[=true|false]               field featuredInd of the body: true or false (required)
      --height number                           field height of the body: a number (required)
  -h, --help[=true|false]                       help for create
      --irregular[=true|false]                  field irregular of the body: true or false (required)
      --length number                           field length of the body: a number (required)
      --lifestyle-type text                     field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --meeting-room-capacity number            field meetingRoomCapacity of the body: a whole number (required)
      --meeting-room-level text                 field meetingRoomLevel of the body: text
      --meeting-room-type-code text             field meetingRoomTypeCode of the body: text (required)
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
      --width number                            field width of the body: a number (required)
```


## wink extranet meeting-room create-draft

Creates an empty DRAFT meeting room under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet meeting-room create-draft [flags]
```

```text
Creates an empty DRAFT meeting room under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the meeting room stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/draft
```

Examples:

```text
  wink extranet meeting-room create-draft
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft
```


## wink extranet meeting-room list

Returns every meeting room configured for the given property

```text
wink extranet meeting-room list [flags]
```

```text
Returns every meeting room configured for the given property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/list
```

Examples:

```text
  wink extranet meeting-room list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet meeting-room list-pairs

Returns the property's meeting rooms as lightweight identifier/name pairs, suited for dropdowns

```text
wink extranet meeting-room list-pairs [flags]
```

```text
Returns the property's meeting rooms as lightweight identifier/name pairs, suited for dropdowns.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/list/pair
```

Examples:

```text
  wink extranet meeting-room list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet meeting-room patch-active

Incrementally updates only the active availability flag of a meeting room

```text
wink extranet meeting-room patch-active <meeting-room> [flags]
```

```text
Incrementally updates only the active availability flag of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/active
```

Examples:

```text
  wink extranet meeting-room patch-active <meeting-room> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room patch-amenities

Incrementally updates only the amenities section (OTA specification codes) of a meeting room

```text
wink extranet meeting-room patch-amenities <meeting-room> [flags]
```

```text
Incrementally updates only the amenities section (OTA specification codes) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/amenities
```

Examples:

```text
  wink extranet meeting-room patch-amenities <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-amenities
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room patch-configuration

Incrementally updates only the configuration section (name, type/level/access codes, capacity, physical dimensions, dedicated/irregular flags, active flag, featured indicator) of a meeting room

```text
wink extranet meeting-room patch-configuration <meeting-room> [flags]
```

```text
Incrementally updates only the configuration section (name, type/level/access codes, capacity, physical dimensions, dedicated/irregular flags, active flag, featured indicator) of a meeting room. Draft-friendly: an incomplete meeting room persists as a DRAFT and is promoted to PUBLISHED once complete. Send the meeting room's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/configuration
```

Examples:

```text
  wink extranet meeting-room patch-configuration <meeting-room> --data @body.json
```

Options:

```text
      --access text                    field access of the body: text
      --active[=true|false]            field active of the body: true or false (required)
      --area number                    field area of the body: a number (required)
      --data string                    the JSON request body: @file, - for standard input, or the JSON itself
      --dedicated-ind[=true|false]     field dedicatedInd of the body: true or false (required)
      --dry-run[=true|false]           show the request that would be sent, and send nothing
      --featured-ind[=true|false]      field featuredInd of the body: true or false (required)
      --height number                  field height of the body: a number (required)
  -h, --help[=true|false]              help for patch-configuration
      --if-match string                only if the record still has this version: its version field, sent as the If-Match header
      --irregular[=true|false]         field irregular of the body: true or false (required)
      --length number                  field length of the body: a number (required)
      --meeting-room-capacity number   field meetingRoomCapacity of the body: a whole number (required)
      --meeting-room-level text        field meetingRoomLevel of the body: text
      --meeting-room-type-code text    field meetingRoomTypeCode of the body: text (required)
      --name text                      field name of the body: text (required)
      --width number                   field width of the body: a number (required)
```


## wink extranet meeting-room patch-descriptions

Incrementally updates only the localized descriptions section of a meeting room

```text
wink extranet meeting-room patch-descriptions <meeting-room> [flags]
```

```text
Incrementally updates only the localized descriptions section of a meeting room. Draft-friendly; promotes a DRAFT to PUBLISHED once the meeting room becomes complete. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/descriptions
```

Examples:

```text
  wink extranet meeting-room patch-descriptions <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point) of a meeting room

```text
wink extranet meeting-room patch-distribution <meeting-room> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/distribution
```

Examples:

```text
  wink extranet meeting-room patch-distribution <meeting-room> --data @body.json
```

Options:

```text
      --bookable[=true|false]         field bookable of the body: true or false (required)
      --commissionable[=true|false]   field commissionable of the body: true or false (required)
      --data string                   the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for patch-distribution
      --if-match string               only if the record still has this version: its version field, sent as the If-Match header
      --price-point text              field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
```


## wink extranet meeting-room patch-multimedia

Replaces the full ordered media list of a meeting room

```text
wink extranet meeting-room patch-multimedia <meeting-room> [flags]
```

```text
Replaces the full ordered media list of a meeting room. Draft-friendly; promotes a DRAFT to PUBLISHED once the meeting room becomes complete. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/multimedia
```

Examples:

```text
  wink extranet meeting-room patch-multimedia <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a meeting room

```text
wink extranet meeting-room patch-proximity <meeting-room> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/proximity
```

Examples:

```text
  wink extranet meeting-room patch-proximity <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet meeting-room patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of a meeting room

```text
wink extranet meeting-room patch-recognition <meeting-room> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/recognition
```

Examples:

```text
  wink extranet meeting-room patch-recognition <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a meeting room

```text
wink extranet meeting-room patch-schedule <meeting-room> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/schedule
```

Examples:

```text
  wink extranet meeting-room patch-schedule <meeting-room> --data @body.json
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


## wink extranet meeting-room patch-social

Incrementally updates only the social section (social network account links) of a meeting room

```text
wink extranet meeting-room patch-social <meeting-room> [flags]
```

```text
Incrementally updates only the social section (social network account links) of a meeting room. Draft-friendly. Send the meeting room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/social
```

Examples:

```text
  wink extranet meeting-room patch-social <meeting-room> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet meeting-room remove

Removes the meeting room identified by its identifier from the property

```text
wink extranet meeting-room remove <meeting-room> [flags]
```

```text
Removes the meeting room identified by its identifier from the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}
```

Examples:

```text
  wink extranet meeting-room remove <meeting-room>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet meeting-room remove-multimedia

Detaches the media entry identified by its identifier from the meeting room

```text
wink extranet meeting-room remove-multimedia <multimedia> [flags]
```

```text
Detaches the media entry identified by its identifier from the meeting room.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet meeting-room remove-multimedia <multimedia> --meeting-room <meeting-room>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-multimedia
      --meeting-room string    meeting-room of the path
```


## wink extranet meeting-room show

Loads a single meeting room by its identifier

```text
wink extranet meeting-room show <meeting-room> [flags]
```

```text
Loads a single meeting room by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}
```

Examples:

```text
  wink extranet meeting-room show <meeting-room>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet meeting-room update

Replaces the stored meeting room identified by its identifier with the supplied values

```text
wink extranet meeting-room update <meeting-room> [flags]
```

```text
Replaces the stored meeting room identified by its identifier with the supplied values. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}
```

Examples:

```text
  wink extranet meeting-room update <meeting-room> --data @body.json
```

Options:

```text
      --access text                             field access of the body: text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --area number                             field area of the body: a number (required)
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dedicated-ind[=true|false]              field dedicatedInd of the body: true or false (required)
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --featured-ind[=true|false]               field featuredInd of the body: true or false (required)
      --height number                           field height of the body: a number (required)
  -h, --help[=true|false]                       help for update
      --if-match string                         only if the record still has this version: its version field, sent as the If-Match header
      --irregular[=true|false]                  field irregular of the body: true or false (required)
      --length number                           field length of the body: a number (required)
      --lifestyle-type text                     field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --meeting-room-capacity number            field meetingRoomCapacity of the body: a whole number (required)
      --meeting-room-level text                 field meetingRoomLevel of the body: text
      --meeting-room-type-code text             field meetingRoomTypeCode of the body: text (required)
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
      --width number                            field width of the body: a number (required)
```


## wink extranet meeting-room upload-media

Uploads multipart media files to the meeting room

```text
wink extranet meeting-room upload-media <meeting-room> [flags]
```

```text
Uploads multipart media files to the meeting room. Accepts .gif, .jpg, .jpeg, .png, .bmp, .tif, .tiff, .avi, .mpeg, .mov, .mp4 and .mkv.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/meeting-room/{meetingRoomIdentifier}/multimedia
```

Examples:

```text
  wink extranet meeting-room upload-media <meeting-room> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
