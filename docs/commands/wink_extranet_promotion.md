<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet promotion

Promotion operations

```text
wink extranet promotion [command]
```

Options:

```text
  -h, --help[=true|false]   help for promotion
```


## wink extranet promotion create

Create a new promotion with discount/premium rules and qualification criteria

```text
wink extranet promotion create [flags]
```

```text
Create a new promotion with discount/premium rules and qualification criteria. Returns HTTP 201 with the created promotion.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/promotion
```

Examples:

```text
  wink extranet promotion create --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
  -h, --help[=true|false]      help for create
      --name text              field name of the body: text (required)
      --pricing-type text      field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR (required)
      --type text              field type of the body: text; one of PREMIUM, DISCOUNT (required)
```


## wink extranet promotion list

Retrieve all promotions and premiums configured for a property

```text
wink extranet promotion list [flags]
```

```text
Retrieve all promotions and premiums configured for a property. Returns an array of promotion objects with their full configurations.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/promotion/list
```

Examples:

```text
  wink extranet promotion list
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list
```


## wink extranet promotion remove-rate-modifier

Permanently remove a promotion from the property

```text
wink extranet promotion remove-rate-modifier <rate-modifier> [flags]
```

```text
Permanently remove a promotion from the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/promotion/{rateModifierIdentifier}
```

Examples:

```text
  wink extranet promotion remove-rate-modifier <rate-modifier>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-rate-modifier
```


## wink extranet promotion show

Retrieve a specific promotion by its identifier for the given property

```text
wink extranet promotion show <rate-modifier> [flags]
```

```text
Retrieve a specific promotion by its identifier for the given property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/promotion/{rateModifierIdentifier}
```

Examples:

```text
  wink extranet promotion show <rate-modifier>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show
```


## wink extranet promotion update

Modify an existing promotion's name, rules, and qualification criteria

```text
wink extranet promotion update <rate-modifier> [flags]
```

```text
Modify an existing promotion's name, rules, and qualification criteria.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/promotion/{rateModifierIdentifier}
```

Examples:

```text
  wink extranet promotion update <rate-modifier> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
  -h, --help[=true|false]      help for update
      --name text              field name of the body: text (required)
      --pricing-type text      field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR (required)
      --type text              field type of the body: text; one of PREMIUM, DISCOUNT (required)
```
