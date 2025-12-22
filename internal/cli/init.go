package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/aze3ma/canon/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var initJSON bool

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().BoolVar(&initJSON, "json", false, "Output as JSON")
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize .canon/ directory structure",
	Long: `Initialize creates the .canon/ directory structure in the current directory.

This includes:
  - .canon/canon.json (metadata)
  - .canon/decisions/ (architectural decisions)
  - .canon/invariants/ (rules that must never be broken)
  - .canon/constraints/ (guiding limits)

An example decision file is created to demonstrate the format.`,
	RunE: runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	if _, err := os.Stat(canonDir); err == nil {
		return fmt.Errorf("%s/ directory already exists", canonDir)
	}

	if err := os.Mkdir(canonDir, 0755); err != nil {
		return fmt.Errorf("creating %s/: %w", canonDir, err)
	}

	createdDirs := []string{"decisions", "invariants", "constraints"}
	for _, dir := range createdDirs {
		if err := os.Mkdir(filepath.Join(canonDir, dir), 0755); err != nil {
			return fmt.Errorf("creating %s/: %w", dir, err)
		}
	}

	metadata := map[string]any{
		"version":    1,
		"created_at": time.Now().Format("2006-01-02"),
		"owner":      "architecture-team",
	}

	metadataJSON, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling metadata: %w", err)
	}

	if err := os.WriteFile(filepath.Join(canonDir, "canon.json"), metadataJSON, 0644); err != nil {
		return fmt.Errorf("writing canon.json: %w", err)
	}

	exampleDecision := map[string]any{
		"id":        "example-decision",
		"status":    "accepted",
		"summary":   "Example architectural decision",
		"rationale": "This is an example to demonstrate the decision format",
		"severity":  "soft",
		"scope":     []string{"example"},
		"tags":      []string{"example"},
	}

	exampleJSON, err := json.MarshalIndent(exampleDecision, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling example: %w", err)
	}

	examplePath := filepath.Join(canonDir, "decisions", "example-decision.json")
	if err := os.WriteFile(examplePath, exampleJSON, 0644); err != nil {
		return fmt.Errorf("writing example: %w", err)
	}

	createdFiles := []string{"canon.json", "decisions/example-decision.json"}

	if initJSON {
		return outputInitJSON(canonDir, createdDirs, createdFiles)
	}
	return outputInitHuman(canonDir, createdDirs, createdFiles)
}

func outputInitHuman(canonDir string, createdDirs, createdFiles []string) error {
	// Success message
	successMsg := ui.SuccessMessage(fmt.Sprintf("Initialized Canon in %s/", canonDir))

	// Created files list
	createdList := lipgloss.JoinVertical(lipgloss.Left,
		"Created:",
		ui.DimmedStyle.Render(fmt.Sprintf("  %s/canon.json", canonDir)),
		ui.DimmedStyle.Render(fmt.Sprintf("  %s/decisions/", canonDir)),
		ui.DimmedStyle.Render(fmt.Sprintf("  %s/invariants/", canonDir)),
		ui.DimmedStyle.Render(fmt.Sprintf("  %s/constraints/", canonDir)),
		ui.DimmedStyle.Render(fmt.Sprintf("  %s/decisions/example-decision.json", canonDir)),
	)

	// Next steps
	nextSteps := lipgloss.JoinVertical(lipgloss.Left,
		"Next steps:",
		"  1. Edit or remove the example decision",
		"  2. Add your architectural decisions to decisions/",
		"  3. Run 'canon list' to see all rules",
	)
	nextStepsBox := ui.InfoBox.Render(nextSteps)

	output := lipgloss.JoinVertical(lipgloss.Left,
		"",
		successMsg,
		"",
		createdList,
		"",
		nextStepsBox,
	)

	fmt.Println(output)
	return nil
}

func outputInitJSON(canonDir string, createdDirs, createdFiles []string) error {
	output := map[string]any{
		"canon_dir":     canonDir,
		"created_dirs":  createdDirs,
		"created_files": createdFiles,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
