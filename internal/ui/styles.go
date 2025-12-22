package ui

import (
	"github.com/aze3ma/canon/internal/core"
	"github.com/charmbracelet/lipgloss"
)

var (
	ColorSuccess = lipgloss.AdaptiveColor{Light: "#00D787", Dark: "#00D787"}
	ColorHard    = lipgloss.AdaptiveColor{Light: "#ff005d", Dark: "#ff005d"}
	ColorSoft    = lipgloss.AdaptiveColor{Light: "#FFB627", Dark: "#FFB627"}
	ColorInfo    = lipgloss.AdaptiveColor{Light: "#00C9FF", Dark: "#00C9FF"}
	ColorHeader  = lipgloss.AdaptiveColor{Light: "#B967FF", Dark: "#B967FF"}

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHeader).
			MarginBottom(1).
			PaddingLeft(2)

	SuccessStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSuccess)

	HardStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHard)

	SoftStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSoft)

	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorInfo)

	DimmedStyle = lipgloss.NewStyle().
			Faint(true)

	SuccessBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSuccess).
			Padding(1, 2)

	ErrorBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorHard).
			Padding(1, 2)

	WarningBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSoft).
			Padding(1, 2)

	InfoBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorInfo).
		Padding(1, 2)
)

func SeverityStyle(s core.Severity) lipgloss.Style {
	switch s {
	case core.SeverityHard:
		return HardStyle
	case core.SeveritySoft:
		return SoftStyle
	default:
		return lipgloss.NewStyle()
	}
}

func SeverityBox(s core.Severity) lipgloss.Style {
	switch s {
	case core.SeverityHard:
		return ErrorBox
	case core.SeveritySoft:
		return WarningBox
	default:
		return lipgloss.NewStyle()
	}
}
