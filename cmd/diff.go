package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/freedom07/envdiff/pkg/diff"
	"github.com/freedom07/envdiff/pkg/output"
	"github.com/freedom07/envdiff/pkg/parser"
)

func runDiff(cmd *cobra.Command, args []string) {
	if len(args) < 2 {
		cmd.Help()
		return
	}

	source, err := parser.Parse(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	target, err := parser.Parse(args[1])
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
