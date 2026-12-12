# wink changelog

## [0.2.0] - 2026-12-12

### Bug fixes

- *(ci)* Put the line breaks back into the signing key (#83) (acfcd01)
- *(ci)* Read secrets under names that Bamboo hides (#84) (d232649)
- *(ci)* Log Docker in without the macOS keychain (#85) (70cc928)
- *(ci)* Build the release image with a builder of its own (#86) (6d11efc)
- Show nested body shapes in wink schema and accept either country list (#92) (#93) (3088586)
- *(accounts)* Ignore WINK_ACCOUNT when the account is given as an argument (#41) (#96) (c19c6dd)
- *(accounts)* Check WINK_ACCOUNT only where the account is used (#97) (#99) (5585aed)

### Documentation

- Describe how to install the first release (#87) (caf71d9)

### Features

- Install wink with Homebrew (#88) (f80e8c8)

### Other changes

- Read the GitHub token from GITHUB_PRIVATE_ACCESS_KEY_SECRET (#89) (948e02e)
- Two bamboo plans in the project CLI instead of four (#90) (1d0702f)
- Release by promoting a build to production (#91) (00af507)

## [0.1.0] - 2026-12-10

### Bug fixes

- Four small bugs: rate limit exit, login output check, profile advice, gateway warning (#37, #39, #40, #45) (#60) (6e611a2)
- *(ci)* Silence gosec findings in the machine client tests (#63) (4311bc6)
- *(e2e)* Keep one failure issue even when the label does not stick (#67) (f0f0321)
- *(ci)* Accept a CLAUDE_CODE_OAUTH_TOKEN login in the agent e2e (#29) (#77) (54aceeb)
- *(skills)* Document the entity body of webhooks create (#29) (#79) (c9c16c9)

### Documentation

- Add README describing the planned wink CLI (620358a)
- Link the README to the v1 epic (09ff26d)
- Use the wink-cli Homebrew formula name in the README (55b53d9)
- Mark the repository as work in progress (b5ae403)
- Describe custom revision builds instead of plan branches (#70) (04ba5fc)
- Specs are scanned automatically since Bamboo 13 (#72) (9862477)
- Say what works today in the README (#81) (8ceb85b)

### Features

- Scaffold the wink CLI with bamboo pipelines and releases (#30) (0cf37eb)
- Add output formats and the exit-code contract (#31) (7cadbd8)
- Add config, named profiles and environment presets (#32) (6233857)
- Add the platform HTTP client (#33) (6157bf7)
- Add secure credential storage (#34) (879aceb)
- Add wink auth login (#35) (afbdeab)
- Refresh logins transparently and safely across processes (#36) (119b096)
- Add wink account commands (#38) (6a61df6)
- Add wink api (#44) (ec4585a)
- Vendor the published API specs (#47) (d970c8c)
- Add wink auth status, token and logout (#48) (671550a)
- Generate a command for every operation (#49) (5a5ca4e)
- Take query parameters as options and a body with --data (#54) (b87c25a)
- Add --dry-run and ask before destructive commands (#17) (#56) (0e04e2c)
- Add --paginate, --if-match and default columns (#14) (#57) (915c56f)
- Body field options and a check of the body (#14) (#58) (bdc94e2)
- Upload files with --file and wink api --form (#14) (#59) (336a0e7)
- Add wink commands and wink schema, a machine-readable command catalog (#16) (#61) (6b65a3f)
- *(auth)* Machine clients and WINK_TOKEN for non-interactive auth (#9) (#62) (6e566a7)
- *(release)* SBOMs, signed checksums and a signed container image (#20) (#71) (9ef3ba6)
- *(skills)* Wink-cli agent skill and wink skills command (#73) (2439875)
- *(skills)* Add the six domain skills (#29) (#74) (5ee0ab1)
- *(skills)* Add deterministic trigger evals (#29) (#75) (e0a158f)
- *(skills)* Nightly agent e2e on the Claude subscription (#29) (#76) (389e361)

### Other changes

- Add CODEOWNERS (a6dd510)
- Drop single-owner CODEOWNERS rule for .github (05f20c8)
- Bump github.com/godbus/dbus/v5 from 5.2.2 to 5.2.4 (#50) (93c6d21)
- Bump github.com/spf13/pflag from 1.0.9 to 1.1.0 (#52) (6abc11d)
- Bump golang.org/x/term from 0.45.0 to 0.48.0 (#51) (7540cb2)
- Bump github.com/gofrs/flock from 0.13.0 to 0.13.2 (#53) (835c091)
- Remove the committed e2e report and ignore it (#65) (7244b35)
- Take the renamed operationIds of the platform (#55) (38e5b40)
- Smoke-test the release binary against staging before publishing (#80) (bf6659f)

### Tests

- Coverage gate, fixture replay, fuzz tests and nightly staging e2e (#24) (#64) (dcf622b)

