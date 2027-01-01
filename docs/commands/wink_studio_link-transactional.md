<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio link-transactional

Link transactional operations

```text
wink studio link-transactional [command]
```

Options:

```text
  -h, --help[=true|false]   help for link-transactional
```


## wink studio link-transactional create-supplier-url

Creates a new transactional URL owned by the specified managing entity

```text
wink studio link-transactional create-supplier-url [flags]
```

```text
Creates a new transactional URL owned by the specified managing entity. The authenticated user is recorded as the creator. The transactional URL will be assigned a unique identifier.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url
```

Examples:

```text
  wink studio link-transactional create-supplier-url --data @body.json
```

Options:

```text
      --animate[=true|false]                field animate of the body: true or false
      --animate-delay number                field animateDelay of the body: a whole number
      --customization-identifier text       field customizationIdentifier of the body: text
      --data string                         the JSON request body: @file, - for standard input, or the JSON itself
      --default-rate-plan-identifier text   field defaultRatePlanIdentifier of the body: text
      --default-room-type-identifier text   field defaultRoomTypeIdentifier of the body: text
      --dry-run[=true|false]                show the request that would be sent, and send nothing
      --facebook-app-id text                field facebookAppId of the body: text
  -h, --help[=true|false]                   help for create-supplier-url
      --name text                           field name of the body: text (required)
      --supplier-identifier text            field supplierIdentifier of the body: text (required)
      --supply text                         field supply of the body: text; one of WINK, AGGREGATOR
      --template-id text                    field templateId of the body: text
      --theme text                          field theme of the body: text; one of THEME_1
      --twitter-account text                field twitterAccount of the body: text
```


## wink studio link-transactional list-room-types

Active room types of a hotel, each with the rate plans that have an active master rate for it; used to focus a transactional URL

```text
wink studio link-transactional list-room-types [flags]
```

```text
Active room types of a hotel, each with the rate plans that have an active master rate for it; used to focus a transactional URL.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/room-types
```

Examples:

```text
  wink studio link-transactional list-room-types --supplier-identifier <supplier-identifier>
```

Options:

```text
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for list-room-types
      --supplier-identifier text   query parameter supplierIdentifier: text (required)
```


## wink studio link-transactional list-supplier-urls

Retrieves all transactional URLs owned by the specified managing entity

```text
wink studio link-transactional list-supplier-urls [flags]
```

```text
Retrieves all transactional URLs owned by the specified managing entity. Each transactional URL is a unique hotel link an affiliate can share or embed as a card, with OpenGraph metadata and customization settings.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/list
```

Examples:

```text
  wink studio link-transactional list-supplier-urls
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-supplier-urls
```


## wink studio link-transactional patch-configuration

Updates only the configuration section (name, customization, keywords, Twitter account, Facebook app id); every other section is left untouched

```text
wink studio link-transactional patch-configuration <transactional-url> [flags]
```

```text
Updates only the configuration section (name, customization, keywords, Twitter account, Facebook app id); every other section is left untouched. Send the link's current version as If-Match for optimistic concurrency (a stale version is rejected with 409). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}/configuration
```

Examples:

```text
  wink studio link-transactional patch-configuration <transactional-url> --data @body.json
```

Options:

```text
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --facebook-app-id text            field facebookAppId of the body: text
  -h, --help[=true|false]               help for patch-configuration
      --if-match string                 only if the record still has this version: its version field, sent as the If-Match header
      --name text                       field name of the body: text (required)
      --twitter-account text            field twitterAccount of the body: text
```


## wink studio link-transactional patch-descriptions

Replaces only the localized descriptions; at least one is required

```text
wink studio link-transactional patch-descriptions <transactional-url> [flags]
```

```text
Replaces only the localized descriptions; at least one is required. Send the link's current version as If-Match for optimistic concurrency (a stale version is rejected with 409). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}/descriptions
```

Examples:

```text
  wink studio link-transactional patch-descriptions <transactional-url> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-descriptions
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink studio link-transactional patch-filter

Replaces only the room type / rate plan focus; sending neither makes the link hotel-level

```text
wink studio link-transactional patch-filter <transactional-url> [flags]
```

```text
Replaces only the room type / rate plan focus; sending neither makes the link hotel-level. Answers 400 for an invalid focus. Send the link's current version as If-Match for optimistic concurrency (a stale version is rejected with 409). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}/filter
```

Examples:

```text
  wink studio link-transactional patch-filter <transactional-url> --data @body.json
