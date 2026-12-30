package cmd

import "testing"

func TestDocsIsNotACommand(t *testing.T) {
	if _, _, err := rootCmd.Find([]string{"docs"}); err == nil {
		t.Fatal("the CLI accepts the repository's docs generator as a command")
	}
}
