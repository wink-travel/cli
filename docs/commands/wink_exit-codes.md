<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink exit-codes

Exit codes of wink

```text
wink exits with one of these codes. Errors are written to stderr.

  0  success
  1  general error
  2  usage or validation error
  3  authentication required (log in again)
  4  forbidden: not a member of that account, or a missing scope
  5  not found
  6  rate limited
  7  server error
```

Options:

```text
  -h, --help[=true|false]   help for exit-codes
```
