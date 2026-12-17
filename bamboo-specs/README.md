# Bamboo Specs

[bamboo.yml](bamboo.yml) defines everything the CLI runs on Bamboo.

| Plan | Trigger | What it does | Deployment |
|---|---|---|---|
| `CLI-CLIE` | every night at 02:00, or by hand | three jobs: **Checks** (`make ci`, `make snapshot`); **Smoke**, the smoke suite against staging (`make e2e`), where a failure opens or updates the issue labelled `e2e-failure`; **Agent**, where Claude Code does three jobs with the CLI and skills against staging (`make e2e-agent`): a failed job (exit 1) opens or updates the issue labelled `agent-e2e-failure`, a run that could not happen (exit 2) only fails the build | none |
| `CLI-CLIS` | every day at 03:00, or by hand | `make specs` and `make generate`, then opens or updates the one pull request `chore: update API specs to <version>` (branch `specs/refresh`, description: what changed), or closes it when `master` has caught up. Never merges | none |
| `CLI-CLI` | every `master` commit (polling) | verifies the commit is on `master`, works out the next version and its notes, `make ci`, release archives and SBOMs, then the smoke suite against staging with the built binary. Publishes nothing | **CLI**, started by hand: releases that build (below) |

## Releasing

Open the `CLI-CLI` build you want (its Bamboo release is named `<version>-<build number>`) and deploy it to **Production**. The deployment then, in order:

