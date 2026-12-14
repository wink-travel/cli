<!-- Written by "make docs". Do not edit. -->

[All commands](README.md)

# wink completion

Generate the autocompletion script for the specified shell

```text
wink completion [command]
```

```text
Generate the autocompletion script for wink for the specified shell.
See each sub-command's help for details on how to use the generated script.
```

Options:

```text
  -h, --help[=true|false]   help for completion
```


## wink completion bash

Generate the autocompletion script for bash

```text
wink completion bash
```

```text
Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(wink completion bash)

To load completions for every new session, execute once:

#### Linux:

	wink completion bash > /etc/bash_completion.d/wink

#### macOS:

	wink completion bash > $(brew --prefix)/etc/bash_completion.d/wink

You will need to start a new shell for this setup to take effect.
```

Options:

```text
  -h, --help[=true|false]              help for bash
      --no-descriptions[=true|false]   disable completion descriptions
```


## wink completion fish

Generate the autocompletion script for fish

```text
wink completion fish [flags]
```

```text
Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	wink completion fish | source

To load completions for every new session, execute once:

	wink completion fish > ~/.config/fish/completions/wink.fish

You will need to start a new shell for this setup to take effect.
```

Options:

```text
  -h, --help[=true|false]              help for fish
      --no-descriptions[=true|false]   disable completion descriptions
```


## wink completion powershell

Generate the autocompletion script for powershell

```text
wink completion powershell [flags]
```

```text
Generate the autocompletion script for powershell.

To load completions in your current shell session:

	wink completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.
```

Options:

```text
  -h, --help[=true|false]              help for powershell
      --no-descriptions[=true|false]   disable completion descriptions
```


## wink completion zsh

Generate the autocompletion script for zsh

```text
wink completion zsh [flags]
```

```text
Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(wink completion zsh)

To load completions for every new session, execute once:

#### Linux:

	wink completion zsh > "${fpath[1]}/_wink"

#### macOS:

	wink completion zsh > $(brew --prefix)/share/zsh/site-functions/_wink

You will need to start a new shell for this setup to take effect.
```

Options:

```text
  -h, --help[=true|false]              help for zsh
      --no-descriptions[=true|false]   disable completion descriptions
```
