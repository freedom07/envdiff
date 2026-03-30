package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

var (
	showValues bool
	formatFlag string
	ciMode     bool
)

var rootCmd = &cobra.Command{
	Use:     "envdiff [file1] [file2]",
	Short:   "Compare and validate .env files",
	Long:    "envdiff compares two .env files and highlights missing, extra, and different variables with colored output.",
	Version: version,
	Args:    cobra.RangeArgs(0, 2),
	Run:     runDiff,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&showValues, "show-values", false, "Show actual values instead of masking (caution: may expose secrets)")
	rootCmd.PersistentFlags().StringVar(&formatFlag, "format", "table", "Output format: table or json")
	rootCmd.PersistentFlags().BoolVar(&ciMode, "ci", false, "CI mode: JSON output + strict exit code (exit 1 if missing keys)")

	rootCmd.AddCommand(checkCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
