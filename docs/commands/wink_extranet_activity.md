<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet activity

Activity operations

```text
wink extranet activity [command]
```

Options:

```text
  -h, --help[=true|false]   help for activity
```


## wink extranet activity create

Creates a new activity for the property from the supplied request

```text
wink extranet activity create [flags]
```

```text
Creates a new activity for the property from the supplied request.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity
```

Examples:

```text
  wink extranet activity create --data @body.json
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
      --recreation-category-code text           field recreationCategoryCode of the body: text (required)
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet activity create-draft-activity

Creates an empty DRAFT activity under the given managing entity so a section-by-section editor has an id to patch against

```text
wink extranet activity create-draft-activity [flags]
```

```text
Creates an empty DRAFT activity under the given managing entity so a section-by-section editor has an id to patch against. Takes no body; the activity stays a DRAFT (not announced to the market) until its sections are completed. Requires INVENTORY:WRITE and returns 201 with the created draft.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/draft
```

Examples:

```text
  wink extranet activity create-draft-activity
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-activity
```


## wink extranet activity list

Returns the full list of activities configured for the property

```text
wink extranet activity list [flags]
```

```text
Returns the full list of activities configured for the property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/list
```

Examples:

```text
  wink extranet activity list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet activity list-pairs

Returns activities as lightweight identifier/name pairs, a faster way to populate dropdowns than fetching full objects

```text
wink extranet activity list-pairs [flags]
```

```text
Returns activities as lightweight identifier/name pairs, a faster way to populate dropdowns than fetching full objects.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/list/pair
```

Examples:

```text
  wink extranet activity list-pairs
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-pairs
```


## wink extranet activity patch-active

Incrementally updates only the active availability flag of an activity

```text
wink extranet activity patch-active <activity> [flags]
```

```text
Incrementally updates only the active availability flag of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/active
```

Examples:

```text
  wink extranet activity patch-active <activity> --data @body.json
```

Options:

```text
      --active[=true|false]    field active of the body: true or false (required)
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-active
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity patch-amenities

Incrementally updates only the amenities section (OTA specification codes for equipment, instruction, facilities) of an activity

```text
wink extranet activity patch-amenities <activity> [flags]
```

```text
Incrementally updates only the amenities section (OTA specification codes for equipment, instruction, facilities) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/amenities
```

Examples:

```text
  wink extranet activity patch-amenities <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-amenities
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity patch-configuration

Incrementally updates only the configuration section (name, recreation category code, price point, active flag, featured indicator) of an activity

```text
wink extranet activity patch-configuration <activity> [flags]
```

```text
Incrementally updates only the configuration section (name, recreation category code, price point, active flag, featured indicator) of an activity. Draft-friendly: an incomplete activity persists as a DRAFT and is promoted to PUBLISHED once complete. Send the activity's current version as If-Match for optimistic concurrency (409 on conflict). Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/configuration
```

Examples:

```text
  wink extranet activity patch-configuration <activity> --data @body.json
```

Options:

```text
      --active[=true|false]             field active of the body: true or false (required)
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --featured-ind[=true|false]       field featuredInd of the body: true or false (required)
  -h, --help[=true|false]               help for patch-configuration
      --if-match string                 only if the record still has this version: its version field, sent as the If-Match header
      --name text                       field name of the body: text (required)
      --price-point text                field pricePoint of the body: text; one of HALF, ONE, ONE_HALF, TWO, TWO_HALF, THREE, THREE_HALF, FOUR, FOUR_HALF, FIVE (required)
      --recreation-category-code text   field recreationCategoryCode of the body: text (required)
```


## wink extranet activity patch-descriptions

Incrementally updates only the localized descriptions section of an activity

```text
wink extranet activity patch-descriptions <activity> [flags]
```

```text
Incrementally updates only the localized descriptions section of an activity. Draft-friendly; promotes a DRAFT to PUBLISHED once the activity becomes complete. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/descriptions
```

Examples:

```text
  wink extranet activity patch-descriptions <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity patch-distribution

Incrementally updates only the distribution section (bookability, commission eligibility, price point) of an activity

```text
wink extranet activity patch-distribution <activity> [flags]
```

```text
Incrementally updates only the distribution section (bookability, commission eligibility, price point) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/distribution
```

Examples:

```text
  wink extranet activity patch-distribution <activity> --data @body.json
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


## wink extranet activity patch-multimedia

Replaces the full ordered media list of an activity

```text
wink extranet activity patch-multimedia <activity> [flags]
```

```text
Replaces the full ordered media list of an activity. Draft-friendly; promotes a DRAFT to PUBLISHED once the activity becomes complete. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/multimedia
```

Examples:

```text
  wink extranet activity patch-multimedia <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity patch-proximity

Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of an activity

```text
wink extranet activity patch-proximity <activity> [flags]
```

```text
Incrementally updates only the proximity section (proximity code, geo-location, contact, address) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/proximity
```

Examples:

```text
  wink extranet activity patch-proximity <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-proximity
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --proximity-code text    field proximityCode of the body: text
```


## wink extranet activity patch-recognition

Incrementally updates only the recognition section (awards, certifications, ratings) of an activity

```text
wink extranet activity patch-recognition <activity> [flags]
```

```text
Incrementally updates only the recognition section (awards, certifications, ratings) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/recognition
```

Examples:

```text
  wink extranet activity patch-recognition <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-recognition
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity patch-schedule

Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an activity

```text
wink extranet activity patch-schedule <activity> [flags]
```

```text
Incrementally updates only the schedule section (applicable date range, opening hours, reservation-required flag, days-of-week pattern) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/schedule
```

Examples:

```text
  wink extranet activity patch-schedule <activity> --data @body.json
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


## wink extranet activity patch-social

Incrementally updates only the social section (social network account links) of an activity

```text
wink extranet activity patch-social <activity> [flags]
```

```text
Incrementally updates only the social section (social network account links) of an activity. Draft-friendly. Send the activity's current version as If-Match for optimistic concurrency. Requires INVENTORY:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/social
```

Examples:

```text
  wink extranet activity patch-social <activity> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-social
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet activity remove

Permanently removes the activity identified by its identifier

```text
wink extranet activity remove <activity> [flags]
```

```text
Permanently removes the activity identified by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}
```

Examples:

```text
  wink extranet activity remove <activity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink extranet activity show

Returns a single activity by its identifier

```text
wink extranet activity show <activity> [flags]
```

```text
Returns a single activity by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}
```

Examples:

```text
  wink extranet activity show <activity>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet activity update

Updates an existing activity identified by its identifier with the supplied values

```text
wink extranet activity update <activity> [flags]
```

```text
Updates an existing activity identified by its identifier with the supplied values. Supports optimistic concurrency via the If-Match header; a stale version is rejected with 409.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}
```

Examples:

```text
  wink extranet activity update <activity> --data @body.json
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
      --recreation-category-code text           field recreationCategoryCode of the body: text (required)
      --reservation-required-ind[=true|false]   field reservationRequiredInd of the body: true or false
      --sort number                             field sort of the body: a whole number
```


## wink extranet activity upload-media

Uploads one or more multipart image/video files to the Wink CDN and attaches the results to the activity

```text
wink extranet activity upload-media <activity> [flags]
```

```text
Uploads one or more multipart image/video files to the Wink CDN and attaches the results to the activity.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/experience/activity/{activityIdentifier}/multimedia
```

Examples:

```text
  wink extranet activity upload-media <activity> --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-media
```
