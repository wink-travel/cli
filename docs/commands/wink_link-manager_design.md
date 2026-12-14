<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink link-manager design

Design operations

```text
wink link-manager design [command]
```

Options:

```text
  -h, --help[=true|false]   help for design
```


## wink link-manager design show-syndication-settings

Load the account's WinkLinks syndication settings along with its resolved theme colors

```text
wink link-manager design show-syndication-settings [flags]
```

```text
Load the account's WinkLinks syndication settings along with its resolved theme colors.

GET /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/settings
```

Examples:

```text
  wink link-manager design show-syndication-settings
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-syndication-settings
```


## wink link-manager design upsert-syndication-settings

Create or replace the account's WinkLinks syndication settings

```text
wink link-manager design upsert-syndication-settings [flags]
```

```text
Create or replace the account's WinkLinks syndication settings.

PUT /api/managing-entity/{managingEntityIdentifier}/wink-links/syndication/settings
```

Examples:

```text
  wink link-manager design upsert-syndication-settings --data @body.json
```

Options:

```text
      --account-name-size text                  field accountNameSize of the body: text; one of SM, MD, LG, XL
      --card-size text                          field cardSize of the body: text; one of FROM_CUSTOMIZATION, BANNER, BOOK, DETAIL
      --customization-identifier text           field customizationIdentifier of the body: text (required)
      --data string                             the JSON request body: @file, - for standard input, or the JSON itself
      --desktop-gradient-angle number           field desktopGradientAngle of the body: a whole number
      --desktop-gradient-enabled[=true|false]   field desktopGradientEnabled of the body: true or false
      --desktop-gradient-type text              field desktopGradientType of the body: text; one of LINEAR, RADIAL
      --desktop-pattern text                    field desktopPattern of the body: text; one of GRID, DOT_MATRIX, DIAGONAL_LINES, GRADIENT_MESH, CHECKERBOARD
      --dry-run[=true|false]                    show the request that would be sent, and send nothing
      --font-id text                            field fontId of the body: text; one of UI_SANS_SERIF, UI_SERIF, PLAYFAIR_DISPLAY, LIBRE_BASKERVILLE, CORMORANT_GARAMOND, JOSEFIN_SANS, RALEWAY, LORA, SPACE_GROTESK, DM_SERIF_DISPLAY, OUTFIT, CRIMSON_PRO, CINZEL, BODONI_MODA, EB_GARAMOND, ITALIANA, FORUM, TENOR_SANS, GILDA_DISPLAY, MARCELLUS
  -h, --help[=true|false]                       help for upsert-syndication-settings
      --item-display text                       field itemDisplay of the body: text; one of FROM_LAYOUT, BANNER, BANNER_INTELLIGENT (required)
      --layout-display text                     field layoutDisplay of the body: text; one of LIST, GRID_ROWS, GRID_COLUMNS, GRID_SINGLE_COLUMN
      --mobile-gradient-angle number            field mobileGradientAngle of the body: a whole number
      --mobile-gradient-enabled[=true|false]    field mobileGradientEnabled of the body: true or false
      --mobile-gradient-type text               field mobileGradientType of the body: text; one of LINEAR, RADIAL
      --mobile-pattern text                     field mobilePattern of the body: text; one of GRID, DOT_MATRIX, DIAGONAL_LINES, GRADIENT_MESH, CHECKERBOARD
      --online-presence-position text           field onlinePresencePosition of the body: text; one of TOP, BOTTOM
      --profile-picture-geometry text           field profilePictureGeometry of the body: text; one of CIRCLE, RECTANGLE, HERO
      --profile-picture-size text               field profilePictureSize of the body: text; one of SM, MD, LG
```
