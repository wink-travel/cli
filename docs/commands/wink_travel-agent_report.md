<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink travel-agent report

Report operations

```text
wink travel-agent report [command]
```

Options:

```text
  -h, --help[=true|false]   help for report
```


## wink travel-agent report generate-agent-report

Generates a CSV report filtered to show only bookings associated with the specified managing entity (travel agent)

```text
wink travel-agent report generate-agent-report [flags]
```

```text
Generates a CSV report filtered to show only bookings associated with the specified managing entity (travel agent). The report excludes failed bookings.

POST /api/managing-entity/{managingEntityIdentifier}/travel-agent/report/csv
```

Examples:

```text
  wink travel-agent report generate-agent-report --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for generate-agent-report
      --report-data-type text   field reportDataType of the body: text; one of PROPERTY, USER, BOOKING, ACCOUNT (required)
      --report-name text        field reportName of the body: text (required)
```
