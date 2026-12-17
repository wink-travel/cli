<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet place

Place operations

```text
wink extranet place [command]
```

Options:

```text
  -h, --help[=true|false]   help for place
```


## wink extranet place create

Creates a new place for the property from the supplied request

```text
wink extranet place create [flags]
```

```text
Creates a new place for the property from the supplied request.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place
```

Examples:

```text
  wink extranet place create --data @body.json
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
      --ref-point-category-code text            field refPointCategoryCode of the body: text (required)
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet place create-draft-place

Creates an empty DRAFT place under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet place create-draft-place [flags]
```

```text
Creates an empty DRAFT place under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the place stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/draft
```

Examples:

```text
  wink extranet place create-draft-place
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-place
```


## wink extranet place list

Returns the full list of points of interest configured for the property

```text
wink extranet place list [flags]
```

```text
Returns the full list of points of interest configured for the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/list
```

Examples:

```text
  wink extranet place list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet place list-pairs

Returns places as lightweight identifier/name pairs, a faster way to populate dropdowns than fetching full objects

```text
wink extranet place list-pairs [flags]
```

```text
Returns places as lightweight identifier/name pairs, a faster way to populate dropdowns than fetching full objects.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/list/pair
```

Examples:

```text
  wink extranet place list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet place patch-active

Incrementally updates only the active availability flag of a place

```text
wink extranet place patch-active <place> [flags]
```

```text
Incrementally updates only the active availability flag of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/active
```

Examples:

```text
  wink extranet place patch-active <place> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet place patch-configuration

Incrementally updates only the configuration section (name, reference point category code, active flag, featured indicator) of a place

```text
wink extranet place patch-configuration <place> [flags]
```

```text
Incrementally updates only the configuration section (name, reference point category code, active flag, featured indicator) of a place. Draft-friendly: an incomplete place persists as a DRAFT and is promoted to PUBLISHED once complete. Send the place's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/configuration
```

Examples:

```text
  wink extranet place patch-configuration <place> --data @body.json
```

Options:

```text
      --active[=true|false]            field active of the body: true or false (required)
      --data string                    the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]           show the request that would be sent, and send nothing
      --featured-ind[=true|false]      field featuredInd of the body: true or false (required)
  -h, --help[=true|false]              help for patch-configuration
      --if-match string                only if the record still has this version: its version field, sent as the If-Match header
      --name text                      field name of the body: text (required)
      --ref-point-category-code text   field refPointCategoryCode of the body: text (required)
```


## wink extranet place patch-descriptions

Incrementally updates only the localized descriptions section of a place

```text
wink extranet place patch-descriptions <place> [flags]
```

```text
Incrementally updates only the localized descriptions section of a place. Draft-friendly; promotes a DRAFT to PUBLISHED once the place becomes complete. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/descriptions
```

Examples:

```text
  wink extranet place patch-descriptions <place> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet place patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point) of a place

```text
wink extranet place patch-distribution <place> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point) of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/distribution
```

Examples:

```text
  wink extranet place patch-distribution <place> --data @body.json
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


## wink extranet place patch-multimedia

Replaces the full ordered media list of a place

```text
wink extranet place patch-multimedia <place> [flags]
```

```text
Replaces the full ordered media list of a place. Draft-friendly; promotes a DRAFT to PUBLISHED once the place becomes complete. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/multimedia
```

Examples:

```text
  wink extranet place patch-multimedia <place> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet place patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a place

```text
wink extranet place patch-proximity <place> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/proximity
```

Examples:

```text
  wink extranet place patch-proximity <place> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet place patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of a place

```text
wink extranet place patch-recognition <place> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/recognition
```

Examples:

```text
  wink extranet place patch-recognition <place> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet place patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a place

```text
wink extranet place patch-schedule <place> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/schedule
```

Examples:

```text
  wink extranet place patch-schedule <place> --data @body.json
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


## wink extranet place patch-social

Incrementally updates only the social section (social network account links) of a place

```text
wink extranet place patch-social <place> [flags]
```

```text
Incrementally updates only the social section (social network account links) of a place. Draft-friendly. Send the place's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/social
```

Examples:

```text
  wink extranet place patch-social <place> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet place remove

Permanently removes the place identified by its identifier

```text
wink extranet place remove <place> [flags]
```

```text
Permanently removes the place identified by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}
```

Examples:

```text
  wink extranet place remove <place>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet place show

Returns a single place by its identifier

```text
wink extranet place show <place> [flags]
```

```text
Returns a single place by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}
```

Examples:

```text
  wink extranet place show <place>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet place update

Updates an existing place identified by its identifier with the supplied values

```text
wink extranet place update <place> [flags]
```

```text
Updates an existing place identified by its identifier with the supplied values. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}
```

Examples:

```text
  wink extranet place update <place> --data @body.json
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
      --ref-point-category-code text            field refPointCategoryCode of the body: text (required)
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet place upload-media

Uploads one or more multipart image/video files to the Wink CDN and attaches the results to the place

```text
wink extranet place upload-media <place> [flags]
```

```text
Uploads one or more multipart image/video files to the Wink CDN and attaches the results to the place.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/place/{placeIdentifier}/multimedia
```

Examples:

```text
  wink extranet place upload-media <place> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
