<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink settings customization

Customization operations

```text
wink settings customization [command]
```

Options:

```text
  -h, --help[=true|false]   help for customization
```


## wink settings customization create

Persists a new customization template for the managing entity and returns the created record

```text
wink settings customization create [flags]
```

```text
Persists a new customization template for the managing entity and returns the created record.

POST /api/managing-entity/{managingEntityIdentifier}/customization
```

Examples:

```text
  wink settings customization create --data @body.json
```

Options:

```text
      --append-to-page-title text                                          field appendToPageTitle of the body: text
      --card-design text                                                   field cardDesign of the body: text; one of DEFAULT
      --card-layout text                                                   field cardLayout of the body: text; one of HORIZONTAL, VERTICAL
      --card-size text                                                     field cardSize of the body: text; one of BANNER, BOOK, DETAIL
      --data string                                                        the JSON request body: @file, - for standard input, or the JSON itself
      --default-currency text                                              field defaultCurrency of the body: text
      --default-language text                                              field defaultLanguage of the body: text
      --default-lifestyle text                                             field defaultLifestyle of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --dry-run[=true|false]                                               show the request that would be sent, and send nothing
      --end-date date                                                      field endDate of the body: a date, YYYY-MM-DD
      --font-id text                                                       field fontId of the body: text; one of UI_SANS_SERIF, UI_SERIF, PLAYFAIR_DISPLAY, LIBRE_BASKERVILLE, CORMORANT_GARAMOND, JOSEFIN_SANS, RALEWAY, LORA, SPACE_GROTESK, DM_SERIF_DISPLAY, OUTFIT, CRIMSON_PRO, CINZEL, BODONI_MODA, EB_GARAMOND, ITALIANA, FORUM, TENOR_SANS, GILDA_DISPLAY, MARCELLUS
      --google-analytics-measurement-id text                               field googleAnalyticsMeasurementId of the body: text
      --google-maps-apikey text                                            field googleMapsAPIKey of the body: text
      --google-tag-manager-container-id text                               field googleTagManagerContainerId of the body: text
  -h, --help[=true|false]                                                  help for create
      --hosted-booking-engine-url text                                     field hostedBookingEngineUrl of the body: text
      --layout text                                                        field layout of the body: text; one of INFORMATIONAL, TRANSACTIONAL
      --name text                                                          field name of the body: text (required)
      --number-of-advance-days number                                      field numberOfAdvanceDays of the body: a whole number
      --number-of-stay-days number                                         field numberOfStayDays of the body: a whole number
      --self-hosted[=true|false]                                           field selfHosted of the body: true or false
      --send-booking-notification-emails-to-booker[=true|false]            field sendBookingNotificationEmailsToBooker of the body: true or false
      --send-booking-notification-emails-to-channel-manager[=true|false]   field sendBookingNotificationEmailsToChannelManager of the body: true or false
      --send-booking-notification-emails-to-property[=true|false]          field sendBookingNotificationEmailsToProperty of the body: true or false
      --show-rankings[=true|false]                                         field showRankings of the body: true or false
      --show-search[=true|false]                                           field showSearch of the body: true or false
      --show-unavailable-card[=true|false]                                 field showUnavailableCard of the body: true or false
      --start-date date                                                    field startDate of the body: a date, YYYY-MM-DD
      --use-days[=true|false]                                              field useDays of the body: true or false
      --wc-book-click-action text                                          field wcBookClickAction of the body: text; one of FORWARD_TO_IBE, IBE_MODAL
```


## wink settings customization create-draft-customization

Creates a non-primary customization seeded with the platform defaults so a section-by-section editor has an id to patch against

```text
wink settings customization create-draft-customization [flags]
```

```text
Creates a non-primary customization seeded with the platform defaults so a section-by-section editor has an id to patch against. Takes no body; each section is then saved with its own PATCH. Requires MARKETING:WRITE.

POST /api/managing-entity/{managingEntityIdentifier}/customization/draft
```

Examples:

```text
  wink settings customization create-draft-customization
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create-draft-customization
```


## wink settings customization list-application-configurations-by-owner

Returns every customization template owned by the given managing entity

```text
wink settings customization list-application-configurations-by-owner [flags]
```

```text
Returns every customization template owned by the given managing entity.

GET /api/managing-entity/{managingEntityIdentifier}/customization/list
```

Examples:

```text
  wink settings customization list-application-configurations-by-owner
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-application-configurations-by-owner
```


## wink settings customization patch-analytics

Replaces only the analytics section (Google Analytics, Tag Manager and Maps keys) of a customization and returns the full updated customization

```text
wink settings customization patch-analytics <customization> [flags]
```

```text
Replaces only the analytics section (Google Analytics, Tag Manager and Maps keys) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/analytics
```

Examples:

```text
  wink settings customization patch-analytics <customization> --data @body.json
```

Options:

