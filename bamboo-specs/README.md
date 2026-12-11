# Bamboo Specs

[bamboo.yml](bamboo.yml) defines everything the CLI runs on Bamboo.

| Plan | Trigger | What it does | Deployment |
|---|---|---|---|
| `WS-CLI` | every night at 02:00, or by hand | three jobs: **Checks** (`make ci`, `make snapshot`); **Smoke**, the smoke suite against staging (`make e2e`), where a failure opens or updates the issue labelled `e2e-failure`; **Agent**, where Claude Code does three jobs with the CLI and skills against staging (`make e2e-agent`): a failed job (exit 1) opens or updates the issue labelled `agent-e2e-failure`, a run that could not happen (exit 2) only fails the build | none |
| `WP-CLI` | a `vX.Y.Z` tag | verifies the tag, `make ci`, release archives, SBOMs, a signed `checksums.txt`, then the smoke suite against staging with the built binary | **CLI**: attaches them to the GitHub release, pushes and signs `ghcr.io/wink-travel/cli`, then updates and checks the [Homebrew tap](https://github.com/wink-travel/homebrew-tap) |

## Enabling the specs (once, Bamboo admin)

1. **Agent.** Check that the build agent has `git`, `go` (any recent version: `GOTOOLCHAIN=auto` fetches the one the repository asks for), `git-cliff`, `gh`, `syft` and `cosign` (version 3; `brew install syft cosign`, once), and for the release also Docker with buildx and Homebrew. Without `syft` the nightly **Checks** job fails; without `git-cliff` it skips the release tests.
2. **Linked repository.** Create one named `cli` for `wink-travel/cli`, branch `master`.
3. **Validate** `bamboo.yml` in the UI (Specs, pick the repository, paste, Validate). Do this before the first merge: it cannot be checked from the repository.
4. **Access.** Enable Repository Stored Specs and give the repository access to the **WS** and **WP** projects only, plus the **CLI** deployment project if Bamboo asks. Do not pick "All projects": `master` needs no approval to merge, so a spec could reach any project.
5. Keep **branch-level Specs off**.
6. **Scanning** is automatic (Bamboo 13): a merge that changes this directory is picked up without a manual scan. Read the diff of such a merge first, as it changes what runs on the server.

## Variables

Every variable is a Bamboo **global** variable. **A secret's name must contain `secret` or `password`**: Bamboo hides only those, and shows any other variable in plain text with the build results. A new value is picked up by the next build; a deployment of an earlier build may still use the values that build recorded.

| Variable | Used by |
|---|---|
| `CLI_RELEASE_SECRET` | the **CLI** deployment, to upload the release files |
| `COSIGN_PRIVATE_SECRET`, `COSIGN_PASSWORD` | `WP-CLI` and the deployment, to sign |
| `GHCR_SECRET` | the deployment, to push the image |
| `HOMEBREW_TAP_SECRET` | the deployment, to publish the Homebrew formula |
| `E2E_STAGING_CLIENT_ID`, `E2E_STAGING_CLIENT_SECRET` | the **Smoke** and **Agent** jobs of `WS-CLI`, and `WP-CLI` |
| `CLAUDE_CODE_OAUTH_SECRET` | the **Agent** job, optional |
| `GITHUB_PRIVATE_ACCESS_KEY_SECRET` | the **Smoke** and **Agent** jobs, to write issues. Shared with other repositories |

## The release token (before the first release)

`CLI_RELEASE_SECRET`:

- A fine-grained token with `contents: write` on `wink-travel/cli` only.
- Owned by an account that is **not an organization admin**, so the token cannot create `v*` tags and start a production build by itself.

## The signing key and the image token (before the first release)

- `COSIGN_PRIVATE_SECRET`: the whole text of the cosign private key (`cosign.key`, an encrypted key), and `COSIGN_PASSWORD`: its password. The plan signs `checksums.txt` with them and the deployment signs the image. They are read from the environment and never written to disk. A Bamboo variable is one line, so paste the key as it is: the specs put its line breaks back. The public key is [`cosign.pub`](../cosign.pub) in the repository root.
- `GHCR_SECRET`: a **classic** personal access token with only `write:packages` (fine-grained tokens cannot write to ghcr.io), made by an account that can write packages in `wink-travel`, and authorized for SSO if the organization uses it. It is separate from `GITHUB_PRIVATE_ACCESS_KEY_SECRET`, which stays limited to issues.

To rotate the key: `COSIGN_PASSWORD=… cosign generate-key-pair`, replace `cosign.pub` in a pull request, update both variables, and tell users the new key in the release notes. Releases signed with the old key keep verifying against the old public key in their tag.

## The Homebrew tap (before the next release)

`HOMEBREW_TAP_SECRET`: a fine-grained token with `contents: write` and `pull requests: write` on `wink-travel/homebrew-tap` **only**.

The production build makes `Formula/wink-cli.rb` from the release's checksums. The deployment commits it to a branch of the tap, opens a pull request and squash-merges it (the organization's rules allow nothing more direct), then installs it on the agent, runs `brew test` and `brew audit`, and removes it again. It never replaces a newer formula with an older one. Don't edit the formula by hand: the next release overwrites it.

