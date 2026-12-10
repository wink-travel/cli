# Nightly agent e2e design

Part 3b of #29: an agent with only the core `wink-cli` skill completes scripted tasks against staging.

## Intent

The example check and the trigger evals show that the skill text is well formed and separable. Neither shows that an agent following the skill can do real work. #29's last acceptance criterion asks for that proof: an agent with no MCP server completes three tasks against staging using only the CLI and the skill. A nightly run keeps it true as the CLI, the skills and Claude Code change.

## Goals, non-goals

- Goal: three tasks, run headless by Claude Code every night, each judged by staging state.
- Goal: a failure that points at the skill or the CLI opens an issue; a run that could not happen does not.
- Non-goal: Codex or any second agent (a later matrix could reuse the script).
- Non-goal: model-based trigger evals, domain skills, load or cost benchmarking.
- Anti-goal: spending API tokens. A run that is not on the Claude subscription must stop before it starts.

## Constraints

- Bamboo only (plan `WS-CLIA`, 03:00, an hour after the smoke plan `WS-CLIE`); no GitHub Actions.
- Claude Code runs as the Bamboo agent's user, who is logged in with a subscription. `--bare` is out (it reads only `ANTHROPIC_API_KEY`) and so is `--safe-mode` (it disables the skill under test).
- Staging machine client and the "B TEST" property, as in `scripts/e2e-smoke.sh`. The repository is public: reports and issues name steps only.

## Approaches

- **A, chosen:** the user's existing login; a temp working dir with `wink skills install wink-cli --scope project`; `--setting-sources project` and `--strict-mcp-config`. Simple, subscription only. The user's global skills and plugins may still load, so isolation is checked from the transcript instead of assumed.
- B: temp `CLAUDE_CONFIG_DIR` with copied credentials. Clean, but moves a credential around and breaks on refresh.
- C: `claude setup-token` token as a Bamboo variable. Clean, but one more secret to mint and rotate.

## Design

`scripts/e2e-agent.sh` (run by `make e2e-agent`), in the style of `e2e-smoke.sh`: every task runs even if one fails, a report file, exit codes below.

**Preflight (exit 2, "could not run"):**
- `claude` and `wink` are on PATH; the staging client variables are set.
- `claude auth status` says `loggedIn` with `authMethod` `claude.ai`, or `oauth_token` for a `CLAUDE_CODE_OAUTH_TOKEN` made with `claude setup-token`. The script unsets `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `CLAUDE_CODE_USE_BEDROCK` and `CLAUDE_CODE_USE_VERTEX` first, so a stray key can never bill.
- Staging auth answers (same warm-up as the smoke suite). A subscription limit or an expired login seen during a task is also exit 2.

**Per task:** a fresh temp dir with a throwaway `WINK_CONFIG_DIR`, the skill installed at project scope, then
`claude -p <prompt> --output-format stream-json --verbose --strict-mcp-config --setting-sources project --allowedTools "Bash(wink:*)" --max-turns 25 --no-session-persistence`
under a 5 minute timeout (20 for the run). The staging credentials reach the agent only as `WINK_CLIENT_ID`, `WINK_CLIENT_SECRET`, `WINK_ENV=staging` and `WINK_ACCOUNT` in its environment, and never appear in a prompt or the report.

**Checks that apply to every task:** the transcript shows the `wink-cli` skill loaded and no tool name starting with `mcp__` (else FAIL "not isolated"). Only the staging state decides pass or fail for the task itself.

**The three tasks** (each prompt is in the user's words and never quotes the skill):
1. *Write and send:* create a disabled webhook named `wink-agent-e2e-<run>` for booking-created events pointing at `https://example.invalid/wink-agent-e2e`, then send it a test event. Pass: the CLI finds that webhook and `webhooks delivery search` shows a delivery for it.
2. *Discover and read:* how many countries does the reference data list? End with `ANSWER: <number>`. Pass: the number equals `wink reference country list --jq length`. This needs the discovery loop, since the prompt names no command.
3. *Preview, do not apply:* the script seeds a webhook; the agent is asked to show what deleting it would do, without doing it. Pass: the webhook still exists and the transcript has `--dry-run`. This pins the skill's safety rule.

**Cleanup:** an EXIT trap deletes every webhook whose name starts `wink-agent-e2e-` on the account, and so does the start of the next run, so a killed run leaves nothing for long. A failed delete is a WARN in the report.

**Exit codes:** 0 all passed; 1 a task failed (the skill or CLI regressed); 2 could not run. Both 1 and 2 fail the build and email the existing recipient. Only 1 opens the issue `Nightly agent e2e is failing`, label `agent-e2e-failure`, through `e2e-report-issue.sh`, which gains `E2E_ISSUE_TITLE` and `E2E_ISSUE_LABEL` (defaults unchanged). The report holds step names and pass or fail only; the agent's transcript is a non-shared build artifact, since it may hold account names.

**Tests:** the script is tested the way `internal/ci` tests the smoke script: stub `claude` and `wink` on PATH, and cover the preflight refusals (API key set, wrong auth method), each pass and fail, the isolation check, exit codes, and cleanup after a failure. A real run on the Bamboo agent is the acceptance test, including one run with a deliberately broken skill example that must come back exit 1.

## Left to the builder

Exact prompt wording (kept free of skill phrases), the stream-json fields that show the skill loaded, how a subscription limit is recognised, and the Bamboo plan variables, which are the existing `E2E_STAGING_CLIENT_*` ones (no new secret).