```text
      --data string                            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                   show the request that would be sent, and send nothing
      --google-analytics-measurement-id text   field googleAnalyticsMeasurementId of the body: text
      --google-maps-apikey text                field googleMapsAPIKey of the body: text
      --google-tag-manager-container-id text   field googleTagManagerContainerId of the body: text
  -h, --help[=true|false]                      help for patch-analytics
      --if-match string                        only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings customization patch-booking

Replaces only the booking section (book click action, card and search display flags, hosting, and booking notification emails) of a customization and returns the full updated customization

```text
wink settings customization patch-booking <customization> [flags]
```

```text
Replaces only the booking section (book click action, card and search display flags, hosting, and booking notification emails) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/booking
```

Examples:

```text
  wink settings customization patch-booking <customization> --data @body.json
```

Options:

```text
      --data string                                                        the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                                               show the request that would be sent, and send nothing
  -h, --help[=true|false]                                                  help for patch-booking
      --hosted-booking-engine-url text                                     field hostedBookingEngineUrl of the body: text
      --if-match string                                                    only if the record still has this version: its version field, sent as the If-Match header
      --self-hosted[=true|false]                                           field selfHosted of the body: true or false (required)
      --send-booking-notification-emails-to-booker[=true|false]            field sendBookingNotificationEmailsToBooker of the body: true or false (required)
      --send-booking-notification-emails-to-channel-manager[=true|false]   field sendBookingNotificationEmailsToChannelManager of the body: true or false (required)
      --send-booking-notification-emails-to-property[=true|false]          field sendBookingNotificationEmailsToProperty of the body: true or false (required)
      --show-rankings[=true|false]                                         field showRankings of the body: true or false (required)
      --show-search[=true|false]                                           field showSearch of the body: true or false (required)
      --show-unavailable-card[=true|false]                                 field showUnavailableCard of the body: true or false (required)
      --wc-book-click-action text                                          field wcBookClickAction of the body: text; one of FORWARD_TO_IBE, IBE_MODAL (required)
```


## wink settings customization patch-branding

Replaces only the branding section (card design, card layout, card size, page layout and font) of a customization and returns the full updated customization

```text
wink settings customization patch-branding <customization> [flags]
```

```text
Replaces only the branding section (card design, card layout, card size, page layout and font) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/branding
```

Examples:

```text
  wink settings customization patch-branding <customization> --data @body.json
```

Options:

```text
      --card-design text       field cardDesign of the body: text; one of DEFAULT
      --card-layout text       field cardLayout of the body: text; one of HORIZONTAL, VERTICAL
      --card-size text         field cardSize of the body: text; one of BANNER, BOOK, DETAIL
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --font-id text           field fontId of the body: text; one of UI_SANS_SERIF, UI_SERIF, PLAYFAIR_DISPLAY, LIBRE_BASKERVILLE, CORMORANT_GARAMOND, JOSEFIN_SANS, RALEWAY, LORA, SPACE_GROTESK, DM_SERIF_DISPLAY, OUTFIT, CRIMSON_PRO, CINZEL, BODONI_MODA, EB_GARAMOND, ITALIANA, FORUM, TENOR_SANS, GILDA_DISPLAY, MARCELLUS
  -h, --help[=true|false]      help for patch-branding
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --layout text            field layout of the body: text; one of INFORMATIONAL, TRANSACTIONAL
```


## wink settings customization patch-email

Replaces only the email section (confirmation-email logos) of a customization and returns the full updated customization

```text
wink settings customization patch-email <customization> [flags]
```

```text
Replaces only the email section (confirmation-email logos) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/email
```

Examples:

```text
  wink settings customization patch-email <customization> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-email
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings customization patch-general

Replaces only the general section (name, default currency and language, and page-title suffix) of a customization and returns the full updated customization

```text
wink settings customization patch-general <customization> [flags]
```

```text
Replaces only the general section (name, default currency and language, and page-title suffix) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/general
```

Examples:

```text
  wink settings customization patch-general <customization> --data @body.json
```

Options:

```text
      --append-to-page-title text   field appendToPageTitle of the body: text
      --data string                 the JSON request body: @file, - for standard input, or the JSON itself
      --default-currency text       field defaultCurrency of the body: text
      --default-language text       field defaultLanguage of the body: text
      --dry-run[=true|false]        show the request that would be sent, and send nothing
  -h, --help[=true|false]           help for patch-general
      --if-match string             only if the record still has this version: its version field, sent as the If-Match header
      --name text                   field name of the body: text (required)
```


## wink settings customization patch-itinerary

Replaces only the itinerary section (initial date window, room configuration and promotional codes) of a customization and returns the full updated customization

```text
wink settings customization patch-itinerary <customization> [flags]
```

```text
Replaces only the itinerary section (initial date window, room configuration and promotional codes) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/itinerary
```

Examples:

```text
  wink settings customization patch-itinerary <customization> --data @body.json
```

Options:

```text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
      --end-date date                   field endDate of the body: a date, YYYY-MM-DD
  -h, --help[=true|false]               help for patch-itinerary
      --if-match string                 only if the record still has this version: its version field, sent as the If-Match header
      --number-of-advance-days number   field numberOfAdvanceDays of the body: a whole number
      --number-of-stay-days number      field numberOfStayDays of the body: a whole number
      --start-date date                 field startDate of the body: a date, YYYY-MM-DD
      --use-days[=true|false]           field useDays of the body: true or false (required)
```


