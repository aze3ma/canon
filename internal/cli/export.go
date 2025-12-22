package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aze3ma/canon/internal/loader"
	"github.com/aze3ma/canon/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	exportOutput string
	exportJSON   bool
)

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "canon-export.json", "Output file path")
	exportCmd.Flags().BoolVar(&exportJSON, "json", false, "Output as JSON")
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export all canonical rules to a single JSON file",
	Long: `Export all decisions, invariants, and constraints to a single JSON file.

This is useful for:
  - Backing up your canon configuration
  - Sharing canon rules with other projects
  - Version controlling the complete canon state`,
	Example: `  # Export to default file (canon-export.json)
  canon export

  # Export to custom file
  canon export -o backup.json
  canon export --output my-canon.json`,
	RunE: runExport,
}

func runExport(cmd *cobra.Command, args []string) error {
	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		return fmt.Errorf("loading canon: %w", err)
	}

	file, err := os.Create(exportOutput)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer func() { _ = file.Close() }()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(canon); err != nil {
		return fmt.Errorf("encoding canon: %w", err)
	}

	decisionsCount := len(canon.Decisions)
	invariantsCount := len(canon.Invariants)
	constraintsCount := len(canon.Constraints)
	totalRules := decisionsCount + invariantsCount + constraintsCount

	if exportJSON {
		return outputExportJSON(exportOutput, decisionsCount, invariantsCount, constraintsCount, totalRules)
	}
	return outputExportHuman(exportOutput, decisionsCount, invariantsCount, constraintsCount)
}

func outputExportHuman(exportOutput string, decisionsCount, invariantsCount, constraintsCount int) error {
	// Success message
	successMsg := ui.SuccessMessage(fmt.Sprintf("Exported canon to %s", exportOutput))

	// Export summary
	summary := lipgloss.JoinVertical(lipgloss.Left,
		"Exported:",
		fmt.Sprintf("  %s decisions", ui.HeaderStyle.Render(fmt.Sprintf("%d", decisionsCount))),
		fmt.Sprintf("  %s invariants", ui.HeaderStyle.Render(fmt.Sprintf("%d", invariantsCount))),
		fmt.Sprintf("  %s constraints", ui.HeaderStyle.Render(fmt.Sprintf("%d", constraintsCount))),
	)

	output := lipgloss.JoinVertical(lipgloss.Left,
		"",
		successMsg,
		"",
		summary,
	)

	fmt.Println(output)
	return nil
}

func outputExportJSON(exportOutput string, decisionsCount, invariantsCount, constraintsCount, totalRules int) error {
	output := map[string]any{
		"exported_file":     exportOutput,
		"decisions_count":   decisionsCount,
		"invariants_count":  invariantsCount,
		"constraints_count": constraintsCount,
		"total_rules":       totalRules,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
