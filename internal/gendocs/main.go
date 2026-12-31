//go:build gendocs

// Command gendocs generates the repository's CLI reference.
package main

import (
	"log"

	"github.com/spf13/cobra/doc"

	_ "github.com/plumber-cd/terraform-backend-git/cmd" // Register the CLI commands.
	"github.com/plumber-cd/terraform-backend-git/cmd/discovery"
)

func main() {
	root := discovery.Root()
	root.InitDefaultCompletionCmd()
	root.DisableAutoGenTag = true
	if err := doc.GenMarkdownTree(root, "docs"); err != nil {
		log.Fatal(err)
	}
}
