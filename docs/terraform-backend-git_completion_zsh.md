## terraform-backend-git completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(terraform-backend-git completion zsh)

To load completions for every new session, execute once:

#### Linux:

	terraform-backend-git completion zsh > "${fpath[1]}/_terraform-backend-git"

#### macOS:

	terraform-backend-git completion zsh > $(brew --prefix)/share/zsh/site-functions/_terraform-backend-git

You will need to start a new shell for this setup to take effect.


```
terraform-backend-git completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
  -l, --access-logs      Log HTTP requests to the console
  -a, --address string   Specify the listen address (default "127.0.0.1:6061")
  -c, --config string    config file (default is terraform-backend-git.hcl)
```

### SEE ALSO

* [terraform-backend-git completion](terraform-backend-git_completion.md)	 - Generate the autocompletion script for the specified shell

