# Deterministic trigger evals for the bundled skills: design

Status: approved
Issue: wink-travel/cli#29 (trigger evals)

## Intent
Agents pick a skill from its description alone. Seven bundled skills now have neighbouring scopes, so a description change can silently send a job to the wrong skill. CI should catch that without a model.

## Goals
- Labelled prompt fixtures per skill, checked on every `go test`.
- A deterministic, readable scorer over the description text only.
- Fixtures stay model-neutral so a later nightly model-based run can reuse them.

## Non-goals
- Not a model of real trigger behaviour: a green run says the descriptions separate the jobs, not what Claude or Codex will do. CONTRIBUTING says so.
- No embeddings, no LLM, no network, no new dependency.

## Approaches
1. **Deterministic scorer in CI (chosen).** Free, stable, catches overlap and gaps.
2. Model-based run on demand: real but costs money, varies between runs; deferred, reuses the fixtures.

## Design
- Fixtures: `skills/evals/<skill>.json` (not under a skill directory, so they are neither embedded in the binary nor installed). Shape: `{"skill": "wink-cli-rates", "positive": ["..."], "nearMiss": [{"prompt": "...", "expect": "wink-cli-reservations"}], "negative": ["..."]}`. A near miss is a prompt that belongs to a sibling and sits near the border. `negative` prompts belong to no Wink skill. The core `wink-cli` skill has fixtures too (generic Wink prompts: sign in, pick an account, a script against the API).
- Scorer: `internal/skillkit/trigger.go`. `Score(prompt string, skills []Skill) []Result` (sorted, best first). A description is split at its "Not for" sentence. The "Use when" half yields positive terms (lowercased words with stop words dropped, plus the quoted example phrases and the words after "Covers"); the "Not for" half yields negative terms. A prompt scores a skill by overlap with its positive terms, minus a penalty for overlap with its negative terms. Weights and margin are constants, tuned against the real descriptions and recorded in the PR.
- Assertions (`internal/skillkit/trigger_test.go`, reading `../../skills/evals` from disk):
  1. each positive fixture's winner is its skill, ahead of the runner-up by at least the margin;
  2. each near-miss's winner is its `expect` skill;
  3. a negative fixture is never won clearly by a domain skill (the core skill may win a generic Wink prompt only if the fixture is in `wink-cli`'s own file);
  4. every bundled skill has a fixture file with >= 5 positive and >= 2 near-miss prompts;
  5. no fixture prompt contains a quoted example phrase of any description verbatim (otherwise the test proves a string matches itself).
- CONTRIBUTING: new or edited descriptions need fixtures; says what the eval does not prove.

## Left to the builder
Scorer weights, margin, stop-word list, and the fixture wording.