```

Options:

```text
      --data string                         the JSON request body: @file, - for standard input, or the JSON itself
      --default-rate-plan-identifier text   field defaultRatePlanIdentifier of the body: text
      --default-room-type-identifier text   field defaultRoomTypeIdentifier of the body: text
      --dry-run[=true|false]                show the request that would be sent, and send nothing
  -h, --help[=true|false]                   help for patch-filter
      --if-match string                     only if the record still has this version: its version field, sent as the If-Match header
```


## wink studio link-transactional patch-multimedia-theme

Replaces only the selected images and the theme (null theme means no theme)

```text
wink studio link-transactional patch-multimedia-theme <transactional-url> [flags]
```

```text
Replaces only the selected images and the theme (null theme means no theme). Send the link's current version as If-Match for optimistic concurrency (a stale version is rejected with 409). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}/multimedia-theme
```

Examples:

```text
  wink studio link-transactional patch-multimedia-theme <transactional-url> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-multimedia-theme
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --template-id text       field templateId of the body: text
      --theme text             field theme of the body: text; one of THEME_1
```


## wink studio link-transactional remove-supplier-url

Permanently removes the transactional URL

```text
wink studio link-transactional remove-supplier-url <transactional-url> [flags]
```

```text
Permanently removes the transactional URL. It will no longer be accessible after deletion.

DELETE /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}
```

Examples:

```text
  wink studio link-transactional remove-supplier-url <transactional-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-supplier-url
```


## wink studio link-transactional remove-supplier-urls

Permanently removes the given transactional URLs

```text
wink studio link-transactional remove-supplier-urls [flags]
```

```text
Permanently removes the given transactional URLs. Duplicates are collapsed and there is no maximum. Each identifier is reported once: as removed, or as failed with NOT_FOUND (no such link, or it belongs to another owner) or NOT_REMOVABLE (the link was generated for a social post).

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/bulk-delete
```

Examples:

```text
  wink studio link-transactional remove-supplier-urls --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-supplier-urls
```


## wink studio link-transactional show-cards

One signed social card per live template, drawn with the link's photo, its current price as a crawler would see it, and the requested language

```text
wink studio link-transactional show-cards <transactional-url> [flags]
```

```text
One signed social card per live template, drawn with the link's photo, its current price as a crawler would see it, and the requested language. Each URL is complete and does not expire (it is signed for one immutable template version); use it as is. Empty when the link has no photo or no template is live.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}/cards
```

Examples:

```text
  wink studio link-transactional show-cards <transactional-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-cards
      --language text          query parameter language: text
```


## wink studio link-transactional show-supplier-url

Retrieves a single transactional URL by its identifier, ensuring it belongs to the specified managing entity

```text
wink studio link-transactional show-supplier-url <transactional-url> [flags]
```

```text
Retrieves a single transactional URL by its identifier, ensuring it belongs to the specified managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}
```

Examples:

```text
  wink studio link-transactional show-supplier-url <transactional-url>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-supplier-url
```


## wink studio link-transactional update-supplier-url

Updates an existing transactional URL with the provided details

```text
wink studio link-transactional update-supplier-url <transactional-url> [flags]
```

```text
Updates an existing transactional URL with the provided details. Its unique identifier remains unchanged. The last update timestamp is automatically set to the current time.

PUT /api/managing-entity/{managingEntityIdentifier}/studio/transactional-url/{transactionalUrlIdentifier}
```

Examples:

```text
  wink studio link-transactional update-supplier-url <transactional-url> --data @body.json
```

Options:

```text
      --animate[=true|false]                field animate of the body: true or false
      --animate-delay number                field animateDelay of the body: a whole number
      --customization-identifier text       field customizationIdentifier of the body: text
      --data string                         the JSON request body: @file, - for standard input, or the JSON itself
      --default-rate-plan-identifier text   field defaultRatePlanIdentifier of the body: text
      --default-room-type-identifier text   field defaultRoomTypeIdentifier of the body: text
      --dry-run[=true|false]                show the request that would be sent, and send nothing
      --facebook-app-id text                field facebookAppId of the body: text
  -h, --help[=true|false]                   help for update-supplier-url
      --name text                           field name of the body: text (required)
      --supplier-identifier text            field supplierIdentifier of the body: text (required)
      --supply text                         field supply of the body: text; one of WINK, AGGREGATOR
      --template-id text                    field templateId of the body: text
      --theme text                          field theme of the body: text; one of THEME_1
      --twitter-account text                field twitterAccount of the body: text
```
