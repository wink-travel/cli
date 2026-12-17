<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet guest-room

Guest room operations

```text
wink extranet guest-room [command]
```

Options:

```text
  -h, --help[=true|false]   help for guest-room
```


## wink extranet guest-room create

Creates a new room type under the given managing entity from the supplied request

```text
wink extranet guest-room create [flags]
```

```text
Creates a new room type under the given managing entity from the supplied request. Requires INVENTORY:WRITE and returns 201 with the created room.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type
```

Examples:

```text
  wink extranet guest-room create --data @body.json
```

Options:

```text
      --active[=true|false]                field active of the body: true or false (required)
      --bathroom-count number              field bathroomCount of the body: a whole number (required)
      --bookable[=true|false]              field bookable of the body: true or false (required)
      --commissionable[=true|false]        field commissionable of the body: true or false (required)
      --composite[=true|false]             field composite of the body: true or false (required)
      --composite-count number             field compositeCount of the body: a whole number (required)
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
      --featured-ind[=true|false]          field featuredInd of the body: true or false (required)
      --floor text                         field floor of the body: text
  -h, --help[=true|false]                  help for create
      --included-adult-occupancy number    field includedAdultOccupancy of the body: a whole number (required)
      --included-child-occupancy number    field includedChildOccupancy of the body: a whole number (required)
      --lifestyle-type text                field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --living-room-count number           field livingRoomCount of the body: a whole number (required)
      --max-adult-child-occupancy number   field maxAdultChildOccupancy of the body: a whole number
      --max-adult-occupancy number         field maxAdultOccupancy of the body: a whole number (required)
      --max-child-occupancy number         field maxChildOccupancy of the body: a whole number (required)
      --max-cribs number                   field maxCribs of the body: a whole number (required)
      --max-infant-occupancy number        field maxInfantOccupancy of the body: a whole number
      --max-occupancy number               field maxOccupancy of the body: a whole number (required)
      --max-rollaways number               field maxRollaways of the body: a whole number (required)
      --min-age-appropriate-code text      field minAgeAppropriateCode of the body: text
      --min-occupancy number               field minOccupancy of the body: a whole number (required)
      --name text                          field name of the body: text (required)
      --non-smoking[=true|false]           field nonSmoking of the body: true or false (required)
      --price-point text                   field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                field proximityCode of the body: text
      --quantity number                    field quantity of the body: a whole number (required)
      --room-architecture-code text        field roomArchitectureCode of the body: text (required)
      --room-category text                 field roomCategory of the body: text (required)
      --room-classification-code text      field roomClassificationCode of the body: text (required)
      --room-gender text                   field roomGender of the body: text; one of Male, Female, MaleAndFemale, Unknown
      --room-location-code text            field roomLocationCode of the body: text (required)
      --room-view-code text                field roomViewCode of the body: text (required)
      --shared-room-ind[=true|false]       field sharedRoomInd of the body: true or false (required)
      --size number                        field size of the body: a number (required)
      --sort number                        field sort of the body: a whole number
```


## wink extranet guest-room create-draft

Creates an empty DRAFT room type under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet guest-room create-draft [flags]
```

```text
Creates an empty DRAFT room type under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the room stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/draft
```

Examples:

```text
  wink extranet guest-room create-draft
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft
```


## wink extranet guest-room duplicate

Creates a copy of an existing room type under the same managing entity and returns it as a new room

```text
wink extranet guest-room duplicate <room-type> [flags]
```

```text
Creates a copy of an existing room type under the same managing entity and returns it as a new room. Requires INVENTORY:WRITE and responds 201.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/duplicate
```

Examples:

```text
  wink extranet guest-room duplicate <room-type> --data @body.json
```

Options:

```text
      --data string                  the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]         show the request that would be sent, and send nothing
      --guest-room-identifier text   field guestRoomIdentifier of the body: text (required)
  -h, --help[=true|false]            help for duplicate
      --hotel-identifier text        field hotelIdentifier of the body: text (required)
