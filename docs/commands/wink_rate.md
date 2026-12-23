<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink rate

Daily rates, in short

```text
wink rate [command]
```

Options:

```text
  -h, --help[=true|false]   help for rate
```


## wink rate grid

Show the daily rates of the property between two dates

```text
wink rate grid [flags]
```

```text
Show the daily rates of the property between two dates.

A shortcut for "wink extranet daily-rate search-hotel-rates": the same request, and the same question before anything that is hard to undo.

Retrieve all daily rates across every master rate at a property for a specified date range.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/master-rate/rates/dates
```

Examples:

```text
  wink rate grid --from 2027-01-01 --to 2027-01-07
  wink rate grid --from 2027-01-01 --to 2027-01-07 --room-type <id> --rate-plan <id> -o table
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --from string            first day of the grid, such as 2027-01-31 (required)
  -h, --help[=true|false]      help for grid
      --rate-plan strings      only the rows of this rate plan (its id); repeat it for several
      --room-type strings      only the rows of this room type (its id); repeat it for several
      --to string              last day of the grid, such as 2027-02-06 (required)
```
