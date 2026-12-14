<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet restaurant

Restaurant operations

```text
wink extranet restaurant [command]
```

Options:

```text
  -h, --help[=true|false]   help for restaurant
```


## wink extranet restaurant create

Adds a new restaurant to the property from the supplied details

```text
wink extranet restaurant create [flags]
```

```text
Adds a new restaurant to the property from the supplied details.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant
```

Examples:

```text
  wink extranet restaurant create --data @body.json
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
      --max-seating-capacity number             field maxSeatingCapacity of the body: a whole number (required)
      --max-single-party number                 field maxSingleParty of the body: a whole number (required)
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --offer-breakfast[=true|false]            field offerBreakfast of the body: true or false (required)
      --offer-brunch[=true|false]               field offerBrunch of the body: true or false (required)
      --offer-dinner[=true|false]               field offerDinner of the body: true or false (required)
      --offer-lunch[=true|false]                field offerLunch of the body: true or false (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet restaurant create-draft-restaurant

Creates an empty DRAFT restaurant under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet restaurant create-draft-restaurant [flags]
```

```text
Creates an empty DRAFT restaurant under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the restaurant stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/draft
```

Examples:

```text
  wink extranet restaurant create-draft-restaurant
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-restaurant
```


## wink extranet restaurant list

Lists every restaurant configured for the given property

```text
wink extranet restaurant list [flags]
```

```text
Lists every restaurant configured for the given property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/list
```

Examples:

```text
  wink extranet restaurant list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet restaurant list-pairs

Lists the property's restaurants as identifier/name pairs for dropdowns and pickers

```text
wink extranet restaurant list-pairs [flags]
```

```text
Lists the property's restaurants as identifier/name pairs for dropdowns and pickers.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/list/pair
```

Examples:

```text
  wink extranet restaurant list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet restaurant patch-active

Incrementally updates only the active availability flag of a restaurant

```text
wink extranet restaurant patch-active <restaurant> [flags]
```

```text
Incrementally updates only the active availability flag of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/active
```

Examples:

```text
  wink extranet restaurant patch-active <restaurant> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant patch-amenities

Incrementally updates only the amenities section of a restaurant — all three OTA code lists (amenities, cuisine types, restaurant category info codes) edited together

```text
wink extranet restaurant patch-amenities <restaurant> [flags]
```

```text
Incrementally updates only the amenities section of a restaurant — all three OTA code lists (amenities, cuisine types, restaurant category info codes) edited together. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/amenities
```

Examples:

```text
  wink extranet restaurant patch-amenities <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-amenities
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant patch-configuration

Incrementally updates only the configuration section (name, active flag, featured indicator, seating capacity/party size, meal service flags) of a restaurant

```text
wink extranet restaurant patch-configuration <restaurant> [flags]
```

```text
Incrementally updates only the configuration section (name, active flag, featured indicator, seating capacity/party size, meal service flags) of a restaurant. Draft-friendly: an incomplete restaurant persists as a DRAFT and is promoted to PUBLISHED once complete. Send the restaurant's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/configuration
```

Examples:

```text
  wink extranet restaurant patch-configuration <restaurant> --data @body.json
```

Options:

```text
      --active[=true|false]            field active of the body: true or false (required)
      --data string                    the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]           show the request that would be sent, and send nothing
      --featured-ind[=true|false]      field featuredInd of the body: true or false (required)
  -h, --help[=true|false]              help for patch-configuration
      --if-match string                only if the record still has this version: its version field, sent as the If-Match header
      --max-seating-capacity number    field maxSeatingCapacity of the body: a whole number (required)
      --max-single-party number        field maxSingleParty of the body: a whole number (required)
      --name text                      field name of the body: text (required)
      --offer-breakfast[=true|false]   field offerBreakfast of the body: true or false (required)
      --offer-brunch[=true|false]      field offerBrunch of the body: true or false (required)
      --offer-dinner[=true|false]      field offerDinner of the body: true or false (required)
      --offer-lunch[=true|false]       field offerLunch of the body: true or false (required)
```


## wink extranet restaurant patch-descriptions

Incrementally updates only the localized descriptions section of a restaurant

```text
wink extranet restaurant patch-descriptions <restaurant> [flags]
```

