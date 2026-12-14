<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink skills

Install the agent skills that ship with wink

```text
wink skills [command]
```

Options:

```text
  -h, --help[=true|false]   help for skills
```


## wink skills install

Install agent skills for Claude Code and Codex

```text
wink skills install [name...] [flags]
```

```text
Install the skills bundled with wink (all of them, or the names given) where Claude Code and Codex read them.
A skill that was edited locally is left alone and reported as refused unless --force is given.
```

Options:

```text
      --client string        agent client: claude, codex or all (default "all")
      --force[=true|false]   replace a skill that was edited locally
  -h, --help[=true|false]    help for install
      --scope string         where to install: user or project (default "user")
```


## wink skills list

List the bundled agent skills and where they are installed

```text
wink skills list [flags]
```

```text
List the skills bundled with wink, and for each its state at every client and scope:
not-installed, current, outdated (an older release) or modified (edited locally).
A table or text shows one row per install (skill, client, scope, state, dest); JSON keeps every
destination, including those where the skill is not installed, under "installs".
```

Options:

```text
  -h, --help[=true|false]   help for list
```


## wink skills path

Print the directories a bundled skill is installed in

```text
wink skills path <name> [flags]
```

```text
Print the directory of every install of the named skill that wink wrote (it carries a wink manifest),
one per line (a JSON list when piped).
Exits 5 when the skill is bundled but not installed anywhere.
```

Options:

```text
      --client string       only this agent client: claude or codex (default: all)
  -h, --help[=true|false]   help for path
      --scope string        only this scope: user or project (default: both)
```


## wink skills update

Refresh the agent skills that are already installed

```text
wink skills update [name...] [flags]
```

```text
Refresh the wink skills already installed for Claude Code and Codex, at user and project scope, with the versions bundled in this binary.
Nothing is installed anywhere new. A skill that was edited locally is left alone and reported as refused unless --force is given.
```

Options:

```text
      --client string        only this agent client: claude or codex (default: all)
      --force[=true|false]   replace a skill that was edited locally
  -h, --help[=true|false]    help for update
      --scope string         only this scope: user or project (default: both)
```