```


## wink extranet guest-room improve

Uses AI to enhance the room type's descriptive text and related copy, returning the suggested improvements

```text
wink extranet guest-room improve <room-type> [flags]
```

```text
Uses AI to enhance the room type's descriptive text and related copy, returning the suggested improvements. Requires INVENTORY:WRITE on the property.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/improve
```

Examples:

```text
  wink extranet guest-room improve <room-type> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --description text       field description of the body: text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for improve
      --title text             field title of the body: text
```


## wink extranet guest-room list

Returns all room types configured for the given managing entity

```text
wink extranet guest-room list [flags]
```

```text
Returns all room types configured for the given managing entity. Requires INVENTORY:READ on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/list
```

Examples:

```text
  wink extranet guest-room list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet guest-room patch-active

Incrementally updates only the active availability flag of a room type

```text
wink extranet guest-room patch-active <room-type> [flags]
```

```text
Incrementally updates only the active availability flag of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/active
```

Examples:

```text
  wink extranet guest-room patch-active <room-type> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet guest-room patch-amenities

Incrementally updates only the amenities section (general amenities plus disability and security feature codes) of a room type

```text
wink extranet guest-room patch-amenities <room-type> [flags]
```

```text
Incrementally updates only the amenities section (general amenities plus disability and security feature codes) of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/amenities
```

Examples:

```text
  wink extranet guest-room patch-amenities <room-type> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-amenities
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet guest-room patch-bedrooms

Incrementally updates only the bedrooms section (bed/bedroom configuration list) of a room type

```text
wink extranet guest-room patch-bedrooms <room-type> [flags]
```

```text
Incrementally updates only the bedrooms section (bed/bedroom configuration list) of a room type. Draft-friendly; promotes a DRAFT to PUBLISHED once the room becomes complete. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/bedrooms
```

Examples:

```text
  wink extranet guest-room patch-bedrooms <room-type> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-bedrooms
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet guest-room patch-classification

Incrementally updates only the classification section (segment, location, view, classification and architecture codes, floor) of a room type

```text
wink extranet guest-room patch-classification <room-type> [flags]
```

```text
Incrementally updates only the classification section (segment, location, view, classification and architecture codes, floor) of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/classification
```

Examples:

```text
  wink extranet guest-room patch-classification <room-type> --data @body.json
```

Options:

```text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --floor text                      field floor of the body: text
  -h, --help[=true|false]               help for patch-classification
      --if-match string                 only if the record still has this version: its version field, sent as the If-Match header
      --room-architecture-code text     field roomArchitectureCode of the body: text
      --room-category text              field roomCategory of the body: text
      --room-classification-code text   field roomClassificationCode of the body: text
      --room-location-code text         field roomLocationCode of the body: text
      --room-view-code text             field roomViewCode of the body: text
```


## wink extranet guest-room patch-descriptions

Incrementally updates only the localized descriptions section of a room type

```text
wink extranet guest-room patch-descriptions <room-type> [flags]
```

```text
Incrementally updates only the localized descriptions section of a room type. Draft-friendly; promotes a DRAFT to PUBLISHED once the room becomes complete. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/descriptions
```

Examples:

```text
  wink extranet guest-room patch-descriptions <room-type> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet guest-room patch-distribution

Incrementally updates only the distribution section (commission eligibility, price point, bookability) of a room type

```text
wink extranet guest-room patch-distribution <room-type> [flags]
```

```text
Incrementally updates only the distribution section (commission eligibility, price point, bookability) of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/distribution
```

Examples:

```text
  wink extranet guest-room patch-distribution <room-type> --data @body.json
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


## wink extranet guest-room patch-essentials

Incrementally updates only the essentials section (name, quantity, rack/best-available rates, occupancy) of a room type

```text
wink extranet guest-room patch-essentials <room-type> [flags]
```

```text
Incrementally updates only the essentials section (name, quantity, rack/best-available rates, occupancy) of a room type. Draft-friendly: an incomplete room persists as a DRAFT and is promoted to PUBLISHED once complete. Send the room's current version as If-Match for optimistic concurrency (412/409 on conflict). Requires INVENTORY:WRITE on the property.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/essentials
```

Examples:

```text
  wink extranet guest-room patch-essentials <room-type> --data @body.json
