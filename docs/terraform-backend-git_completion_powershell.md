## terraform-backend-git completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	terraform-backend-git completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```
terraform-backend-git completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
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

