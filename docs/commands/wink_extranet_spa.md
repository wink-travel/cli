<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet spa

Spa operations

```text
wink extranet spa [command]
```

Options:

```text
  -h, --help[=true|false]   help for spa
```


## wink extranet spa create

Creates a new spa facility under the property's inventory

```text
wink extranet spa create [flags]
```

```text
Creates a new spa facility under the property's inventory. Returns the persisted spa record with assigned identifier once the asynchronous save completes.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa
```

Examples:

```text
  wink extranet spa create --data @body.json
```

Options:

```text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --featured-ind[=true|false]               field featuredInd of the body: true or false (required)
  -h, --help[=true|false]                       help for create
      --lifestyle-type text                     field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet spa create-draft-spa

Creates an empty DRAFT spa under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet spa create-draft-spa [flags]
```

```text
Creates an empty DRAFT spa under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the spa stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/draft
```

Examples:

```text
  wink extranet spa create-draft-spa
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-spa
```


## wink extranet spa delete-multimedia

Detaches and permanently removes a single image or video asset from the spa's media library

```text
wink extranet spa delete-multimedia <multimedia> [flags]
```

```text
Detaches and permanently removes a single image or video asset from the spa's media library. Returns the updated spa record.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet spa delete-multimedia <multimedia> --spa <spa>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for delete-multimedia
      --spa string             spa of the path
```


## wink extranet spa list

Retrieves all spas owned by a property

```text
wink extranet spa list [flags]
```

```text
Retrieves all spas owned by a property. Returns a full list of spa facilities including their details, multimedia assets, schedules, and amenities for use in the extranet inventory management interface.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/list
```

Examples:

```text
  wink extranet spa list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet spa list-pairs

Retrieves lightweight identifier/name pairs for all spas owned by a property

```text
wink extranet spa list-pairs [flags]
```

```text
Retrieves lightweight identifier/name pairs for all spas owned by a property. Returns minimal data suitable for populating UI dropdowns, pickers, and selection lists.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/list/pair
```

Examples:

```text
  wink extranet spa list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet spa patch-active

Incrementally updates only the active availability flag of a spa

```text
wink extranet spa patch-active <spa> [flags]
```

```text
Incrementally updates only the active availability flag of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/active
```

Examples:

```text
  wink extranet spa patch-active <spa> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa patch-amenities

Incrementally updates only the amenities section (OTA specification codes for massage types, facilities, wellness offerings) of a spa

```text
wink extranet spa patch-amenities <spa> [flags]
```

```text
Incrementally updates only the amenities section (OTA specification codes for massage types, facilities, wellness offerings) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/amenities
```

Examples:

```text
  wink extranet spa patch-amenities <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-amenities
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa patch-configuration

Incrementally updates only the configuration section (name, active flag, featured indicator) of a spa

```text
wink extranet spa patch-configuration <spa> [flags]
```

```text
Incrementally updates only the configuration section (name, active flag, featured indicator) of a spa. Draft-friendly: an incomplete spa persists as a DRAFT and is promoted to PUBLISHED once complete. Send the spa's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/configuration
```

Examples:

```text
  wink extranet spa patch-configuration <spa> --data @body.json
```

Options:

```text
      --active[=true|false]         field active of the body: true or false (required)
      --data string                 the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]        show the request that would be sent, and send nothing
      --featured-ind[=true|false]   field featuredInd of the body: true or false (required)
  -h, --help[=true|false]           help for patch-configuration
      --if-match string             only if the record still has this version: its version field, sent as the If-Match header
      --name text                   field name of the body: text (required)
```


## wink extranet spa patch-descriptions

Incrementally updates only the localized descriptions section of a spa

```text
wink extranet spa patch-descriptions <spa> [flags]
```

```text
Incrementally updates only the localized descriptions section of a spa. Draft-friendly; promotes a DRAFT to PUBLISHED once the spa becomes complete. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/descriptions
```

Examples:

```text
  wink extranet spa patch-descriptions <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point, transactional inventory) of a spa

```text
wink extranet spa patch-distribution <spa> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point, transactional inventory) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/distribution
```

Examples:

```text
  wink extranet spa patch-distribution <spa> --data @body.json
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


## wink extranet spa patch-multimedia

Replaces the full ordered media list of a spa

```text
wink extranet spa patch-multimedia <spa> [flags]
```

```text
Replaces the full ordered media list of a spa. Draft-friendly; promotes a DRAFT to PUBLISHED once the spa becomes complete. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/multimedia
```

Examples:

```text
  wink extranet spa patch-multimedia <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a spa

```text
wink extranet spa patch-proximity <spa> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/proximity
```

Examples:

```text
  wink extranet spa patch-proximity <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet spa patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of a spa

```text
wink extranet spa patch-recognition <spa> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/recognition
```

Examples:

```text
  wink extranet spa patch-recognition <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a spa

```text
wink extranet spa patch-schedule <spa> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/schedule
```

Examples:

```text
  wink extranet spa patch-schedule <spa> --data @body.json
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


## wink extranet spa patch-social

Incrementally updates only the social section (social network account links) of a spa

```text
wink extranet spa patch-social <spa> [flags]
```

```text
Incrementally updates only the social section (social network account links) of a spa. Draft-friendly. Send the spa's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/social
```

Examples:

```text
  wink extranet spa patch-social <spa> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet spa remove

Permanently removes a spa facility identified by its spa identifier from the property's inventory

```text
wink extranet spa remove <spa> [flags]
```

```text
Permanently removes a spa facility identified by its spa identifier from the property's inventory.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}
```

Examples:

```text
  wink extranet spa remove <spa>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet spa show

Retrieves the complete details of a single spa facility, including descriptions, multimedia assets, contact information, location, pricing, amenities, operating hours, and bookability status

```text
wink extranet spa show <spa> [flags]
```

```text
Retrieves the complete details of a single spa facility, including descriptions, multimedia assets, contact information, location, pricing, amenities, operating hours, and bookability status.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}
```

Examples:

```text
  wink extranet spa show <spa>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet spa update

Updates the editable fields of an existing spa facility identified by its spa identifier

```text
wink extranet spa update <spa> [flags]
```

```text
Updates the editable fields of an existing spa facility identified by its spa identifier. Returns the updated record. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}
```

Examples:

```text
  wink extranet spa update <spa> --data @body.json
```

Options:

```text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --featured-ind[=true|false]               field featuredInd of the body: true or false (required)
  -h, --help[=true|false]                       help for update
      --if-match string                         only if the record still has this version: its version field, sent as the If-Match header
      --lifestyle-type text                     field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet spa upload-media

Accepts multipart image and/or video files, uploads them to the Wink CDN, and attaches the resulting media assets to the spa

```text
wink extranet spa upload-media <spa> [flags]
```

```text
Accepts multipart image and/or video files, uploads them to the Wink CDN, and attaches the resulting media assets to the spa. Returns the updated spa record with all assets.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/spa/{spaIdentifier}/multimedia
```

Examples:

```text
  wink extranet spa upload-media <spa> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
