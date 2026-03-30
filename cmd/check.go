package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/freedom07/envdiff/pkg/diff"
	"github.com/freedom07/envdiff/pkg/output"
	"github.com/freedom07/envdiff/pkg/parser"
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate .env against .env.example (auto-detected)",
	Long:  "Finds .env.example (or .env.sample, .env.template) in the current directory and compares it against .env.",
	Run:   runCheck,
}

// Source file detection priority
var sourceFiles = []string{".env.example", ".env.sample", ".env.template"}

func runCheck(cmd *cobra.Command, args []string) {
	// Detect source file
	var sourcePath string
	for _, name := range sourceFiles {
		if _, err := os.Stat(name); err == nil {
			sourcePath = name
			break
		}
	}
	if sourcePath == "" {
		fmt.Fprintln(os.Stderr, "Error: no .env.example, .env.sample, or .env.template found")
		os.Exit(1)
	}

	// Check target file
	const targetPath = ".env"
	if _, err := os.Stat(targetPath); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Error: no .env file found")
		os.Exit(1)
	}

	source, err := parser.Parse(sourcePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	target, err := parser.Parse(targetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	result := diff.Compare(source, target)

	if ciMode || formatFlag == "json" {
		output.PrintJSON(result)
	} else {
		output.PrintTable(result, showValues)
	}

	if ciMode && result.HasIssues {
		os.Exit(1)
	}
}
