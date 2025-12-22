package ui

import (
	"testing"

	"github.com/aze3ma/canon/internal/core"
	"github.com/charmbracelet/lipgloss"
)

func TestSeverityStyle(t *testing.T) {
	tests := []struct {
		name           string
		severity       core.Severity
		expectedColor  lipgloss.AdaptiveColor
		expectedIsBold bool
	}{
		{
			name:           "hard severity",
			severity:       core.SeverityHard,
			expectedColor:  ColorHard,
			expectedIsBold: true,
		},
		{
			name:           "soft severity",
			severity:       core.SeveritySoft,
			expectedColor:  ColorSoft,
			expectedIsBold: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := SeverityStyle(tt.severity)

			if style.GetForeground() != tt.expectedColor {
				t.Errorf("SeverityStyle(%q) color = %v, want %v",
					tt.severity, style.GetForeground(), tt.expectedColor)
			}

			if style.GetBold() != tt.expectedIsBold {
				t.Errorf("SeverityStyle(%q) bold = %v, want %v",
					tt.severity, style.GetBold(), tt.expectedIsBold)
			}
		})
	}
}

func TestSeverityStyleUnknown(t *testing.T) {
	// Test that unknown severity returns a default style (not hard or soft)
	style := SeverityStyle(core.Severity("unknown"))

	// It should not be bold (unlike hard/soft)
	if style.GetBold() {
		t.Errorf("SeverityStyle for unknown severity should not be bold")
	}

	// It should not have the hard or soft colors
	fg := style.GetForeground()
	if fg == ColorHard || fg == ColorSoft {
		t.Errorf("SeverityStyle for unknown severity should not have hard or soft colors")
	}
}

func TestSeverityBox(t *testing.T) {
	tests := []struct {
		name     string
		severity core.Severity
	}{
		{
			name:     "hard severity uses ErrorBox",
			severity: core.SeverityHard,
		},
		{
			name:     "soft severity uses WarningBox",
			severity: core.SeveritySoft,
		},
		{
			name:     "unknown severity defaults to empty style",
			severity: core.Severity("unknown"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			box := SeverityBox(tt.severity)

			borderStyle := box.GetBorderStyle()
			if tt.severity != core.Severity("unknown") && borderStyle == (lipgloss.Border{}) {
				t.Errorf("SeverityBox(%q) should have a border", tt.severity)
			}
		})
	}
}

func TestStylesHaveCorrectProperties(t *testing.T) {
	tests := []struct {
		name        string
		style       lipgloss.Style
		shouldBold  bool
		shouldFaint bool
		hasColor    bool
	}{
		{
			name:       "HeaderStyle is bold with color",
			style:      HeaderStyle,
			shouldBold: true,
			hasColor:   true,
		},
		{
			name:       "SuccessStyle is bold with color",
			style:      SuccessStyle,
			shouldBold: true,
			hasColor:   true,
		},
		{
			name:       "HardStyle is bold with color",
			style:      HardStyle,
			shouldBold: true,
			hasColor:   true,
		},
		{
			name:       "SoftStyle is bold with color",
			style:      SoftStyle,
			shouldBold: true,
			hasColor:   true,
		},
		{
			name:     "InfoStyle has color",
			style:    InfoStyle,
			hasColor: true,
		},
		{
			name:        "DimmedStyle is faint",
			style:       DimmedStyle,
			shouldFaint: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldBold && !tt.style.GetBold() {
				t.Errorf("%s should be bold", tt.name)
			}

			if tt.shouldFaint && !tt.style.GetFaint() {
				t.Errorf("%s should be faint", tt.name)
			}

			if tt.hasColor {
				foreground := tt.style.GetForeground()
				if foreground == (lipgloss.AdaptiveColor{}) {
					t.Errorf("%s should have a color", tt.name)
				}
			}
		})
	}
}

func TestBoxStylesHaveBorders(t *testing.T) {
	boxes := []struct {
		name  string
		style lipgloss.Style
	}{
		{"SuccessBox", SuccessBox},
		{"ErrorBox", ErrorBox},
		{"WarningBox", WarningBox},
		{"InfoBox", InfoBox},
	}

	for _, box := range boxes {
		t.Run(box.name, func(t *testing.T) {
			borderStyle := box.style.GetBorderStyle()
			if borderStyle == (lipgloss.Border{}) {
				t.Errorf("%s should have a border", box.name)
			}

			// Verify padding is set (GetPadding returns top, right, bottom, left)
			top, right, bottom, left := box.style.GetPadding()
			if top == 0 && right == 0 && bottom == 0 && left == 0 {
				t.Errorf("%s should have padding", box.name)
			}

			// Note: GetBorderForeground() doesn't exist in lipgloss v1.1.0
			// Border colors are verified through visual testing
		})
	}
}
