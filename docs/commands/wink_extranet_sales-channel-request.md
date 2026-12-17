<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet sales-channel-request

Sales channel request operations

```text
wink extranet sales-channel-request [command]
```

Options:

```text
  -h, --help[=true|false]   help for sales-channel-request
```


## wink extranet sales-channel-request create

Submits a new sales-channel relationship request on behalf of the property and returns the persisted request

```text
wink extranet sales-channel-request create [flags]
```

```text
Submits a new sales-channel relationship request on behalf of the property and returns the persisted request.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/sales-channel/request
```

Examples:

```text
  wink extranet sales-channel-request create --data @body.json
```

Options:

```text
      --data string                 the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]        show the request that would be sent, and send nothing
  -h, --help[=true|false]           help for create
      --introductory-message text   field introductoryMessage of the body: text (required)
      --request-type text           field requestType of the body: text; one of DIRECT_CONNECTION (required)
      --supplier-identifier text    field supplierIdentifier of the body: text (required)
```


## wink extranet sales-channel-request list

Returns the inbound relationship requests awaiting this supplier property's decision (those in the REQUESTING state)

```text
wink extranet sales-channel-request list [flags]
```

```text
Returns the inbound relationship requests awaiting this supplier property's decision (those in the REQUESTING state).

GET /api/managing-entity/{managingEntityIdentifier}/extranet/sales-channel/request/list
```

Examples:

```text
  wink extranet sales-channel-request list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet sales-channel-request remove

Rejects the inbound relationship request identified by its sales-channel request identifier and returns the resulting record

```text
wink extranet sales-channel-request remove <sales-channel-request> [flags]
```

```text
Rejects the inbound relationship request identified by its sales-channel request identifier and returns the resulting record.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/sales-channel/request/{salesChannelRequestIdentifier}
```

Examples:

```text
  wink extranet sales-channel-request remove <sales-channel-request>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove
```
