<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink api

Call any platform operation

```text
wink api <path> [flags]
```

```text
Call any platform operation, such as /api/managing-entity/{account}/webhook/list.
{account} and {managingEntityIdentifier} stand for the account in force.
Nothing asks for confirmation before a request that changes data.
```

Options:

```text
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -F, --field stringArray       a typed field: true, false, null, a number, @file or @-
      --form stringArray        a part of a multipart form: name=text, or name=@file to upload a file
  -H, --header stringArray      a request header, 'Name: value'
  -h, --help[=true|false]       help for api
      --host string             server to call: api or integrations (by default it follows from the path)
  -i, --include[=true|false]    show the status and headers of the answer
      --input string            file holding the request body, or - for standard input
  -X, --method string           request method; GET, or POST when there is something to send
      --paginate[=true|false]   fetch every page of a list or grid and merge them into one
  -f, --raw-field stringArray   a string field, key=value
```
