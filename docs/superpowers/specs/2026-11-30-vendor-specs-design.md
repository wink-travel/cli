# Vendoring the OpenAPI specs (#12): design

Status: approved 2026-11-30. Issue: https://github.com/wink-travel/cli/issues/12

## Intent
Generated commands (#13, #14) are only as current as the specs they come from. The repository keeps a copy of the platform's published specs, says which version it is, and is told daily when the platform has moved on.

Goals: `make specs`, committed specs, and a daily refresh that opens a pull request.
Non-goals: generating commands (#13); a full OpenAPI parser; the partner gRPC spec (#25); publishing anything in `docs`.
Anti-goals: a half-updated or mixed-version copy; a pull request, or a diff, when nothing changed; a token that could change `master`; a secret in this public repository or its build logs.

## Constraints
- Source: the public downloads at `https://wink.travel/api/downloads/<name>.json`, listed on https://wink.travel/api/overview/#downloads. No access to the private `docs` repository is needed. (This replaces the issue's "from `wink-travel/docs` at a given ref".)
- Only the latest version is served; there is no ref to ask for. Every file has the same `info.version`.
- `webhooks.json` also describes 70 events the platform sends, under `webhooks`. 12 groups: `booking-engine`, `channel-manager`, `extranet`, `link-manager`, `payment`, `reference`, `settings`, `social`, `studio`, `travel-agent`, `user`, `webhooks`. About 14 MB; 562 operations at version 39.3.0.
- Builds run on Bamboo only, on a shared agent. No GitHub Actions. (This replaces the issue's "scheduled GitHub Action".)
- `master` takes pull requests only, squash-merged, with signed commits.
- Tests never contact wink.travel or GitHub.

## Approaches
- **Chosen:** a small Go tool behind `make specs`. Testable without the network; #13 can reuse how it reads a spec.
- Rejected: a shell script with `curl` and `jq`. Short, but hard to test, and comparing operations in `jq` is awkward.

## `make specs`
- Downloads the 12 files over HTTPS. The base address can be overridden for tests.
- (Our call) Each must be: JSON; `openapi` starting `3.`; an `info.version`; `paths`; an `operationId` on every operation of `paths` and of `webhooks`, unique within the file; a version, paths and ids that a summary can quote safely (no backtick or control character); every `$ref` resolving within the file. All must carry the same `info.version`. This is what "validated" means here; #13 chooses a full parser if it needs one.
- A network fault or a busy server (5xx, 429) is tried again, up to three attempts per file. An answer that is not a spec is not.
- A path that takes its operations from a `$ref` is refused until wink follows it.
- All or nothing: any failure writes nothing and exits non-zero, naming the file and why.
- Files are written to `specs/<name>.json` exactly as served.
- `specs/SOURCE.json` records the base address, `info.version`, the latest `Last-Modified` served, and a SHA-256 per file. It holds no fetch time. (Our call) If every checksum, the address and the version match what is committed, nothing is written at all.
- A file in `specs/` for a group no longer listed is removed.
- (Our call) The list of groups is written in the tool, not read from the web page. A new group needs a code change.
- A test fails if a committed spec does not match its checksum in `SOURCE.json`, or does not pass the checks above. This stands in for the issue's "the same ref produces the same bytes".
- (Our call) `.gitattributes` marks `specs/*.json` as generated, so reviews collapse them.

## What changed
The tool writes a summary comparing the committed copy with the new one, per group:
- added and removed operations, by method and path; webhooks are compared the same way, by event name;
- renamed: same method and path, new `operationId`;
- moved: same `operationId`, new method or path.
It names the old and new version, and says so when no operation changed (descriptions and examples still may have). A version older than the committed one is allowed and pointed out.

## Daily refresh
- A new Bamboo plan in the `WS` project (key `CLISPECS`), in `bamboo-specs/bamboo.yml`, run once a day on `master`. No branch plans.
- First step: `make specs`. Second step: publish. The publish step runs every day, also when nothing changed.
- When the specs differ from `master`, publish opens a pull request titled `chore: update API specs to <version>`, with the summary as its description (cut to GitHub's limit).
- There is one such pull request. When the platform moves on again, its branch `specs/refresh` is moved to the new content in one step and its description replaced. When it already holds that content, nothing happens. When `master` already matches the platform, an open one is closed.
- (Our call) The branch never holds a partial copy: the commits are built on a temporary branch, and `specs/refresh` is moved to them once they are complete.
- Commits are made through GitHub's GraphQL `createCommitOnBranch`, so that GitHub signs them. (Our call) One commit per changed file keeps each request small; the largest is about 6.4 MB encoded.
- The plan never merges and never approves. A failure emails as other plans do.
- The token is a secret plan variable named `CLI_SPECS_SECRET`. Bamboo may expose it to every step of the plan, so the plan runs nothing but reviewed code from `master`, and `go test ./internal/ci/` holds it to that.
- `make generate` joins the first step when #13 adds it.

**Unproven, to be tried first with the real account:** that the commits come out signed, that requests of this size are accepted, and that the organisation lets the token open a pull request.

## Whose token publishes
**Decided: A, then changed to C on 2026-12-17:** the release token (`CLI_RELEASE_SECRET`) is used, with no bot account and no fork, as `changelog-pr.sh` already does. The plan is kept apart from the nightly plan and the token reaches only the last command. The choice was between these.

Zero approvals are needed on `master` (an organisation ruleset with no bypass, which `release.bash` relies on to merge its own pull request). A token with write access to `wink-travel/cli` could therefore merge open pull requests and also replace the files of published releases.
- **A. A bot account with no rights on `cli` (chosen).** It pushes to its own fork and opens the pull request from there, like any outside contributor. If the token leaks, it can do no more to `cli` than a stranger can. It needs a new GitHub account and a classic token with `public_repo`.
- **B. No token.** The daily plan only checks, and fails (which emails) when the platform has moved on; a maintainer runs `make specs` and opens the pull request. The issue's "scheduled pull request" is not met.
- **C. A token with write access to `cli`.** Closest to how releases work, with the exposure above.

Considered and rejected: requiring code owner review on `master`. It would not protect releases, and it would stop `release.bash` and a maintainer from merging their own pull requests.

## Also
README: where the specs come from (the link to the private `docs` repository goes), and `make specs`. `bamboo-specs/README.md`: the plan, the token, and the one-time setup.

## Done when
The code is merged with a first copy of the specs, and, after an administrator has added the token and scanned the Bamboo specs, the plan has been seen opening a pull request on a real change. That last check cannot happen before the token and the scan, nor before the platform publishes a change. Whoever creates the account also renews its token, which expires.

## Left to the builder
Package layout, type names, message wording, how the summary is formatted.
