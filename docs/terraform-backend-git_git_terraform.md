## terraform-backend-git git terraform

Run terraform while storage is running

```
terraform-backend-git git terraform
```

### Options

```
  -h, --help        help for terraform
  -t, --tf string   Path to terraform binary (default "terraform")
```

### Options inherited from parent commands

```
  -l, --access-logs         Log HTTP requests to the console
  -a, --address string      Specify the listen address (default "127.0.0.1:6061")
      --amend               Use git amend to store updated state
  -c, --config string       config file (default is terraform-backend-git.hcl)
  -d, --dir string          Change current working directory
  -b, --ref string          Ref (branch) to use (default "master")
  -r, --repository string   Repository to use as storage
  -s, --state string        Ref (branch) to use
```

### SEE ALSO

* [terraform-backend-git git](terraform-backend-git_git.md)	 - Start backend in Git storage mode and execute the wrapper

