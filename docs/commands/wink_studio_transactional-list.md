<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink studio transactional-list

Transactional list operations

```text
wink studio transactional-list [command]
```

Options:

```text
  -h, --help[=true|false]   help for transactional-list
```


## wink studio transactional-list add-item-to-seller-inventory-list

Appends a room, addressed by its item reference, to an existing CURATED list identified by its identifier

```text
wink studio transactional-list add-item-to-seller-inventory-list <list> [flags]
```

```text
Appends a room, addressed by its item reference, to an existing CURATED list identified by its identifier. Only GUEST_ROOM items can be listed (an ADD_ON, a venue or a HOTEL is rejected with 400). The itemIdentifier may be a master rate id or a room type id of the hotel: a room type is resolved to the earliest-created of its master rates that the list owner can sell, and the list stores that master rate. The same room added twice is a 409.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items
```

Examples:

```text
  wink studio transactional-list add-item-to-seller-inventory-list <list> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for add-item-to-seller-inventory-list
```


## wink studio transactional-list add-supplier-item-to-seller-inventory-list

Appends a supplier to an existing CURATED list, resolved to its best-priced room for the caller's location

```text
wink studio transactional-list add-supplier-item-to-seller-inventory-list <list> [flags]
```

```text
Appends a supplier to an existing CURATED list, resolved to its best-priced room for the caller's location.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items/supplier
```

Examples:

```text
  wink studio transactional-list add-supplier-item-to-seller-inventory-list <list> --data @body.json
```

Options:

```text
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for add-supplier-item-to-seller-inventory-list
      --supplier-identifier text   field supplierIdentifier of the body: text (required)
```


## wink studio transactional-list copy-item-to-seller-inventory-list

Duplicates an item into a target CURATED list, leaving the original item in place on the source list

```text
wink studio transactional-list copy-item-to-seller-inventory-list <item> [flags]
```

```text
Duplicates an item into a target CURATED list, leaving the original item in place on the source list.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items/{itemType}/{hotelIdentifier}/{itemIdentifier}
```

Examples:

```text
  wink studio transactional-list copy-item-to-seller-inventory-list <item> --list <list> --item-type <item-type> --hotel <hotel> --data @body.json
```

Options:

```text
      --data string                   the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for copy-item-to-seller-inventory-list
      --hotel string                  hotel of the path
      --item-type string              item-type of the path
      --list string                   list of the path
      --target-list-identifier text   field targetListIdentifier of the body: text (required)
```


## wink studio transactional-list create-seller-inventory-list

Creates a new curated or saved-search grid for the managing entity from the supplied request

```text
wink studio transactional-list create-seller-inventory-list [flags]
```

```text
Creates a new curated or saved-search grid for the managing entity from the supplied request. Returns the created grid with its assigned identifier.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list
```

Examples:

```text
  wink studio transactional-list create-seller-inventory-list --data @body.json
```

Options:

```text
      --animate[=true|false]            field animate of the body: true or false
      --animate-delay number            field animateDelay of the body: a whole number
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for create-seller-inventory-list
      --kind text                       field kind of the body: text; one of FAVORITE, NORMAL
      --name text                       field name of the body: text (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW
      --source text                     field source of the body: text; one of CURATED, SEARCH, RANKED (required)
```


## wink studio transactional-list create-seller-inventory-list-with-supplier

Creates a new curated list seeded with a supplier resolved to its best-priced room for the caller's location

```text
wink studio transactional-list create-seller-inventory-list-with-supplier [flags]
```

```text
Creates a new curated list seeded with a supplier resolved to its best-priced room for the caller's location.

POST /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/supplier
```

Examples:

```text
  wink studio transactional-list create-seller-inventory-list-with-supplier --data @body.json
```

Options:

```text
      --data string                the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]       show the request that would be sent, and send nothing
  -h, --help[=true|false]          help for create-seller-inventory-list-with-supplier
      --name text                  field name of the body: text (required)
      --supplier-identifier text   field supplierIdentifier of the body: text (required)
```


## wink studio transactional-list list-seller-inventory-lists

Lists all curated, saved-search and ranked grids owned by the managing entity, optionally filtered to one source

```text
wink studio transactional-list list-seller-inventory-lists [flags]
```

```text
Lists all curated, saved-search and ranked grids owned by the managing entity, optionally filtered to one source.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list
```

Examples:

