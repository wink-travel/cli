<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink auth

Sign in, check who you are, and sign out

```text
wink auth [command]
```

Options:

```text
  -h, --help[=true|false]   help for auth
```


## wink auth login

Log in with a code approved in a browser, or as a machine client

```text
wink auth login [flags]
```

```text
Log in with a code approved in a browser, or, for CI and unattended agents, as a machine client.

A machine client is made under My Account -> Applications, where its scopes are chosen. Its tokens last
8 hours and are replaced by wink when they end. They act as the user who made the application: every call
is limited to the accounts that user manages.

The secret is read from standard input, never from a flag, so that it stays out of shell history and
process lists:

  wink auth login --client-credentials --client-id ID --client-secret-stdin < secret.txt

Without a login, WINK_CLIENT_ID and WINK_CLIENT_SECRET do the same for each command, and WINK_TOKEN uses a
bearer token as it is given. Of the three, WINK_TOKEN comes first, then the client of the environment, then
the stored login.
```

Options:

```text
      --allow-custom-hosts[=true|false]    send a Wink login to hosts that are not Wink's own
      --client-credentials[=true|false]    log in as a machine client instead of in a browser
      --client-id string                   id of the machine client (default $WINK_CLIENT_ID)
      --client-secret-stdin[=true|false]   read the client secret from standard input (default $WINK_CLIENT_SECRET)
  -h, --help[=true|false]                  help for login
      --insecure-storage[=true|false]      keep the login in an unencrypted file
      --no-browser[=true|false]            do not open a browser
      --scopes strings                     permissions to ask for, comma separated (default all)
```


## wink auth logout

Sign out and delete the stored login

```text
wink auth logout [flags]
```

Options:

```text
      --all[=true|false]    sign out of every profile
  -h, --help[=true|false]   help for logout
```


## wink auth status

Show who is signed in, and check that the login works

```text
wink auth status [flags]
```

Options:

```text
      --all[=true|false]    show every profile
  -h, --help[=true|false]   help for status
```


## wink auth token

Print the access token, for another tool to use

```text
wink auth token [flags]
```

Options:

```text
      --force[=true|false]   print even to a terminal
  -h, --help[=true|false]    help for token
```
