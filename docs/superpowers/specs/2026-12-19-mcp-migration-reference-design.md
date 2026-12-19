# MCP migration reference in the wink-cli skill (design)

Status: approved and implemented (#124). Item 3 of #29. Size: a small change.

## Why

An agent that used the Wink MCP servers before the CLI existed will ask for tools by name (`shopping_cart_get`, `activity_create`). The core skill has nothing that maps those names to commands. #18 is closed, so the mapping exists.

## What exists

`make generate` already writes `docs/mcp-migration.md`: a table of every MCP tool and its command (405 rows), plus a list of tools that have no command. `generate.Migration` builds it from the operations and `unmapped.yaml`. `wink commands --mcp-tool <name>` prints one row with an example.

## Approaches

- **A. Pointer only**: the skill says to run `wink commands --mcp-tool`. Smallest, but the agent has to guess a tool name before it can look it up, and it learns nothing about tools that have no command.
- **B. Full table in the skill (chosen by the user)**: the table is shipped as `references/mcp-migration.md`. The agent loads it only when migrating. `SKILL.md` carries one line that points to it and to `--mcp-tool`.
- **C. Table pasted into `SKILL.md`**: rejected, it would add 465 lines to every load of the core skill.

## Design

- `genctl` writes the same bytes a second time, to `skills/wink-cli/references/mcp-migration.md` (new flag `-skill-ref`, default that path). One generator, one function, so the two copies cannot differ. `docs/mcp-migration.md` stays, because the docs link to it.
- `skills/wink-cli/SKILL.md`: one line in the discovery section ("Coming from the MCP tools? See references/mcp-migration.md, or run wink commands --mcp-tool <name>"). Bump `metadata.version` 1.1.3 to 1.1.4 so `wink skills update` refreshes installs.
- Tests: genctl writes both files with equal content and refuses to write either when generation fails (as it does now for the doc); the bundled skill has the reference; `SKILL.md` links to a file that exists; the example check and frontmatter validation still pass over the new file.

## Non-goals

No new command, no change to the table's content or to `unmapped.yaml`, no change to the domain skills, no wording about Homebrew (item 4).

## Left to the builder

Whether the example check reads inline code in the table (the rows resolve to real commands, so it should pass); the exact wording of the pointer line.
