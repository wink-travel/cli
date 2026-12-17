<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet report

Report operations

```text
wink extranet report [command]
```

Options:

```text
  -h, --help[=true|false]   help for report
```


## wink extranet report generate-property-report

Generates a CSV report filtered to show only bookings associated with the specified property

```text
wink extranet report generate-property-report [flags]
```

```text
Generates a CSV report filtered to show only bookings associated with the specified property. The report excludes failed bookings and shows inventory-specific metrics.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/report/csv
```

Examples:

```text
  wink extranet report generate-property-report --data @body.json
```

Options:

```text
      --data string             the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]    show the request that would be sent, and send nothing
  -h, --help[=true|false]       help for generate-property-report
      --report-data-type text   field reportDataType of the body: text; one of PROPERTY, USER, BOOKING, ACCOUNT (required)
      --report-name text        field reportName of the body: text (required)
```