```text
Incrementally updates only the localized descriptions section of a restaurant. Draft-friendly; promotes a DRAFT to PUBLISHED once the restaurant becomes complete. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/descriptions
```

Examples:

```text
  wink extranet restaurant patch-descriptions <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point, transactional inventory) of a restaurant

```text
wink extranet restaurant patch-distribution <restaurant> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point, transactional inventory) of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/distribution
```

Examples:

```text
  wink extranet restaurant patch-distribution <restaurant> --data @body.json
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


## wink extranet restaurant patch-multimedia

Replaces the full ordered media list of a restaurant

```text
wink extranet restaurant patch-multimedia <restaurant> [flags]
```

```text
Replaces the full ordered media list of a restaurant. Draft-friendly; promotes a DRAFT to PUBLISHED once the restaurant becomes complete. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/multimedia
```

Examples:

```text
  wink extranet restaurant patch-multimedia <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a restaurant

```text
wink extranet restaurant patch-proximity <restaurant> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/proximity
```

Examples:

```text
  wink extranet restaurant patch-proximity <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet restaurant patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of a restaurant

```text
wink extranet restaurant patch-recognition <restaurant> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/recognition
```

Examples:

```text
  wink extranet restaurant patch-recognition <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a restaurant

```text
wink extranet restaurant patch-schedule <restaurant> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/schedule
```

Examples:

```text
  wink extranet restaurant patch-schedule <restaurant> --data @body.json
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


## wink extranet restaurant patch-social

Incrementally updates only the social section (social network account links) of a restaurant

```text
wink extranet restaurant patch-social <restaurant> [flags]
```

```text
Incrementally updates only the social section (social network account links) of a restaurant. Draft-friendly. Send the restaurant's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/social
```

Examples:

```text
  wink extranet restaurant patch-social <restaurant> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet restaurant remove

Permanently removes a restaurant by its identifier

```text
wink extranet restaurant remove <restaurant> [flags]
```

```text
Permanently removes a restaurant by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}
```

Examples:

```text
  wink extranet restaurant remove <restaurant>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet restaurant remove-multimedia

Detaches a single media entry from a restaurant by its identifier

```text
wink extranet restaurant remove-multimedia <multimedia> [flags]
```

```text
Detaches a single media entry from a restaurant by its identifier. Once the restaurant is saved without it, the stored file is queued for removal, but only when it belongs to this property and was filed for this restaurant: a file of another property, one the media catalog has no record of (an older upload) and one another record may still show is left in place. The entry is detached in every case.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet restaurant remove-multimedia <multimedia> --restaurant <restaurant>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-multimedia
      --restaurant string      restaurant of the path
```


## wink extranet restaurant show

Loads a single restaurant by its identifier

```text
wink extranet restaurant show <restaurant> [flags]
```

```text
Loads a single restaurant by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}
```

Examples:

```text
  wink extranet restaurant show <restaurant>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet restaurant update

Replaces an existing restaurant's details by its identifier

```text
wink extranet restaurant update <restaurant> [flags]
```

```text
Replaces an existing restaurant's details by its identifier. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}
```

Examples:

```text
  wink extranet restaurant update <restaurant> --data @body.json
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
      --max-seating-capacity number             field maxSeatingCapacity of the body: a whole number (required)
      --max-single-party number                 field maxSingleParty of the body: a whole number (required)
      --min-age-appropriate-code text           field minAgeAppropriateCode of the body: text
      --name text                               field name of the body: text (required)
      --offer-breakfast[=true|false]            field offerBreakfast of the body: true or false (required)
      --offer-brunch[=true|false]               field offerBrunch of the body: true or false (required)
      --offer-dinner[=true|false]               field offerDinner of the body: true or false (required)
      --offer-lunch[=true|false]                field offerLunch of the body: true or false (required)
      --opens text                              field opens of the body: text
      --price-point text                        field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --proximity-code text                     field proximityCode of the body: text
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet restaurant upload-media

Uploads multipart images and videos to the Wink CDN and attaches them to the restaurant

```text
wink extranet restaurant upload-media <restaurant> [flags]
```

```text
Uploads multipart images and videos to the Wink CDN and attaches them to the restaurant.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/facility/restaurant/{restaurantIdentifier}/multimedia
```

Examples:

```text
  wink extranet restaurant upload-media <restaurant> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
