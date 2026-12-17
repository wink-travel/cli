<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet media

Media operations

```text
wink extranet media [command]
```

Options:

```text
  -h, --help[=true|false]   help for media
```


## wink extranet media create-multimedia

Attach a single image or video record to the property

```text
wink extranet media create-multimedia [flags]
```

```text
Attach a single image or video record to the property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia
```

Examples:

```text
  wink extranet media create-multimedia --data @body.json
```

Options:

```text
      --angle text                   field angle of the body: text
      --category text                field category of the body: text
      --data string                  the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]         show the request that would be sent, and send nothing
      --height number                field height of the body: a whole number (required)
  -h, --help[=true|false]            help for create-multimedia
      --identifier text              field identifier of the body: text (required)
      --is-landscape[=true|false]    field isLandscape of the body: true or false
      --lifestyle-type text          field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --multimedia-identifier text   field multimediaIdentifier of the body: text (required)
      --published[=true|false]       field published of the body: true or false
      --sort number                  field sort of the body: a whole number (required)
      --source text                  field source of the body: text; one of YOUTUBE, CDN (required)
      --type text                    field type of the body: text; one of IMAGE, VIDEO, AUDIO, RAW (required)
      --width number                 field width of the body: a whole number (required)
```


## wink extranet media remove-list

Remove several media records from the property in one call, given their identifiers

```text
wink extranet media remove-list [flags]
```

```text
Remove several media records from the property in one call, given their identifiers.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/list
```

Examples:

```text
  wink extranet media remove-list --multimedia-identifiers <multimedia-identifiers>
```

Options:

```text
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for remove-list
      --multimedia-identifiers text   query parameter multimediaIdentifiers: text, may be repeated (required)
```


## wink extranet media remove-property-multimedia

Remove a single media asset from the property by its identifier

```text
wink extranet media remove-property-multimedia <multimedia> [flags]
```

```text
Remove a single media asset from the property by its identifier.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet media remove-property-multimedia <multimedia>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-property-multimedia
```


## wink extranet media show-list

List a property's general images and videos, ordered by their configured sort position

```text
wink extranet media show-list [flags]
```

```text
List a property's general images and videos, ordered by their configured sort position.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/list
```

Examples:

```text
  wink extranet media show-list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-list
```


## wink extranet media update-list

Save the property's full media collection in one call, creating or updating each entry

```text
wink extranet media update-list [flags]
```

```text
Save the property's full media collection in one call, creating or updating each entry. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/list
```

Examples:

```text
  wink extranet media update-list --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update-list
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
```


## wink extranet media update-multimedia

Update the attributes of a single media record identified by its identifier

```text
wink extranet media update-multimedia <multimedia> [flags]
```

```text
Update the attributes of a single media record identified by its identifier. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/{multimediaIdentifier}
```

Examples:

```text
  wink extranet media update-multimedia <multimedia> --data @body.json
```

Options:

```text
      --angle text                   field angle of the body: text
      --category text                field category of the body: text
      --data string                  the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]         show the request that would be sent, and send nothing
      --height number                field height of the body: a whole number (required)
  -h, --help[=true|false]            help for update-multimedia
      --identifier text              field identifier of the body: text (required)
      --if-match string              only if the record still has this version: its version field, sent as the If-Match header
      --is-landscape[=true|false]    field isLandscape of the body: true or false
      --lifestyle-type text          field lifestyleType of the body: text; one of LIFESTYLE_HEALTH_FITNESS, LIFESTYLE_RELAX, LIFESTYLE_ADULT_ONLY, LIFESTYLE_ADVENTURE, LIFESTYLE_BUSINESS, LIFESTYLE_LGBT, LIFESTYLE_SINGLE_PARENT, LIFESTYLE_SOLO_FEMALE, LIFESTYLE_BEAUTY, LIFESTYLE_FOODIE, LIFESTYLE_FAMILY, LIFESTYLE_ROMANCE, LIFESTYLE_COUPLE, LIFESTYLE_SOLO, LIFESTYLE_BACKPACKER, LIFESTYLE_SHOPPING, LIFESTYLE_SPORTS, LIFESTYLE_MOUNTAIN, LIFESTYLE_BEACH, LIFESTYLE_CITY, LIFESTYLE_COUNTRY, LIFESTYLE_CULTURE, LIFESTYLE_ECO
      --multimedia-identifier text   field multimediaIdentifier of the body: text (required)
      --published[=true|false]       field published of the body: true or false
      --sort number                  field sort of the body: a whole number (required)
      --source text                  field source of the body: text; one of YOUTUBE, CDN (required)
      --type text                    field type of the body: text; one of IMAGE, VIDEO, AUDIO, RAW (required)
      --width number                 field width of the body: a whole number (required)
```


## wink extranet media upload-multipart-files

Upload image and/or video files to the Wink CDN and attach the resulting assets to the property

```text
wink extranet media upload-multipart-files [flags]
```

```text
Upload image and/or video files to the Wink CDN and attach the resulting assets to the property.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/upload
```

Examples:

```text
  wink extranet media upload-multipart-files --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; repeatable, the files are sent in the order given; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-multipart-files
```
