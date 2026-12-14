<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink extranet registration

Registration operations

```text
wink extranet registration [command]
```

Options:

```text
  -h, --help[=true|false]   help for registration
```


## wink extranet registration register-property

Onboards a new property from an existing Google-sourced lead using the minimum required dataset

```text
wink extranet registration register-property [flags]
```

```text
Onboards a new property from an existing Google-sourced lead using the minimum required dataset. The lead must have been created via the lead registration endpoint. Attributes the property to the authenticated user and managing entity, capturing the caller's IP for audit purposes.

POST /api/property
```

Examples:

```text
  wink extranet registration register-property --lead-id <lead-id> --data @body.json
```

Options:

```text
      --account-email text                     field accountEmail of the body: text (required)
      --account-phone-number text              field accountPhoneNumber of the body: text (required)
      --approve-rating[=true|false]            field approveRating of the body: true or false
      --currency-code text                     field currencyCode of the body: text (required)
      --data string                            the JSON request body: @file, - for standard input, or the JSON itself
      --dry-run[=true|false]                   show the request that would be sent, and send nothing
  -h, --help[=true|false]                      help for register-property
      --lead-id text                           query parameter leadId: text (required)
      --legal-name text                        field legalName of the body: text
      --local-name text                        field localName of the body: text
      --marketing-optin-allowed[=true|false]   field marketingOptinAllowed of the body: true or false
      --name text                              field name of the body: text (required)
      --website text                           field website of the body: text
```
