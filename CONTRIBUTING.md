# Contributing to wink

The CLI is a work in progress. Plans and open tasks are tracked in the [v1 epic](https://github.com/wink-travel/cli/issues/27).

## Setup

You need Go 1.26+ and, for the release tests, [git-cliff](https://git-cliff.org) (without it those tests are skipped). Then run:

```bash
make ci
```

## Making a change

1. Branch from `master`. `master` is the only long-lived branch.
2. Write the test first, then the code.
3. Run `make ci` and paste the result into your pull request.
4. Use [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, `docs:`, …). The pull request title becomes the squashed commit on `master`, and it decides the next version number.

Commits must be signed, review threads must be resolved, and pull requests are squash-merged.

Never edit `specs/` by hand: `make specs` writes it, and a test refuses a file that no longer matches its checksum.

A spec update can add an operation with a word in its name or path that may mean harm, money or access (cancel, refund, remove, rotate, grant, invite, payout, …). `make generate` then stops and names it: decide in `internal/generate/destructive.yaml` whether it asks first (`destructive`) or was looked at and is fine (`reviewed`), and say in the pull request which list it went into. Every `DELETE` asks without being listed.

The table also records which answers are pages (`--paginate`), which operations take `If-Match` (`--if-match`), the default columns of a table, the fields of each JSON body (the plain ones that get an option, the other names, the required ones, and whether the body is checked), and for each upload the name of its file part and whether it takes a list (`Part`, `Parts`). The generator stops on an upload that is anything but one file or a list of files. A spec update that changes them shows in the diff of the table, and `TestCommittedCounts` names the numbers to update on purpose. A `$ref` in an answer that cannot be followed stops `make generate`, naming the operation.

Never edit `internal/cmd/generated/` by hand either: `make generate` writes it from `specs/`, and a test fails when the two differ. So `make specs` is followed by `make generate`, and the diff of the generated table is where a reviewer sees commands appear, go or be renamed. When two operations would get one name, generation fails: name them in `internal/generate/overrides.yaml`.

`make generate` also writes `docs/mcp-migration.md` and a copy of it, `skills/wink-cli/references/mcp-migration.md`, which the `wink-cli` skill ships (generated: do not edit it by hand), the commands that replace the tools of the MCP servers, from `x-wink-mcp-tool` in the specs. The tools of the public MCP servers that no spec names are listed by hand in `internal/generate/unmapped.yaml`: add a new one there. When `make generate` says that a listed tool has a command now, remove it from that file.

`make docs` writes the command reference in `docs/commands/` from the command tree. Run it after a change to a command, an option or their help text, and after `make generate`: a test fails while the committed pages are stale.

## Tests

- `make test` runs the tests with `-race`. `make cover` also fails when the total coverage, with `internal/cmd/generated/` left out, is under 80% (`COVER_MIN` changes it). `make ci` runs `cover`, so Bamboo enforces it.
- Commands are replayed against recorded answers in `internal/cmd/testdata/fixtures/`, one operation per group. A fixture holds invented values shaped by the spec, never a copy of a live answer: scrub anything that could be a secret before you add one.
- `make fuzz` fuzzes how `-f` / `-F` values become a body (`FUZZTIME=1m make fuzz` for longer). A failing input is saved under `testdata/fuzz/`: commit it.
- `make e2e` runs the staging smoke suite and needs a staging machine client (`WINK_CLIENT_ID`, `WINK_CLIENT_SECRET`). Bamboo runs it every night.
- `make e2e-agent` runs the nightly agent e2e: Claude Code does real jobs with the CLI and the skills against staging. It needs the same staging client and a `claude` logged in with a subscription (`claude login`), never an API key (the script drops any it finds). Exit codes: 0 all passed, 1 a task failed (the skill or CLI regressed), 2 the run could not happen. The report and transcripts are written to `e2e-agent-report.txt` and `e2e-agent-transcripts/`.

## Skills

The core agent skill lives in `skills/wink-cli/` and routes to the domain skills in `skills/wink-cli-<area>/`.
All are embedded in the binary (`skills/embed.go`), and a test pins the bundled set to those seven.

- A domain skill starts its description with "Use when" and has a "Not for" sentence naming the neighbouring skills.
- It points to `wink-cli` for sign-in and safety instead of repeating them.
- It teaches the commands to read, `--dry-run` and run a change rather than listing them. The validator in `internal/skillkit/domain.go` checks the mechanical parts.
- When you add or rename one, update the Jobs table in `skills/wink-cli/SKILL.md`.
- A test checks every `wink ...` example in the skills, so one that names a command or flag that no longer exists fails CI.
- The exit-code table in the skill is generated from `internal/clierr`: after changing a code, run `go test ./internal/cmd -run ExitCodeBlock -update` and commit the result.
- Any content change to a skill bumps its `metadata.version` by hand (once a skill has been released), so agents notice that the advice changed.
- A new or edited description needs fixtures in `skills/evals/<skill>.json`: at least 5 prompts that should pick the skill, 2 near misses that belong to a sibling skill (a prompt for the skill itself goes under the positive ones), and at least one that belongs to no Wink skill, each in the user's own words and never quoting an example phrase from a description. Run `go test ./internal/skillkit -run Trigger`. The eval scores prompts against the description text only, so it shows the descriptions separate the jobs. It checks that the wording of the descriptions is separable, not what a model does: a reviewer's paraphrase probe hit about 60%, so it gates regressions rather than predicting model behaviour. A prompt needs a score of at least `MinTriggerScore` to count as routed, so a prompt sharing one common word with a description abstains. "wink", "cli" and "platform" are stop words (every description has them), so the core skill's "any mention of wink" trigger carries no weight here. A fixture prompt must not reuse more than 70% of a quoted example phrase's words.
- The version is informational: it is recorded in the install manifest and shown by `wink skills list`, while file hashes decide whether an install is current, outdated or modified.

## Continuous integration

Builds run on Wink's Bamboo server, so a pull request shows no status check on GitHub. A maintainer runs `make ci` locally, or builds your commit on Bamboo by running `CLI-CLIE` manually with that commit as a custom revision. For a commit that is not on `master` this runs the checks only: the jobs that act on staging are skipped. We don't use plan branches.

Maintainers: such a build runs on a shared build agent. Read the whole diff first, and never build code from a fork.

## Tools

Developer tools are pinned in `tools/go.mod`:

```bash
go get -tool -modfile=tools/go.mod <package>@<version>
(cd tools && go mod tidy)
```

Don't run `go mod tidy -modfile=tools/go.mod` from the repository root: it pulls the application's imports into the tools module.

## Releasing

A release is a person deploying a build to Production in Bamboo. Every `master` commit is built as the next version (`CLI-CLI`); deploying one of those builds tags the commit `vX.Y.Z`, writes the release notes from the commit titles, publishes the signed archives, the image `ghcr.io/wink-travel/cli` and the Homebrew formula, and opens a pull request for `CHANGELOG.md`. See [`bamboo-specs/README.md`](bamboo-specs/README.md#releasing). If a release goes wrong, fix forward with a new patch version. Don't push release tags by hand.
