<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet attraction

Attraction operations

```text
wink extranet attraction [command]
```

Options:

```text
  -h, --help[=true|false]   help for attraction
```


## wink extranet attraction create

Creates a new attraction under the given managing entity from the supplied request

```text
wink extranet attraction create [flags]
```

```text
Creates a new attraction under the given managing entity from the supplied request. Requires INVENTORY:WRITE and returns 201 with the created attraction.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction
```

Examples:

```text
  wink extranet attraction create --data @body.json
```

Options:

```text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --attraction-category-code text           field attractionCategoryCode of the body: text (required)
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --courtesy-phone[=true|false]             field courtesyPhone of the body: true or false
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


## wink extranet attraction create-draft-attraction

Creates an empty DRAFT attraction under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet attraction create-draft-attraction [flags]
```

```text
Creates an empty DRAFT attraction under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the attraction stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/draft
```

Examples:

```text
  wink extranet attraction create-draft-attraction
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-attraction
```


## wink extranet attraction list

Returns all attractions configured for the given managing entity

```text
wink extranet attraction list [flags]
```

```text
Returns all attractions configured for the given managing entity. Requires INVENTORY:READ on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/list
```

Examples:

```text
  wink extranet attraction list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet attraction list-pairs

Returns the property's attractions as lightweight identifier/name key-value pairs, suited to dropdowns and pickers

```text
wink extranet attraction list-pairs [flags]
```

```text
Returns the property's attractions as lightweight identifier/name key-value pairs, suited to dropdowns and pickers. Requires INVENTORY:READ.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/list/pair
```

Examples:

```text
  wink extranet attraction list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet attraction patch-active

Incrementally updates only the active availability flag of an attraction

```text
wink extranet attraction patch-active <attraction> [flags]
```

```text
Incrementally updates only the active availability flag of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/active
```

Examples:

```text
  wink extranet attraction patch-active <attraction> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet attraction patch-configuration

Incrementally updates only the configuration section (name, attraction category code, courtesy phone, active flag, featured indicator) of an attraction

```text
wink extranet attraction patch-configuration <attraction> [flags]
```

```text
Incrementally updates only the configuration section (name, attraction category code, courtesy phone, active flag, featured indicator) of an attraction. Draft-friendly: an incomplete attraction persists as a DRAFT and is promoted to PUBLISHED once complete. Send the attraction's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/configuration
```

Examples:

```text
  wink extranet attraction patch-configuration <attraction> --data @body.json
```

Options:

```text
      --active[=true|false]             field active of the body: true or false (required)
      --attraction-category-code text   field attractionCategoryCode of the body: text (required)
      --courtesy-phone[=true|false]     field courtesyPhone of the body: true or false (required)
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --featured-ind[=true|false]       field featuredInd of the body: true or false (required)
  -h, --help[=true|false]               help for patch-configuration
      --if-match string                 only if the record still has this version: its version field, sent as the If-Match header
      --name text                       field name of the body: text (required)
```


## wink extranet attraction patch-descriptions

Incrementally updates only the localized descriptions section of an attraction

```text
wink extranet attraction patch-descriptions <attraction> [flags]
```

```text
Incrementally updates only the localized descriptions section of an attraction. Draft-friendly; promotes a DRAFT to PUBLISHED once the attraction becomes complete. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/descriptions
```

Examples:

```text
  wink extranet attraction patch-descriptions <attraction> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet attraction patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point) of an attraction

```text
wink extranet attraction patch-distribution <attraction> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point) of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/distribution
```

Examples:

```text
  wink extranet attraction patch-distribution <attraction> --data @body.json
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


## wink extranet attraction patch-multimedia

Replaces the full ordered media list of an attraction

```text
wink extranet attraction patch-multimedia <attraction> [flags]
```

```text
Replaces the full ordered media list of an attraction. Draft-friendly; promotes a DRAFT to PUBLISHED once the attraction becomes complete. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/multimedia
```

Examples:

```text
  wink extranet attraction patch-multimedia <attraction> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet attraction patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of an attraction

```text
wink extranet attraction patch-proximity <attraction> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/proximity
```

Examples:

```text
  wink extranet attraction patch-proximity <attraction> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet attraction patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of an attraction

```text
wink extranet attraction patch-recognition <attraction> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/recognition
```

Examples:

```text
  wink extranet attraction patch-recognition <attraction> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet attraction patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an attraction

```text
wink extranet attraction patch-schedule <attraction> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/schedule
```

Examples:

```text
  wink extranet attraction patch-schedule <attraction> --data @body.json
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


## wink extranet attraction patch-social

Incrementally updates only the social section (social network account links) of an attraction

```text
wink extranet attraction patch-social <attraction> [flags]
```

```text
Incrementally updates only the social section (social network account links) of an attraction. Draft-friendly. Send the attraction's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/social
```

Examples:

```text
  wink extranet attraction patch-social <attraction> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet attraction remove

Permanently removes an attraction by its identifier from the given managing entity

```text
wink extranet attraction remove <attraction> [flags]
```

```text
Permanently removes an attraction by its identifier from the given managing entity. Requires INVENTORY:WRITE on the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}
```

Examples:

```text
  wink extranet attraction remove <attraction>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet attraction show

Returns a single attraction by its identifier for the given managing entity

```text
wink extranet attraction show <attraction> [flags]
```

```text
Returns a single attraction by its identifier for the given managing entity. Requires INVENTORY:READ on the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}
```

Examples:

```text
  wink extranet attraction show <attraction>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet attraction update

Updates an existing attraction identified by its identifier for the given managing entity

```text
wink extranet attraction update <attraction> [flags]
```

```text
Updates an existing attraction identified by its identifier for the given managing entity. Requires INVENTORY:WRITE on the property. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}
```

Examples:

```text
  wink extranet attraction update <attraction> --data @body.json
```

Options:

```text
      --active[=true|false]                     field active of the body: true or false (required)
      --applicable-end date                     field applicableEnd of the body: a date, YYYY-MM-DD
      --applicable-start date                   field applicableStart of the body: a date, YYYY-MM-DD
      --attraction-category-code text           field attractionCategoryCode of the body: text (required)
      --bookable[=true|false]                   field bookable of the body: true or false (required)
      --closes text                             field closes of the body: text
      --commissionable[=true|false]             field commissionable of the body: true or false (required)
      --courtesy-phone[=true|false]             field courtesyPhone of the body: true or false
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


## wink extranet attraction upload-media

Accepts a multipart upload of images and/or videos, stores them on the Wink CDN, and associates them with the attraction

```text
wink extranet attraction upload-media <attraction> [flags]
```

```text
Accepts a multipart upload of images and/or videos, stores them on the Wink CDN, and associates them with the attraction. Accepted types include .gif, .jpg, .jpeg, .png, .bmp, .tif, .tiff, .avi, .mpeg, .mov, .mp4 and .mkv.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/attraction/{attractionIdentifier}/multimedia
```

Examples:

```text
  wink extranet attraction upload-media <attraction> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
