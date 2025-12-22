package ui

import (
	"fmt"
	"strings"

	"github.com/aze3ma/canon/internal/checker"
	"github.com/aze3ma/canon/internal/core"
	"github.com/charmbracelet/lipgloss"
)

func FormatField(label string, value string) string {
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorHeader)
	return fmt.Sprintf("%s %s", labelStyle.Render(label+":"), value)
}

func FormatFieldMultiline(label string, value string) string {
	if value == "" {
		return ""
	}
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorHeader)
	valueStyle := lipgloss.NewStyle().Italic(true).Faint(true)
	return fmt.Sprintf("%s\n%s", labelStyle.Render(label+":"), valueStyle.Render(value))
}

func FormatFinding(f checker.Finding) string {
	var fields []string

	fields = append(fields, FormatField("Decision", f.ID))

	severityValue := SeverityStyle(f.Severity).Render(strings.ToUpper(string(f.Severity)))
	fields = append(fields, FormatField("Severity", severityValue))

	fields = append(fields, f.Message)

	if f.Rationale != "" {
		fields = append(fields, FormatFieldMultiline("Rationale", f.Rationale))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, fields...)
	box := SeverityBox(f.Severity)

	return box.Render(content)
}

func FormatFindings(findings []checker.Finding) string {
	if len(findings) == 0 {
		return SuccessBox.Render(SuccessMessage("No canon violations detected"))
	}

	hasHard := false
	for _, f := range findings {
		if f.Severity == core.SeverityHard {
			hasHard = true
			break
		}
	}

	var header string
	if hasHard {
		header = ErrorBox.BorderForeground(ColorHard).Render(
			HardStyle.Render("❌ Canon violation detected"),
		)
	} else {
		header = WarningBox.BorderForeground(ColorSoft).Render(
			SoftStyle.Render("⚠️  Canon warnings detected"),
		)
	}

	var renderedFindings []string
	for _, f := range findings {
		renderedFindings = append(renderedFindings, FormatFinding(f))
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		lipgloss.JoinVertical(lipgloss.Left, renderedFindings...),
	)
}

func FormatSummary(label string, count int) string {
	countStyle := lipgloss.NewStyle().Bold(true).Foreground(ColorHeader)
	return fmt.Sprintf("%s (%s)", label, countStyle.Render(fmt.Sprintf("%d", count)))
}

// SuccessMessage formats a success message with checkmark emoji.
func SuccessMessage(message string) string {
	return SuccessStyle.Render("✓") + " " + message
}

// ErrorMessage formats an error message with X emoji.
func ErrorMessage(message string) string {
	return HardStyle.Render("✗") + " " + message
}

// WarningMessage formats a warning message with warning emoji.
func WarningMessage(message string) string {
	return SoftStyle.Render("⚠") + " " + message
}
