package ui

import (
	"fmt"
	"strings"

	"github.com/aze3ma/canon/internal/core"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

const TableWidth = 100

// TableConfig defines how to render a specific table type.
type TableConfig struct {
	Headers     []string
	BorderColor lipgloss.AdaptiveColor
	Rows        [][]string
	SeverityCol int                    // Which column has severity (-1 if none)
	Severities  []core.Severity        // Severity for each row (if applicable)
	SpecialCols map[int]lipgloss.Style // Special styling for specific columns
}

// RenderTable creates a styled table based on configuration.
func RenderTable(config TableConfig) string {
	if len(config.Rows) == 0 {
		return DimmedStyle.Render("  (none)")
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(config.BorderColor)).
		StyleFunc(makeStyleFunc(config)).
		Headers(config.Headers...).
		Width(TableWidth)

	for _, row := range config.Rows {
		t.Row(row...)
	}

	return t.Render()
}

// makeStyleFunc creates a StyleFunc based on table configuration.
func makeStyleFunc(config TableConfig) func(row, col int) lipgloss.Style {
	return func(row, col int) lipgloss.Style {
		// Default style for data rows (lipgloss handles headers separately)
		style := lipgloss.NewStyle().Bold(false).Align(lipgloss.Left)

		// Apply severity styling if this is the severity column
		if config.SeverityCol >= 0 && col == config.SeverityCol {
			if row >= 0 && row < len(config.Severities) {
				severityStyle := SeverityStyle(config.Severities[row])
				// Preserve all style properties including background
				style = lipgloss.NewStyle().
					Bold(severityStyle.GetBold()).
					Foreground(severityStyle.GetForeground()).
					Background(severityStyle.GetBackground()).
					Align(lipgloss.Left)
			}
		}

		// Apply special column styles
		if specialStyle, ok := config.SpecialCols[col]; ok {
			if row >= 0 && row < len(config.Rows) {
				style = lipgloss.NewStyle().
					Foreground(specialStyle.GetForeground()).
					Align(lipgloss.Left)
			}
		}

		return style
	}
}

func RenderDecisionsTable(decisions []core.Decision) string {
	if len(decisions) == 0 {
		return DimmedStyle.Render("  (none)")
	}

	severities := make([]core.Severity, len(decisions))
	rows := make([][]string, len(decisions))

	for i, d := range decisions {
		severities[i] = d.Severity
		rows[i] = []string{d.ID, strings.ToUpper(string(d.Severity)), d.Summary}
	}

	return RenderTable(TableConfig{
		Headers:     []string{"ID", "SEVERITY", "SUMMARY"},
		BorderColor: ColorHeader,
		Rows:        rows,
		SeverityCol: 1,
		Severities:  severities,
	})
}

func RenderInvariantsTable(invariants []core.Invariant) string {
	if len(invariants) == 0 {
		return DimmedStyle.Render("  (none)")
	}

	severities := make([]core.Severity, len(invariants))
	rows := make([][]string, len(invariants))

	for i, inv := range invariants {
		severities[i] = inv.Severity
		rows[i] = []string{inv.ID, strings.ToUpper(string(inv.Severity)), inv.Description}
	}

	return RenderTable(TableConfig{
		Headers:     []string{"ID", "SEVERITY", "DESCRIPTION"},
		BorderColor: ColorInfo,
		Rows:        rows,
		SeverityCol: 1,
		Severities:  severities,
	})
}

func RenderConstraintsTable(constraints []core.Constraint) string {
	if len(constraints) == 0 {
		return DimmedStyle.Render("  (none)")
	}

	severities := make([]core.Severity, len(constraints))
	rows := make([][]string, len(constraints))
	specialCols := make(map[int]lipgloss.Style)

	// Mark column 3 (LIMIT) as special for styling
	for i, cons := range constraints {
		severities[i] = cons.Severity
		limitInfo := "-"
		if cons.LimitMS > 0 {
			limitInfo = fmt.Sprintf("%dms", cons.LimitMS)
			specialCols[3] = InfoStyle
		}
		rows[i] = []string{cons.ID, strings.ToUpper(string(cons.Severity)), cons.Type, limitInfo}
	}

	return RenderTable(TableConfig{
		Headers:     []string{"ID", "SEVERITY", "TYPE", "LIMIT"},
		BorderColor: ColorSoft,
		Rows:        rows,
		SeverityCol: 1,
		Severities:  severities,
		SpecialCols: specialCols,
	})
}
