# Check WINK_ACCOUNT only where the account is used (#97)

## Intent

A command that does not use an account ignores `WINK_ACCOUNT`. Today a blank value makes
`account list`, the `auth` commands, `version`, `commands` and `api` without `{account}` exit 2.

## Goals

- Commands that do not use an account run whatever `WINK_ACCOUNT` holds.
- Commands that use it refuse an unusable value with the same message and exit code 2.
- A new command is correct without being marked.

## Non-goals

- `--account` is unchanged: a blank or unusable flag is still refused when settings are resolved.
- No change to which values are unusable, or to how other variables are checked.

## Anti-goal

A bad `WINK_ACCOUNT` must never fall back to the profile's account.

## Approaches

- **Mark more commands** as not reading the account (the #96 mechanism). Small, but every new
  command has to remember, and `api` needs a special case that depends on its path.
- **Check at use** (chosen). Correct by default, and removes the marks.

## Design

- `config.Resolve` no longer fails on an unusable `WINK_ACCOUNT`. It returns `Settings` with an
  empty `Account` and the usage error in a new field, `AccountErr`.
- `session.accountID` returns `AccountErr` before anything else. `account current` returns it before
  its "No account selected" answer.
- An account given as an argument (`account get`) replaces both the value and the error.
- Delete `accountAnnotation`, its values, `accountGiven` and `Inputs.AccountGiven`.
  `statusRun.ownSettings` still ignores `WINK_ACCOUNT`: a usable value would otherwise replace the
  account of every profile.
- "select" warns that commands will fail for any unusable value, not only a blank one.

## One visible difference

The account is now checked later, so a command that uses it and has a second problem (a bad host
variable, a bad body) may report that one first. Nothing is sent either way.

## Tests

Written first:

- Each command listed in the issue succeeds, or fails only for its own reasons, with a blank value.
- Commands that use the account still exit 2 with `WINK_ACCOUNT: the account is blank`, including
  `account current` and a dry run of an `{account}` path, and send nothing.
- With a profile account set and a blank variable, the profile's account is not used.
- The existing #96 tests keep passing.