```text
  wink studio transactional-list list-seller-inventory-lists
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-seller-inventory-lists
      --source text            query parameter source: text; one of CURATED, SEARCH, RANKED
```


## wink studio transactional-list move-item-to-seller-inventory-list

Relocates an item to a target CURATED list, removing it from the source list

```text
wink studio transactional-list move-item-to-seller-inventory-list <item> [flags]
```

```text
Relocates an item to a target CURATED list, removing it from the source list.

PUT /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items/{itemType}/{hotelIdentifier}/{itemIdentifier}
```

Examples:

```text
  wink studio transactional-list move-item-to-seller-inventory-list <item> --list <list> --item-type <item-type> --hotel <hotel> --data @body.json
```

Options:

```text
      --data string                   the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]          show the request that would be sent, and send nothing
  -h, --help[=true|false]             help for move-item-to-seller-inventory-list
      --hotel string                  hotel of the path
      --item-type string              item-type of the path
      --list string                   list of the path
      --target-list-identifier text   field targetListIdentifier of the body: text (required)
```


## wink studio transactional-list remove-item-from-seller-inventory-list

Deletes a single item from a CURATED list, addressed by its item reference

```text
wink studio transactional-list remove-item-from-seller-inventory-list <item> [flags]
```

```text
Deletes a single item from a CURATED list, addressed by its item reference.

DELETE /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items/{itemType}/{hotelIdentifier}/{itemIdentifier}
```

Examples:

```text
  wink studio transactional-list remove-item-from-seller-inventory-list <item> --list <list> --item-type <item-type> --hotel <hotel>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-item-from-seller-inventory-list
      --hotel string           hotel of the path
      --item-type string       item-type of the path
      --list string            list of the path
```


## wink studio transactional-list remove-seller-inventory-list

Permanently removes the identified curated or saved-search grid belonging to the managing entity

```text
wink studio transactional-list remove-seller-inventory-list <list> [flags]
```

```text
Permanently removes the identified curated or saved-search grid belonging to the managing entity. Returns the deleted grid. Deleting the auto-created FAVORITE list returns 409.

DELETE /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}
```

Examples:

```text
  wink studio transactional-list remove-seller-inventory-list <list>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-seller-inventory-list
```


## wink studio transactional-list show-seller-inventory-list

Retrieves a single curated or saved-search grid by its identifier, scoped to the owning managing entity; returns 404 if not found

```text
wink studio transactional-list show-seller-inventory-list <list> [flags]
```

```text
Retrieves a single curated or saved-search grid by its identifier, scoped to the owning managing entity; returns 404 if not found.

GET /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}
```

Examples:

```text
  wink studio transactional-list show-seller-inventory-list <list>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-seller-inventory-list
```


## wink studio transactional-list sort-seller-inventory-list-items

Applies a new display order to the items within an existing CURATED list

```text
wink studio transactional-list sort-seller-inventory-list-items <list> [flags]
```

```text
Applies a new display order to the items within an existing CURATED list.

PATCH /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}/items/sort
```

Examples:

```text
  wink studio transactional-list sort-seller-inventory-list-items <list> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for sort-seller-inventory-list-items
```


## wink studio transactional-list update-seller-inventory-list

Updates the identified curated or saved-search grid owned by the managing entity with the values in the request body

```text
wink studio transactional-list update-seller-inventory-list <list> [flags]
```

```text
Updates the identified curated or saved-search grid owned by the managing entity with the values in the request body. Returns the updated grid.

PUT /api/managing-entity/{managingEntityIdentifier}/studio/transactional-list/{listIdentifier}
```

Examples:

```text
  wink studio transactional-list update-seller-inventory-list <list> --data @body.json
```

Options:

```text
      --animate[=true|false]            field animate of the body: true or false
      --animate-delay number            field animateDelay of the body: a whole number
      --customization-identifier text   field customizationIdentifier of the body: text
      --data string                     the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]            show the request that would be sent, and send nothing
  -h, --help[=true|false]               help for update-seller-inventory-list
      --kind text                       field kind of the body: text; one of FAVORITE, NORMAL
      --name text                       field name of the body: text (required)
      --sort text                       field sort of the body: text; one of RECOMMENDED, PRICE_LOW_TO_HIGH, PRICE_HIGH_TO_LOW, ECO, STAR_RATING_LOW_TO_HIGH, STAR_RATING_HIGH_TO_LOW
      --source text                     field source of the body: text; one of CURATED, SEARCH, RANKED (required)
```
