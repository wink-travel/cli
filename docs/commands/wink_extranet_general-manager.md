<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet general-manager

General manager operations

```text
wink extranet general-manager [command]
```

Options:

```text
  -h, --help[=true|false]   help for general-manager
```


## wink extranet general-manager update

Saves the general manager's profile details for the property and returns the updated record

```text
wink extranet general-manager update [flags]
```

```text
Saves the general manager's profile details for the property and returns the updated record. Send the property's current version as If-Match for optimistic concurrency (409 on conflict).

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/general-manager
```

Examples:

```text
  wink extranet general-manager update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
      --if-match string        only if the record still has this version: its version field, sent as the If-Match header
      --name text              field name of the body: text (required)
```


## wink extranet general-manager upload-profile-picture

Uploads a multipart image or video to the Wink CDN and attaches it to the property's general manager profile

```text
wink extranet general-manager upload-profile-picture [flags]
```

```text
Uploads a multipart image or video to the Wink CDN and attaches it to the property's general manager profile.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/multimedia/general-manager/upload
```

Examples:

```text
  wink extranet general-manager upload-profile-picture --file <file>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --file stringArray       file to upload; a large file may need a longer --timeout
  -h, --help[=true|false]      help for upload-profile-picture
```
