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

var listJSON bool

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVar(&listJSON, "json", false, "Output as JSON")
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all canonical rules",
	Long: `List displays all decisions, invariants, and constraints from .canon/

By default, output is human-readable. Use --json for machine-parseable output.`,
	RunE: runList,
}

func runList(cmd *cobra.Command, args []string) error {
	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		return fmt.Errorf("loading canon: %w", err)
	}

	if listJSON {
		return outputListJSON(canon)
	}

	return outputListHuman(canon)
}

func outputListHuman(c *loader.Canon) error {
	var sections []string

	// Decisions section
	decisionsHeader := ui.FormatSummary("Decisions", len(c.Decisions))
	decisionsTable := ui.RenderDecisionsTable(c.Decisions)
	sections = append(sections, decisionsHeader, decisionsTable)

	// Invariants section
	invariantsHeader := ui.FormatSummary("Invariants", len(c.Invariants))
	invariantsTable := ui.RenderInvariantsTable(c.Invariants)
	sections = append(sections, invariantsHeader, invariantsTable)

	// Constraints section
	constraintsHeader := ui.FormatSummary("Constraints", len(c.Constraints))
	constraintsTable := ui.RenderConstraintsTable(c.Constraints)
	sections = append(sections, constraintsHeader, constraintsTable)

	output := lipgloss.JoinVertical(lipgloss.Left, sections...)
	fmt.Println(output)
	fmt.Println()

	return nil
}

func outputListJSON(c *loader.Canon) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}
