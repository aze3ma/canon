package cli

import (
	"encoding/json"
	"fmt"

	"github.com/aze3ma/canon/internal/checker"
	"github.com/aze3ma/canon/internal/core"
	"github.com/aze3ma/canon/internal/loader"
	"github.com/aze3ma/canon/internal/ui"
	"github.com/spf13/cobra"
)

var (
	checkChange string
	checkJSON   bool
)

func init() {
	rootCmd.AddCommand(checkCmd)
	checkCmd.Flags().StringVar(&checkChange, "change", "", "Description of proposed change (required)")
	if err := checkCmd.MarkFlagRequired("change"); err != nil {
		panic(err)
	}
	checkCmd.Flags().BoolVar(&checkJSON, "json", false, "Output as JSON")
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Check if a proposed change violates canonical rules",
	Long: `Check analyzes a proposed change against your canonical rules.

It matches keywords in the change description against:
  - Decision summaries and tags
  - Invariant descriptions
  - Constraint types and scopes

Exit codes:
  0 - No violations
  1 - Hard violations (must stop)
  2 - Soft warnings (informational)`,
	Example: `  # Check a proposed change
  canon check --change "Make order processing synchronous"

  # Check with JSON output
  canon check --change "Add caching" --json`,
	RunE: runCheck,
}

func runCheck(cmd *cobra.Command, args []string) error {
	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		return fmt.Errorf("loading canon: %w", err)
	}

	findings, err := checker.Check(checkChange, canon)
	if err != nil {
		return fmt.Errorf("checking: %w", err)
	}

	if checkJSON {
		return outputCheckJSON(findings, determineExitCode(findings))
	}

	return outputCheckHuman(findings)
}

func outputCheckHuman(findings []checker.Finding) error {
	output := ui.FormatFindings(findings)
	fmt.Println(output)

	exitCode := determineExitCode(findings)
	if exitCode != 0 {
		return &ExitError{Code: exitCode}
	}
	return nil
}

func outputCheckJSON(findings []checker.Finding, exitCode int) error {
	output := map[string]any{
		"findings":  findings,
		"exit_code": exitCode,
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(data))

	if exitCode != 0 {
		return &ExitError{Code: exitCode}
	}
	return nil
}

func determineExitCode(findings []checker.Finding) int {
	const (
		OK = iota
		HARD
		SOFT
	)
	hasHard := false
	hasSoft := false

	for _, f := range findings {
		switch f.Severity {
		case core.SeverityHard:
			hasHard = true
		case core.SeveritySoft:
			hasSoft = true
		}
	}

	if hasHard {
		return HARD
	}

	if hasSoft {
		return SOFT
	}

	return OK
}
