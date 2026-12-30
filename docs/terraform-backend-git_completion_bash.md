## terraform-backend-git completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(terraform-backend-git completion bash)

To load completions for every new session, execute once:

#### Linux:

	terraform-backend-git completion bash > /etc/bash_completion.d/terraform-backend-git

#### macOS:

	terraform-backend-git completion bash > $(brew --prefix)/etc/bash_completion.d/terraform-backend-git

You will need to start a new shell for this setup to take effect.


```
terraform-backend-git completion bash
```

### Options

```
  -h, --help              help for bash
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