1. tags the commit `vX.Y.Z` and creates a draft GitHub release with the notes,
2. signs `checksums.txt`, uploads the files and publishes the release,
3. pushes and signs `ghcr.io/wink-travel/cli`, then updates and checks the [Homebrew tap](https://github.com/wink-travel/homebrew-tap),
4. opens the `release/X.Y.Z` pull request that adds the notes to `CHANGELOG.md`. Merge it, keeping `[no ci]` in the squash commit title.

The version comes from the conventional commits since the latest release (`cliff.toml`). A build is refused when a newer release exists, when something was released after it was built, or when there is nothing to list.

## Enabling the specs (once, Bamboo admin)

1. **Agent.** Check that the build agent has `git`, `go` (any recent version: `GOTOOLCHAIN=auto` fetches the one the repository asks for), `git-cliff`, `gh`, `syft` and `cosign` (version 3; `brew install syft cosign`, once), and for the release also Docker with buildx and Homebrew. Without `syft` the nightly **Checks** job fails; without `git-cliff` it skips the release tests.
2. **Linked repository.** Create one named `cli` for `wink-travel/cli`, branch `master`.
3. **Validate** `bamboo.yml` in the UI (Specs, pick the repository, paste, Validate). Do this before the first merge: it cannot be checked from the repository.
4. **Access.** Enable Repository Stored Specs and give the repository access to the **CLI** project only, plus the **CLI** deployment project if Bamboo asks. Do not pick "All projects": `master` needs no approval to merge, so a spec could reach any project.
5. Keep **branch-level Specs off**.
6. **Scanning** is automatic (Bamboo 13): a merge that changes this directory is picked up without a manual scan. Read the diff of such a merge first, as it changes what runs on the server.

## Variables

Every variable is a Bamboo **global** variable. **A secret's name must contain `secret` or `password`**: Bamboo hides only those, and shows any other variable in plain text with the build results. A new value is picked up by the next build; a deployment of an earlier build may still use the values that build recorded.

| Variable | Used by |
|---|---|
| `CLI_RELEASE_SECRET` | the **CLI** deployment, to tag, publish the release and open the changelog pull request |
| `COSIGN_PRIVATE_SECRET`, `COSIGN_PASSWORD` | the deployment, to sign |
| `GHCR_SECRET` | the deployment, to push the image |
| `HOMEBREW_TAP_SECRET` | the deployment, to publish the Homebrew formula |
| `E2E_STAGING_CLIENT_ID`, `E2E_STAGING_CLIENT_SECRET` | the **Smoke** and **Agent** jobs of `CLI-CLIE`, and `CLI-CLI` |
| `CLAUDE_CODE_OAUTH_SECRET` | the **Agent** job, optional |
| `CLI_SPECS_SECRET` | the **Refresh** job of `CLI-CLIS`, to open the specs pull request from the bot's fork |
| `GITHUB_PRIVATE_ACCESS_KEY_SECRET` | the **Smoke** and **Agent** jobs, to write issues. Shared with other repositories |

## The specs refresh (before the first run of `CLI-CLIS`)

`master` takes pull requests without approval, so a token with write access to this repository could merge them, and could replace the files of a release. The refresh therefore uses a **bot account that has no rights on `wink-travel/cli`**. It commits to its own fork and opens the pull request from there, like any outside contributor; the script refuses a token whose account can push to `wink-travel/cli`.

One-time setup, by an administrator:

1. Create a GitHub account for the bot (a machine user), and let it **fork** `wink-travel/cli` (the fork keeps the name `cli`).
2. Create a **classic** token for it with the scope `public_repo` (a fine-grained token cannot open a pull request in a repository its owner does not belong to), and save it as the global variable `CLI_SPECS_SECRET`. Whoever creates the account also renews the token before it expires.
3. Check that the organization lets outside accounts open pull requests (no "restrict to collaborators").
4. Run `CLI-CLIS` by hand once the platform has published a change. **Not yet proven with the real account:** that the commits come out signed (the pull request shows "Verified"), that a request of about 6 MB is accepted, and that the organization accepts the pull request.

The plan runs only reviewed code from `master`: Bamboo may show the variable to every step of the plan, so `internal/ci` tests keep the plan free of anything else. The script sends only `specs/`, `internal/cmd/generated/` and `docs/mcp-migration.md`, and stops when any other file changed. The pull request description ends in a hidden fingerprint of the files, so a second run with the same content does nothing. If a run stops halfway it leaves `specs/refresh-tmp` in the fork; the next run replaces it.

## The release token (before the first release)

`CLI_RELEASE_SECRET`:

- A fine-grained token with `contents: write` and `pull requests: write` on `wink-travel/cli` only. Without the second, a release is published but the deployment fails at the changelog pull request.
- Owned by an **organization owner**: only owners may create release tags (the "Protect release tags" ruleset). Anyone who can read the variable can therefore create one, so read what a merge or a manual build runs.

## The signing key and the image token (before the first release)

- `COSIGN_PRIVATE_SECRET`: the whole text of the cosign private key (`cosign.key`, an encrypted key), and `COSIGN_PASSWORD`: its password. The deployment signs `checksums.txt` and the image with them, so only released files carry a signature. They are read from the environment and never written to disk. A Bamboo variable is one line, so paste the key as it is: the specs put its line breaks back. The public key is [`cosign.pub`](../cosign.pub) in the repository root.
- `GHCR_SECRET`: a **classic** personal access token with only `write:packages` (fine-grained tokens cannot write to ghcr.io), made by an account that can write packages in `wink-travel`, and authorized for SSO if the organization uses it. It is separate from `GITHUB_PRIVATE_ACCESS_KEY_SECRET`, which stays limited to issues.

To rotate the key: `COSIGN_PASSWORD=… cosign generate-key-pair`, replace `cosign.pub` in a pull request, update both variables, and tell users the new key in the release notes. Releases signed with the old key keep verifying against the old public key in their tag.

## The Homebrew tap (before the next release)

`HOMEBREW_TAP_SECRET`: a fine-grained token with `contents: write` and `pull requests: write` on `wink-travel/homebrew-tap` **only**.

The production build makes `Formula/wink-cli.rb` from its checksums. The deployment commits it to a branch of the tap, opens a pull request and squash-merges it (the organization's rules allow nothing more direct), then installs it on the agent, runs `brew test` and `brew audit`, and removes it again. It never replaces a newer formula with an older one. Don't edit the formula by hand: the next release overwrites it.

## The release smoke test (before the first release)

It uses `E2E_STAGING_CLIENT_ID` and `E2E_STAGING_CLIENT_SECRET`, the same staging client as the nightly e2e. The plan runs [`scripts/smoke-release.sh`](../scripts/smoke-release.sh) on the binary inside the archive it just built. If it fails, the build fails and cannot be deployed.

## The nightly e2e (before the first run)

Never put these in a file: the repository is public.

- `E2E_STAGING_CLIENT_ID` and `E2E_STAGING_CLIENT_SECRET`: a machine client made on **staging** (My Account → Applications) by the same review account that `monorepo-typescript` uses (`E2E_STAGING_EMAIL`; its password cannot be reused, as wink has no password login). The suite acts on staging's "B TEST", the e2e property of that repository (`E2E_MANAGING_ENTITY_ID`); set `WINK_E2E_ACCOUNT` to change it.
- `WINK_E2E_RATE_PROVIDER` (optional Bamboo variable, passed on by the nightly smoke task; the release smoke test always uses the default): the account of the `channel-manager` step. Those endpoints take only a rate provider (a channel-manager, PMS or CRS account) and answer 403 to a property such as B TEST, since monorepo-java#2009 applied the class-level type guard to every method. It defaults to staging's "Wink CLI E2E Rate Provider", a CHANNEL_MANAGER account owned by the same review account, so nothing needs setting unless that account is replaced.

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
- We don't use plan branches, and the specs never create one by themselves. To build a commit that is not on `master`, push its branch and run `CLI-CLIE` manually with the commit as a custom revision. Read the whole diff first, and never build code from a fork: the agent is shared with other projects.
- `go test ./internal/ci/` enforces the first points.

## When something fails

Deploying the same Bamboo release again is safe: what is already there is left alone. The scripts are frozen in the build, so what a redeploy cannot fix is fixed forward: merge the fix and promote the next version.

- **The build failed:** nothing is published. If staging was down for the smoke test, rebuild it once staging is back.
- **"is newer than", "was released since this build was made", "is already on":** deploy a newer build. If there is none (it was built before the last promotion), run `CLI-CLI` by hand: it builds `master` again with the next version.
- **"has nothing to release":** the commits since the latest release are all left out of the notes (`[no ci]`, or titles that are not conventional).
- **Upload stopped halfway:** run the same Bamboo release again. The GitHub release stays a draft until every file is there.
- **"could not verify the signature":** read the `cosign` error above it. After a network or login error, run the same Bamboo release again. If the image really has no signature, a run stopped between pushing and signing it, or someone else pushed it: check which, delete that version of the package on GitHub, and run the release again.
- **"cannot tell whether … is published":** the registry did not answer. Run the same Bamboo release again.
- **Publishing or checking the Homebrew formula failed:** the release and the image are already out. Fix the cause (a missing token permission, a pull request the tap refuses) and run the same Bamboo release again.
- **A token expired or was regenerated:** redeploying an old release can keep using the old value of a changed variable. Editing a token's permissions keeps its value, so that is not affected. For a new value, put it in a variable with a new name, change the name in `bamboo.yml` through a pull request, and run the same Bamboo release again.
- **A release was fixed forward before it was published:** its tag and draft stay, and the next release's notes list only what came after it. Copy the draft's notes into the new GitHub release and its changelog pull request, then delete the draft.
- **Two changelog pull requests are open:** merge the older one first, then resolve the conflict in the newer one. If a release's pull request was never opened and a newer release exists, add its notes to `CHANGELOG.md` by hand.
- **A bad release:** fix forward with a new patch version.
- **`CLI-CLIS` fails at "has write access":** the token belongs to an account that can push to `wink-travel/cli`. Use the bot account, never a maintainer's.
- **`CLI-CLIS` fails at "changed, and it is not a spec or generated code":** `make specs` or `make generate` wrote a file the script does not send. Fix the tool or add the path to the script through a pull request.
- **The specs pull request is stale or wrong:** close it. The next run opens a new one.
