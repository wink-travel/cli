<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet welcome-text

Welcome text operations

```text
wink extranet welcome-text [command]
```

Options:

```text
  -h, --help[=true|false]   help for welcome-text
```


## wink extranet welcome-text improve

Uses AI to refine the property's existing welcome description and returns the improved copy without saving it

```text
wink extranet welcome-text improve [flags]
```

```text
Uses AI to refine the property's existing welcome description and returns the improved copy without saving it. Requires CONTENT:WRITE on the managing entity.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/welcome-text/improve
```

Examples:

```text
  wink extranet welcome-text improve --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --description text       field description of the body: text (required)
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for improve
      --language text          field language of the body: text (required)
      --name text              field name of the body: text (required)
```


## wink extranet welcome-text suggest-property

Generates an AI-suggested welcome description for the property from the supplied prompt, returning the suggestion without saving it

```text
wink extranet welcome-text suggest-property [flags]
```

```text
Generates an AI-suggested welcome description for the property from the supplied prompt, returning the suggestion without saving it. Requires CONTENT:WRITE on the managing entity.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/property/welcome-text/suggest
```

Examples:

```text
  wink extranet welcome-text suggest-property --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for suggest-property
      --language text          field language of the body: text (required)
```


## wink extranet welcome-text update

Persists the localized welcome text for the given property from the supplied request

```text
wink extranet welcome-text update [flags]
```

```text
Persists the localized welcome text for the given property from the supplied request. Requires CONTENT:WRITE on the managing entity.

PATCH /api/managing-entity/{managingEntityIdentifier}/extranet/property/welcome-text
```

Examples:

```text
  wink extranet welcome-text update --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for update
```
