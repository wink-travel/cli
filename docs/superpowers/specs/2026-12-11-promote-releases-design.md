# Releasing by promoting a build

## Why

A release should be one action in Bamboo, and the tag and release notes should come with it. Today an owner runs
`./release.bash` on their own machine; it merges a changelog PR, pushes the tag and creates the GitHub release,
and the tag starts `CLI-CLI`, whose deployment publishes by itself.

## Goals, non-goals, anti-goals

- Goal: deploying a build to Production creates the tag, the GitHub release with notes, publishes the files, the
  image and the Homebrew formula, and opens the changelog pull request.
- Goal: same shape as `supplier-gateway` and `wink-elements`.
- Non-goals: a staging environment, release candidates, plan branches, changing the nightly plan.
- Anti-goals: anything public before someone deploys to Production; a signature on a build that was never released.

## Approaches

- **A. Promote a build (chosen).** Every master commit is built; a person deploys one to Production. You ship what
  was built and can look at it first. Every merge now runs a release build.
- **B. One release button.** A manual plan run makes the tag, builds and deploys. Smaller, but nothing can be
  looked at before it ships.

## The build (`CLI-CLI`)

- Triggered by polling `master` (180 s) instead of the tag.
- Before anything from the checkout runs: fail unless HEAD is on `master` (fixed URL), with full history and tags.
- Version: `git-cliff --bumped-version` with `cliff.toml`. A commit that is already tagged keeps its tag. If
  git-cliff does not bump, use the next patch number so that the build still succeeds.
- `make ci`, then a local tag that is never pushed, then `goreleaser release --clean --skip=publish,sign`, the
  staging smoke test and the formula, as today.
- The artifact gains `COMMIT`, `PREVIOUS` (the latest release tag the version was worked out from), `NOTES.md`
  (the git-cliff section for this version, empty when there is nothing to list), `cosign.pub` and
  `record-release.sh`. It has no signature.
- The Bamboo release is named `<version>-<build number>`, so you can tell what you are promoting.

## Production (deployment "CLI")

Started by hand only: the `build-success` trigger goes. Still no checkout. In order:

1. **Record** (`record-release.sh`, token `CLI_RELEASE_SECRET`): create tag `vX.Y.Z` on `COMMIT` and a **draft**
   GitHub release with `NOTES.md`. It refuses, before changing anything, when
   - a newer release tag exists (an older build: deploy a newer one),
   - the tag exists on another commit,
   - the tag does not exist and the latest release tag is no longer `PREVIOUS`, or
   - `NOTES.md` is empty.
   A tag already on `COMMIT` means an earlier run got this far; it creates only what is missing.
2. **Sign** `checksums.txt` with the cosign key and verify it against `cosign.pub`. If the release already has the
   bundle, download and verify that one instead, because a second signature would differ.
3. Upload the files, then publish the release as latest, so nobody sees a release without files.
4. Push and sign the image, publish the formula and check it, as today. One change: an image that is already
   pushed but has no signature of the key fails the deployment (delete that package version, deploy again). It is
   never signed after the fact, because whoever can write to the registry could have put it there.
5. **Changelog PR**, last: branch `release/X.Y.Z` with `NOTES.md` added to `CHANGELOG.md`, committed through the
   GitHub API (as the formula is), titled `build: :bookmark: release version X.Y.Z [no ci]`. You merge it. An
   existing branch or PR is left as it is.

Deploying the same release again after a failure is safe. A failure that redeploying cannot fix (the scripts are
frozen in the build) is fixed forward: merge the fix and promote the next version.

## What goes

`release.bash`, its tests, and the build's checks that a tag is on master and has a changelog entry. If recording
fails, the fix is to deploy again; there is no second way to release. README, CONTRIBUTING and
`bamboo-specs/README.md` are updated.

## Constraints

- Release tags may only be created by organisation admins. `CLI_RELEASE_SECRET` stays as it is: the v0.1.0 files it
  uploaded are by an organisation owner. The changelog pull request needs it to have pull request write as well as
  contents write. `GITHUB_PRIVATE_ACCESS_KEY_SECRET` stays limited to issues.
- `master` takes only squash-merged pull requests with signed commits.
- No GitHub Actions. All Bamboo variables are global. The repository is public.
- The build now runs `govulncheck` on every merge, which fails on Go 1.27.4. `go.mod` gets `toolchain go1.27.5`.

## Accepted risks

- Every master build uses the staging client and the shared Go cache of release builds.
- `CLI_RELEASE_SECRET` is an owner's token in a Bamboo global variable, so code in any build on that server could
  read it and create a release tag. A tag alone no longer starts a build, but `go install` would pick it up.
- Unreleased builds of the same version can exist; only one can be promoted.
- A merge that happens between the build and the promotion is not in that release. It is in the next one.

## By hand

1. Before the first promotion, check that the `CLI_RELEASE_SECRET` token has pull request write on
   `wink-travel/cli` (editing a token's permissions keeps its value).
2. After the merge, check that the first `CLI-CLI` build is green. Deploy it only when you want that release.

## Left to the builder

Script structure, error wording and test layout.
