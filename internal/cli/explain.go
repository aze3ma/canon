package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/aze3ma/canon/internal/core"
	"github.com/aze3ma/canon/internal/loader"
	"github.com/aze3ma/canon/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var explainJSON bool

func init() {
	rootCmd.AddCommand(explainCmd)
	explainCmd.Flags().BoolVar(&explainJSON, "json", false, "Output as JSON")
}

var explainCmd = &cobra.Command{
	Use:   "explain <id>",
	Short: "Show detailed information about a rule",
	Long: `Explain displays detailed information about a specific decision, invariant, or constraint.

The ID is searched across all three types. If found, full details are displayed.`,
	Args: cobra.ExactArgs(1),
	RunE: runExplain,
}

func runExplain(cmd *cobra.Command, args []string) error {
	id := args[0]

	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		return fmt.Errorf("loading canon: %w", err)
	}

	for _, d := range canon.Decisions {
		if d.ID == id {
			return explainDecision(d, explainJSON)
		}
	}

	for _, inv := range canon.Invariants {
		if inv.ID == id {
			return explainInvariant(inv, explainJSON)
		}
	}

	for _, cons := range canon.Constraints {
		if cons.ID == id {
			return explainConstraint(cons, explainJSON)
		}
	}

	return fmt.Errorf("rule '%s' not found", id)
}

func explainDecision(d core.Decision, asJSON bool) error {
	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(d)
	}

	var fields []string

	fields = append(fields, ui.FormatField("ID", d.ID))
	fields = append(fields, ui.FormatField("Type", "Decision"))
	fields = append(fields, ui.FormatField("Status", d.Status))

	severityValue := ui.SeverityStyle(d.Severity).Render(strings.ToUpper(string(d.Severity)))
	fields = append(fields, ui.FormatField("Severity", severityValue))

	fields = append(fields, ui.FormatField("Summary", d.Summary))

	if d.Rationale != "" {
		fields = append(fields, ui.FormatFieldMultiline("Rationale", d.Rationale))
	}

	if len(d.Scope) > 0 {
		fields = append(fields, ui.FormatField("Scope", fmt.Sprintf("%v", d.Scope)))
	}

	if len(d.Tags) > 0 {
		fields = append(fields, ui.FormatField("Tags", fmt.Sprintf("%v", d.Tags)))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	box := ui.InfoBox.Render(content)
	fmt.Println(box)
	fmt.Println()

	return nil
}

func explainInvariant(inv core.Invariant, asJSON bool) error {
	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(inv)
	}

	var fields []string

	fields = append(fields, ui.FormatField("ID", inv.ID))
	fields = append(fields, ui.FormatField("Type", "Invariant"))

	severityValue := ui.SeverityStyle(inv.Severity).Render(strings.ToUpper(string(inv.Severity)))
	fields = append(fields, ui.FormatField("Severity", severityValue))

	fields = append(fields, ui.FormatField("Description", inv.Description))

	if len(inv.Scope) > 0 {
		fields = append(fields, ui.FormatField("Scope", fmt.Sprintf("%v", inv.Scope)))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	box := ui.InfoBox.Render(content)
	fmt.Println(box)
	fmt.Println()

	return nil
}

func explainConstraint(cons core.Constraint, asJSON bool) error {
	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(cons)
	}

	var fields []string

	fields = append(fields, ui.FormatField("ID", cons.ID))
	fields = append(fields, ui.FormatField("Type", fmt.Sprintf("Constraint (%s)", cons.Type)))

	severityValue := ui.SeverityStyle(cons.Severity).Render(strings.ToUpper(string(cons.Severity)))
	fields = append(fields, ui.FormatField("Severity", severityValue))

	if cons.LimitMS > 0 {
		limitValue := ui.InfoStyle.Render(fmt.Sprintf("%dms", cons.LimitMS))
		fields = append(fields, ui.FormatField("Limit", limitValue))
	}

	if len(cons.Scope) > 0 {
		fields = append(fields, ui.FormatField("Scope", fmt.Sprintf("%v", cons.Scope)))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	box := ui.InfoBox.Render(content)
	fmt.Println(box)
	fmt.Println()

	return nil
}