```

Options:

```text
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
  -h, --help[=true|false]                  help for patch-essentials
      --if-match string                    only if the record still has this version: its version field, sent as the If-Match header
      --included-adult-occupancy number    field includedAdultOccupancy of the body: a whole number (required)
      --included-child-occupancy number    field includedChildOccupancy of the body: a whole number (required)
      --max-adult-child-occupancy number   field maxAdultChildOccupancy of the body: a whole number
      --max-adult-occupancy number         field maxAdultOccupancy of the body: a whole number (required)
      --max-child-occupancy number         field maxChildOccupancy of the body: a whole number (required)
      --max-infant-occupancy number        field maxInfantOccupancy of the body: a whole number
      --max-occupancy number               field maxOccupancy of the body: a whole number (required)
      --min-occupancy number               field minOccupancy of the body: a whole number (required)
      --name text                          field name of the body: text (required)
      --non-smoking[=true|false]           field nonSmoking of the body: true or false (required)
      --quantity number                    field quantity of the body: a whole number (required)
```


## wink extranet guest-room patch-layout

Incrementally updates only the layout &amp; extras section (size, bathroom/living-room counts, rollaways, cribs) of a room type

```text
wink extranet guest-room patch-layout <room-type> [flags]
```

```text
Incrementally updates only the layout & extras section (size, bathroom/living-room counts, rollaways, cribs) of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/layout
```

Examples:

```text
  wink extranet guest-room patch-layout <room-type> --data @body.json
```

Options:

```text
      --bathroom-count number      field bathroomCount of the body: a whole number
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for patch-layout
      --if-match string            only if the record still has this version: its version field, sent as the If-Match header
      --living-room-count number   field livingRoomCount of the body: a whole number
      --max-cribs number           field maxCribs of the body: a whole number
      --max-rollaways number       field maxRollaways of the body: a whole number
      --size number                field size of the body: a number
```


## wink extranet guest-room patch-multimedia

Replaces the full ordered media list of a room type (JSON)

```text
wink extranet guest-room patch-multimedia <room-type> [flags]
```

```text
Replaces the full ordered media list of a room type (JSON). Distinct from the integrator-facing multipart upload and item-level add/upsert/remove endpoints. Draft-friendly; promotes a DRAFT to PUBLISHED once the room becomes complete. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/multimedia
```

Examples:

```text
  wink extranet guest-room patch-multimedia <room-type> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet guest-room patch-options

Incrementally updates only the room-options section (composite room, shared indicator, gender) of a room type

```text
wink extranet guest-room patch-options <room-type> [flags]
```

```text
Incrementally updates only the room-options section (composite room, shared indicator, gender) of a room type. Draft-friendly. Send the room's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/options
```

Examples:

```text
  wink extranet guest-room patch-options <room-type> --data @body.json
```

Options:

```text
      --composite[=true|false]         field composite of the body: true or false
      --composite-count number         field compositeCount of the body: a whole number
      --data string                    the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]           show the request that would be sent, and send nothing
  -h, --help[=true|false]              help for patch-options
      --if-match string                only if the record still has this version: its version field, sent as the If-Match header
      --room-gender text               field roomGender of the body: text; one of Male, Female, MaleAndFemale, Unknown
      --shared-room-ind[=true|false]   field sharedRoomInd of the body: true or false
```


## wink extranet guest-room remove

Permanently removes a room type by its identifier from the given managing entity

```text
wink extranet guest-room remove <room-type> [flags]
```

```text
Permanently removes a room type by its identifier from the given managing entity. Requires INVENTORY:WRITE on the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}
```

Examples:

