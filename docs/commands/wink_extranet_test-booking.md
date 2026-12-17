<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet test-booking

Test booking operations

```text
wink extranet test-booking [command]
```

Options:

```text
  -h, --help[=true|false]   help for test-booking
```


## wink extranet test-booking create

Runs a sandbox booking so the property can verify a sales channel returns the expected rates and availability

```text
wink extranet test-booking create [flags]
```

```text
Runs a sandbox booking so the property can verify a sales channel returns the expected rates and availability.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sandbox/booking
```

Examples:

```text
  wink extranet test-booking create --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for create
      --quantity number        field quantity of the body: a whole number
```
