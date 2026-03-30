package output

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/freedom07/envdiff/pkg/diff"
)

var (
	red    = color.New(color.FgRed, color.Bold)
	yellow = color.New(color.FgYellow)
	green  = color.New(color.FgGreen)
	cyan   = color.New(color.FgCyan)
	bold   = color.New(color.Bold)
)

// PrintTable prints the diff result as a colored table to stdout.
func PrintTable(result *diff.Result, showValues bool) {
	hasOutput := false

	if len(result.Missing) > 0 {
		red.Printf("MISSING in %s:\n", result.TargetPath)
		for _, e := range result.Missing {
			fmt.Printf("  ✗ %s", e.Key)
			if showValues && e.SourceValue != "" {
				fmt.Printf("  (expected: %s)", e.SourceValue)
			}
			fmt.Println()
		}
		hasOutput = true
	}

	if len(result.Extra) > 0 {
		if hasOutput {
			fmt.Println()
		}
		yellow.Printf("EXTRA in %s:\n", result.TargetPath)
		for _, e := range result.Extra {
			fmt.Printf("  + %s", e.Key)
			if showValues && e.TargetValue != "" {
				fmt.Printf("  (%s)", e.TargetValue)
			}
			fmt.Println()
		}
		hasOutput = true
	}

	if len(result.Different) > 0 {
		if hasOutput {
			fmt.Println()
		}
		cyan.Println("DIFFERENT values:")
		for _, e := range result.Different {
			if showValues {
				fmt.Printf("  ≠ %s  (%s → %s)\n", e.Key, e.SourceValue, e.TargetValue)
			} else {
				fmt.Printf("  ≠ %s  (masked)\n", e.Key)
			}
		}
		hasOutput = true
	}

	if len(result.Empty) > 0 {
		if hasOutput {
			fmt.Println()
		}
		yellow.Println("EMPTY values:")
		for _, e := range result.Empty {
			fmt.Printf("  ⚠ %s (empty in %s)\n", e.Key, result.TargetPath)
		}
		hasOutput = true
	}

	if !hasOutput {
		green.Printf("✓ %s and %s are in sync\n", result.SourcePath, result.TargetPath)
	}
}