## The release smoke test (before the first release)

It uses `E2E_STAGING_CLIENT_ID` and `E2E_STAGING_CLIENT_SECRET`, the same staging client as the nightly e2e. The plan runs [`scripts/smoke-release.sh`](../scripts/smoke-release.sh) on the binary inside the archive it just built. If it fails, the build fails and the deployment publishes nothing.

## The nightly e2e (before the first run)

Never put these in a file: the repository is public.

- `E2E_STAGING_CLIENT_ID` and `E2E_STAGING_CLIENT_SECRET`: a machine client made on **staging** (My Account → Applications) by the same review account that `monorepo-typescript` uses (`E2E_STAGING_EMAIL`; its password cannot be reused, as wink has no password login). The suite acts on staging's "B TEST", the e2e property of that repository (`E2E_MANAGING_ENTITY_ID`); set `WINK_E2E_ACCOUNT` to change it.

The issue is written with the existing Bamboo **global** variable `GITHUB_PRIVATE_ACCESS_KEY_SECRET`; nothing to add for it. It must be able to write issues on `wink-travel/cli`.

The suite is `scripts/e2e-smoke.sh`. It runs against the build of `master`, and it creates and then deletes one disabled webhook. A webhook that survives (the report says so) can be deleted with `wink webhooks delete <id>`.

## The nightly agent e2e (before the first run)

The **Agent** job uses the same variables as the **Smoke** job. Both run only for commits on `master`: a run by hand of any other commit says `SKIPPED` and passes.

- The build agent needs `claude` installed and logged in with a subscription (`claude login`, once, as the user that runs the agent). Set **no** API key variable on the plan: the script drops `ANTHROPIC_API_KEY` so a run is never billed.
- `claude` must be on the PATH of the agent user (the native install puts it in `~/.local/bin`), and `claude auth status` must work as that user (or the variable `CLAUDE_CODE_OAUTH_SECRET`, from `claude setup-token`, must be set, which the plan passes on to the run as `CLAUDE_CODE_OAUTH_TOKEN`), including keychain access when the agent runs under launchd.
- The suite is `scripts/e2e-agent.sh`. Exit 1 means a task failed and opens the issue; exit 2 means it could not run (login expired, staging down) and only fails the build. Renew the login when exit 2 repeats.
- The report and the transcripts are kept as artifacts of the build, not shared: transcripts show what staging answered.

## Security rules

- This repository is public: no secret ever goes in these files.
- Read secrets from the environment (`$bamboo_NAME`). An inline `${bamboo.NAME}` is printed in the build log.
- We don't use plan branches, and the specs never create one by themselves. To build a commit that is not on `master`, push its branch and run `WS-CLI` manually with the commit as a custom revision. Read the whole diff first, and never build code from a fork: the agent is shared with other projects.
- `go test ./internal/ci/` enforces the first points.

## When something fails

- **Deployment says there is no GitHub release:** `release.bash` stopped before creating it. Create it, then run the same Bamboo release again.
- **The release smoke test failed:** the GitHub release exists but has no files. If staging was down, open the failed `WP-CLI` build result and rebuild it once staging is back (not "Run plan", which builds the head of `master` and not the tag). If the binary is at fault, fix it and release a new patch version.
- **Upload stopped halfway:** run the same Bamboo release again. Identical assets are skipped.
- **"already on release with different content":** the plan was rebuilt after a partial upload. Redeploy the original Bamboo release, or release a new patch version.
- **Publishing or checking the Homebrew formula failed:** the release and the image are already out. Fix the cause (an expired token, a pull request the tap refuses) and run the same Bamboo release again: what is already published is left alone.
- **A bad release:** fix forward with a new patch version.
