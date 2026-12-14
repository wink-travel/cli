<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet promotion-bundle

Promotion bundle operations

```text
wink extranet promotion-bundle [command]
```

Options:

```text
  -h, --help[=true|false]   help for promotion-bundle
```


## wink extranet promotion-bundle create-rate-modifier-bundle

Create a new bundle of promotions

```text
wink extranet promotion-bundle create-rate-modifier-bundle [flags]
```

```text
Create a new bundle of promotions. Returns HTTP 201 with the created bundle.

POST /api/managing-entity/{managingEntityIdentifier}/extranet/promotion-bundle
```

Examples:

```text
  wink extranet promotion-bundle create-rate-modifier-bundle --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
  -h, --help[=true|false]      help for create-rate-modifier-bundle
      --name text              field name of the body: text (required)
      --pricing-type text      field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR
      --type text              field type of the body: text; one of PREMIUM, DISCOUNT
```


## wink extranet promotion-bundle list-rate-modifier-bundles

Retrieve all promotion bundles configured for a property

```text
wink extranet promotion-bundle list-rate-modifier-bundles [flags]
```

```text
Retrieve all promotion bundles configured for a property.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/promotion-bundle/list
```

Examples:

```text
  wink extranet promotion-bundle list-rate-modifier-bundles
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for list-rate-modifier-bundles
```


## wink extranet promotion-bundle remove-rate-modifier-bundle

Permanently remove a promotion bundle from the property

```text
wink extranet promotion-bundle remove-rate-modifier-bundle <rate-modifier-bundle> [flags]
```

```text
Permanently remove a promotion bundle from the property.

DELETE /api/managing-entity/{managingEntityIdentifier}/extranet/promotion-bundle/{rateModifierBundleIdentifier}
```

Examples:

```text
  wink extranet promotion-bundle remove-rate-modifier-bundle <rate-modifier-bundle>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for remove-rate-modifier-bundle
```


## wink extranet promotion-bundle show-rate-modifier-bundle

Retrieve a specific promotion bundle by its identifier

```text
wink extranet promotion-bundle show-rate-modifier-bundle <rate-modifier-bundle> [flags]
```

```text
Retrieve a specific promotion bundle by its identifier.

GET /api/managing-entity/{managingEntityIdentifier}/extranet/promotion-bundle/{rateModifierBundleIdentifier}
```

Examples:

```text
  wink extranet promotion-bundle show-rate-modifier-bundle <rate-modifier-bundle>
```

Options:

```text
      --dry-run[=true|false]   show the request that would be sent, and send nothing
  -h, --help[=true|false]      help for show-rate-modifier-bundle
```


## wink extranet promotion-bundle update-rate-modifier-bundle

Modify an existing promotion bundle's name, promotions, and override rules

```text
wink extranet promotion-bundle update-rate-modifier-bundle <rate-modifier-bundle> [flags]
```

```text
Modify an existing promotion bundle's name, promotions, and override rules.

PUT /api/managing-entity/{managingEntityIdentifier}/extranet/promotion-bundle/{rateModifierBundleIdentifier}
```

Examples:

```text
  wink extranet promotion-bundle update-rate-modifier-bundle <rate-modifier-bundle> --data @body.json
```

Options:

```text
      --data string            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]   show the request that would be sent, and send nothing
      --enabled[=true|false]   field enabled of the body: true or false (required)
  -h, --help[=true|false]      help for update-rate-modifier-bundle
      --name text              field name of the body: text (required)
      --pricing-type text      field pricingType of the body: text; one of PER_STAY, PER_DAY, PER_NIGHT, PER_USE, PER_HOUR, PER_PERSON, PER_PERSON_PER_NIGHT, PER_PERSON_PER_HOUR, PER_ADULT, PER_ADULT_PER_NIGHT, PER_ADULT_PER_HOUR, PER_CHILD, PER_CHILD_PER_NIGHT, PER_CHILD_PER_HOUR
      --type text              field type of the body: text; one of PREMIUM, DISCOUNT
```
