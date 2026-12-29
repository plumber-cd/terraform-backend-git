package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateDocsRequiresOutputDir(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	for _, outputDir := range []string{"", "   "} {
		if err := generateDocs(outputDir); !errors.Is(err, errDocsOutputDirRequired) {
			t.Errorf("generateDocs(%q) = %v, want %v", outputDir, err, errDocsOutputDirRequired)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expected no files written to the current working directory, got %v", entries)
	}
}

func TestGenerateDocsFailsOnFileTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(target, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := generateDocs(target); err == nil {
		t.Fatal("expected generateDocs to fail when the output path is a file")
	}
}

func TestGenerateDocsWritesToOutputDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "docs")

	if err := generateDocs(dir); err != nil {
		t.Fatalf("generateDocs: %v", err)
	}

	for _, name := range []string{
		"terraform-backend-git.md",
		"terraform-backend-git_docs.md",
		"terraform-backend-git_git.md",
		"terraform-backend-git_version.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("expected generated file %s: %v", name, err)
		}
	}
}

func TestDocsCommandHasOutputDirFlag(t *testing.T) {
	flag := docsCmd.Flags().Lookup("output-dir")
	if flag == nil {
		t.Fatal("docs command is missing the --output-dir flag")
	}
	if flag.Shorthand != "o" {
		t.Errorf("--output-dir shorthand = %q, want %q", flag.Shorthand, "o")
	}
	if flag.DefValue != "" {
		t.Errorf("--output-dir default = %q, want empty", flag.DefValue)
	}
}
