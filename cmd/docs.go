package cmd

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

var docsOutputDir string

var errDocsOutputDirRequired = errors.New("--output-dir is required; refusing to write generated docs into the current working directory")

func init() {
	rootCmd.AddCommand(docsCmd)
	docsCmd.Flags().StringVarP(&docsOutputDir, "output-dir", "o", "", "Directory to write the generated Markdown docs to (required)")
}

// generateDocs writes the Cobra-generated Markdown docs for the CLI into outputDir.
func generateDocs(outputDir string) error {
	if strings.TrimSpace(outputDir) == "" {
		return errDocsOutputDirRequired
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}
	return doc.GenMarkdownTree(rootCmd, outputDir)
}

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Generate docs",
	Long:  `Uses Cobra to generate CLI docs into an explicit output directory`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := generateDocs(docsOutputDir); err != nil {
			log.Fatal(err)
		}
	},
}