## wink settings customization patch-theme

Replaces only the theme section (colour palette) of a customization and returns the full updated customization

```text
wink settings customization patch-theme <customization> [flags]
```

```text
Replaces only the theme section (colour palette) of a customization and returns the full updated customization. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict). Requires MARKETING:WRITE.

PATCH /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}/theme
```

Examples:

```text
  wink settings customization patch-theme <customization> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for patch-theme
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink settings customization remove

Removes the customization template identified by its identifier from the managing entity

```text
wink settings customization remove <customization> [flags]
```

```text
Removes the customization template identified by its identifier from the managing entity.

DELETE /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}
```

Examples:

```text
  wink settings customization remove <customization>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```


## wink settings customization show-application-configuration

Loads a single customization template by its identifier

```text
wink settings customization show-application-configuration <customization> [flags]
```

```text
Loads a single customization template by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}
```

Examples:

```text
  wink settings customization show-application-configuration <customization>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-application-configuration
```


## wink settings customization show-primary-application-configuration

Loads the managing entity's default customization template, failing when none is designated primary

```text
wink settings customization show-primary-application-configuration [flags]
```

```text
Loads the managing entity's default customization template, failing when none is designated primary.

GET /api/managing-entity/{managingEntityIdentifier}/customization
```

Examples:

```text
  wink settings customization show-primary-application-configuration
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-primary-application-configuration
```


## wink settings customization update

Replaces the stored customization template identified by its identifier with the supplied values

```text
wink settings customization update <customization> [flags]
```

```text
Replaces the stored customization template identified by its identifier with the supplied values. Send the customization's current version as If-Match for optimistic concurrency (409 on conflict).

PUT /api/managing-entity/{managingEntityIdentifier}/customization/{customizationIdentifier}
```

Examples:

```text
  wink settings customization update <customization> --data @body.json
```

Options:

```text
      --append-to-page-title text                                          field appendToPageTitle of the body: text
      --card-design text                                                   field cardDesign of the body: text; one of DEFAULT
      --card-layout text                                                   field cardLayout of the body: text; one of HORIZONTAL, VERTICAL
      --card-size text                                                     field cardSize of the body: text; one of BANNER, BOOK, DETAIL
      --data string                                                        the JSON request body: @file, - for standard input, or the JSON itself
      --default-currency text                                              field defaultCurrency of the body: text
      --default-language text                                              field defaultLanguage of the body: text
      --default-lifestyle text                                             field defaultLifestyle of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --dry-run[=true|false]                                               show the request that would be sent, and send nothing
      --end-date date                                                      field endDate of the body: a date, YYYY-MM-DD
      --font-id text                                                       field fontId of the body: text; one of UI_SANS_SERIF, UI_SERIF, PLAYFAIR_DISPLAY, LIBRE_BASKERVILLE, CORMORANT_GARAMOND, JOSEFIN_SANS, RALEWAY, LORA, SPACE_GROTESK, DM_SERIF_DISPLAY, OUTFIT, CRIMSON_PRO, CINZEL, BODONI_MODA, EB_GARAMOND, ITALIANA, FORUM, TENOR_SANS, GILDA_DISPLAY, MARCELLUS
      --google-analytics-measurement-id text                               field googleAnalyticsMeasurementId of the body: text
      --google-maps-apikey text                                            field googleMapsAPIKey of the body: text
      --google-tag-manager-container-id text                               field googleTagManagerContainerId of the body: text
  -h, --help[=true|false]                                                  help for update
      --hosted-booking-engine-url text                                     field hostedBookingEngineUrl of the body: text
      --if-match string                                                    only if the record still has this version: its version field, sent as the If-Match header
      --layout text                                                        field layout of the body: text; one of INFORMATIONAL, TRANSACTIONAL
      --name text                                                          field name of the body: text (required)
      --number-of-advance-days number                                      field numberOfAdvanceDays of the body: a whole number
      --number-of-stay-days number                                         field numberOfStayDays of the body: a whole number
      --self-hosted[=true|false]                                           field selfHosted of the body: true or false
      --send-booking-notification-emails-to-booker[=true|false]            field sendBookingNotificationEmailsToBooker of the body: true or false
      --send-booking-notification-emails-to-channel-manager[=true|false]   field sendBookingNotificationEmailsToChannelManager of the body: true or false
      --send-booking-notification-emails-to-property[=true|false]          field sendBookingNotificationEmailsToProperty of the body: true or false
      --show-rankings[=true|false]                                         field showRankings of the body: true or false
      --show-search[=true|false]                                           field showSearch of the body: true or false
      --show-unavailable-card[=true|false]                                 field showUnavailableCard of the body: true or false
      --start-date date                                                    field startDate of the body: a date, YYYY-MM-DD
      --use-days[=true|false]                                              field useDays of the body: true or false
      --wc-book-click-action text                                          field wcBookClickAction of the body: text; one of FORWARD_TO_IBE, IBE_MODAL
```