```text
  wink extranet guest-room remove <room-type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet guest-room remove-multimedia

Removes a single image or video asset, identified by its multimedia identifier, from a room type

```text
wink extranet guest-room remove-multimedia <multimedia> [flags]
```

```text
Removes a single image or video asset, identified by its multimedia identifier, from a room type. Requires INVENTORY:WRITE on the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet guest-room remove-multimedia <multimedia> --room-type <room-type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-multimedia
      --room-type string       room-type of the path
```


## wink extranet guest-room show

Returns a single room type by its identifier for the given managing entity

```text
wink extranet guest-room show <room-type> [flags]
```

```text
Returns a single room type by its identifier for the given managing entity. Requires INVENTORY:READ on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}
```

Examples:

```text
  wink extranet guest-room show <room-type>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet guest-room update

Replaces the details of an existing room type identified by its identifier

```text
wink extranet guest-room update <room-type> [flags]
```

```text
Replaces the details of an existing room type identified by its identifier. Requires INVENTORY:WRITE on the property. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}
```

Examples:

```text
  wink extranet guest-room update <room-type> --data @body.json
```

Options:

```text
      --active[=true|false]                field active of the body: true or false (required)
      --bathroom-count number              field bathroomCount of the body: a whole number (required)
      --bookable[=true|false]              field bookable of the body: true or false (required)
      --commissionable[=true|false]        field commissionable of the body: true or false (required)
      --composite[=true|false]             field composite of the body: true or false (required)
      --composite-count number             field compositeCount of the body: a whole number (required)
      --data string                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]               show the request that would be sent, and send nothing
      --featured-ind[=true|false]          field featuredInd of the body: true or false (required)
      --floor text                         field floor of the body: text
  -h, --help[=true|false]                  help for update
      --if-match string                    only if the record still has this version: its version field, sent as the If-Match header
      --included-adult-occupancy number    field includedAdultOccupancy of the body: a whole number (required)
      --included-child-occupancy number    field includedChildOccupancy of the body: a whole number (required)
      --lifestyle-type text                field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --living-room-count number           field livingRoomCount of the body: a whole number (required)
      --max-adult-child-occupancy number   field maxAdultChildOccupancy of the body: a whole number
      --max-adult-occupancy number         field maxAdultOccupancy of the body: a whole number (required)
      --max-child-occupancy number         field maxChildOccupancy of the body: a whole number (required)
      --max-cribs number                   field maxCribs of the body: a whole number (required)
      --max-infant-occupancy number        field maxInfantOccupancy of the body: a whole number
      --max-occupancy number               field maxOccupancy of the body: a whole number (required)
      --max-rollaways number               field maxRollaways of the body: a whole number (required)
      --min-age-appropriate-code text      field minAgeAppropriateCode of the body: text
      --min-occupancy number               field minOccupancy of the body: a whole number (required)
      --name text                          field name of the body: text (required)
      --non-smoking[=true|false]           field nonSmoking of the body: true or false (required)
      --price-point text                   field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                field proximityCode of the body: text
      --quantity number                    field quantity of the body: a whole number (required)
      --room-architecture-code text        field roomArchitectureCode of the body: text (required)
      --room-category text                 field roomCategory of the body: text (required)
      --room-classification-code text      field roomClassificationCode of the body: text (required)
      --room-gender text                   field roomGender of the body: text; one of Male, Female, MaleAndFemale, Unknown
      --room-location-code text            field roomLocationCode of the body: text (required)
      --room-view-code text                field roomViewCode of the body: text (required)
      --shared-room-ind[=true|false]       field sharedRoomInd of the body: true or false (required)
      --size number                        field size of the body: a number (required)
      --sort number                        field sort of the body: a whole number
```


## wink extranet guest-room upload-media

Accepts a multipart upload of images and/or videos, stores them on the Wink CDN, and associates them with the room type

```text
wink extranet guest-room upload-media <room-type> [flags]
```

```text
Accepts a multipart upload of images and/or videos, stores them on the Wink CDN, and associates them with the room type. Requires INVENTORY:WRITE on the property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/room-type/{roomTypeIdentifier}/multimedia
```

Examples:

```text
  wink extranet guest-room upload-media <room-type> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
