package cli

import (
	"github.com/spf13/cobra"
)

var canonDir string

func init() {
	rootCmd.PersistentFlags().StringVar(&canonDir, "dir", ".canon", "Directory containing canon configuration")
}

var rootCmd = &cobra.Command{
	Use:   "canon",
	Short: "Git-native architecture guardrail tool",
	Long: `Canon defines canonical truths of your codebase and enforces them consistently.

It stores architectural decisions, invariants, and constraints in git-versioned
files and provides deterministic checking against proposed changes.`,
}

func Execute() int {
	if err := rootCmd.Execute(); err != nil {
		return ExitCode(err)
	}
	return 0
}
