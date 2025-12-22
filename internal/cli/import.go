package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aze3ma/canon/internal/loader"
	"github.com/aze3ma/canon/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	importInput     string
	importOverwrite bool
	importJSON      bool
)

func init() {
	rootCmd.AddCommand(importCmd)
	importCmd.Flags().StringVarP(&importInput, "input", "i", "", "Input file path (required)")
	importCmd.Flags().BoolVar(&importOverwrite, "overwrite", false, "Overwrite existing files")
	importCmd.Flags().BoolVar(&importJSON, "json", false, "Output as JSON")
	if err := importCmd.MarkFlagRequired("input"); err != nil {
		panic(err)
	}
}

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import canonical rules from a JSON file",
	Long: `Import decisions, invariants, and constraints from a JSON file.

The canon directory must already exist (run 'canon init' first).

By default, import will NOT overwrite existing files. Use --overwrite to replace them.`,
	Example: `  # Import from a backup file
  canon import -i canon-export.json

  # Import and overwrite existing files
  canon import -i backup.json --overwrite`,
	RunE: runImport,
}

func runImport(cmd *cobra.Command, args []string) error {
	if _, err := os.Stat(canonDir); os.IsNotExist(err) {
		return fmt.Errorf("%s/ directory does not exist. Run 'canon init' first", canonDir)
	}

	file, err := os.Open(importInput)
	if err != nil {
		return fmt.Errorf("opening input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	var canon loader.Canon
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&canon); err != nil {
		return fmt.Errorf("decoding canon: %w", err)
	}

	// Validate all loaded items
	for i, d := range canon.Decisions {
		if errs := (&d).Validate(); errs.HasErrors() {
			return fmt.Errorf("invalid decision at index %d: %w", i, errs)
		}
	}
	for i, inv := range canon.Invariants {
		if errs := (&inv).Validate(); errs.HasErrors() {
			return fmt.Errorf("invalid invariant at index %d: %w", i, errs)
		}
	}
	for i, cons := range canon.Constraints {
		if errs := (&cons).Validate(); errs.HasErrors() {
			return fmt.Errorf("invalid constraint at index %d: %w", i, errs)
		}
	}

	imported := 0
	skipped := 0
	decisionsImported := 0
	invariantsImported := 0
	constraintsImported := 0

	for _, d := range canon.Decisions {
		path := filepath.Join(canonDir, "decisions", d.ID+".json")
		if err := writeCanonFile(path, d, importOverwrite); err != nil {
			if err == errFileExists {
				skipped++
				continue
			}
			return err
		}
		imported++
		decisionsImported++
	}

	for _, inv := range canon.Invariants {
		path := filepath.Join(canonDir, "invariants", inv.ID+".json")
		if err := writeCanonFile(path, inv, importOverwrite); err != nil {
			if err == errFileExists {
				skipped++
				continue
			}
			return err
		}
		imported++
		invariantsImported++
	}

	for _, cons := range canon.Constraints {
		path := filepath.Join(canonDir, "constraints", cons.ID+".json")
		if err := writeCanonFile(path, cons, importOverwrite); err != nil {
			if err == errFileExists {
				skipped++
				continue
			}
			return err
		}
		imported++
		constraintsImported++
	}

	if importJSON {
		return outputImportJSON(importInput, decisionsImported, invariantsImported, constraintsImported, imported, skipped)
	}
	return outputImportHuman(imported, skipped)
}

func outputImportHuman(imported, skipped int) error {
	// Success message
	successMsg := ui.SuccessMessage("Import complete")

	// Import summary
	var summaryLines []string
	summaryLines = append(summaryLines, fmt.Sprintf("Imported: %s files", ui.HeaderStyle.Render(fmt.Sprintf("%d", imported))))
	if skipped > 0 {
		skippedMsg := fmt.Sprintf("Skipped:  %s files (already exist, use --overwrite to replace)", ui.HeaderStyle.Render(fmt.Sprintf("%d", skipped)))
		summaryLines = append(summaryLines, ui.DimmedStyle.Render(skippedMsg))
	}

	summary := lipgloss.JoinVertical(lipgloss.Left, summaryLines...)

	output := lipgloss.JoinVertical(lipgloss.Left,
		"",
		successMsg,
		"",
		summary,
	)

	fmt.Println(output)
	return nil
}

func outputImportJSON(importInput string, decisionsImported, invariantsImported, constraintsImported, totalImported, skipped int) error {
	output := map[string]any{
		"imported_file":        importInput,
		"decisions_imported":   decisionsImported,
		"invariants_imported":  invariantsImported,
		"constraints_imported": constraintsImported,
		"total_imported":       totalImported,
		"files_created":        totalImported,
		"files_skipped":        skipped,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

var errFileExists = fmt.Errorf("file exists")

func writeCanonFile(path string, data any, overwrite bool) error {
	if !overwrite {
		if _, err := os.Stat(path); err == nil {
			return errFileExists
		}
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}

	return nil
}
