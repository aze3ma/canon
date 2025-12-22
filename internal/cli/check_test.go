package cli

import (
	"testing"

	"github.com/aze3ma/canon/internal/checker"
	"github.com/aze3ma/canon/internal/core"
)

func TestDetermineExitCode(t *testing.T) {
	tests := []struct {
		name     string
		findings []checker.Finding
		expected int
	}{
		{
			name:     "no findings",
			findings: []checker.Finding{},
			expected: 0,
		},
		{
			name: "hard violation",
			findings: []checker.Finding{
				{Severity: core.SeverityHard},
			},
			expected: 1,
		},
		{
			name: "soft warning",
			findings: []checker.Finding{
				{Severity: core.SeveritySoft},
			},
			expected: 2,
		},
		{
			name: "mixed violations - hard takes precedence",
			findings: []checker.Finding{
				{Severity: core.SeveritySoft},
				{Severity: core.SeverityHard},
			},
			expected: 1,
		},
		{
			name: "multiple soft warnings",
			findings: []checker.Finding{
				{Severity: core.SeveritySoft},
				{Severity: core.SeveritySoft},
			},
			expected: 2,
		},
		{
			name: "multiple hard violations",
			findings: []checker.Finding{
				{Severity: core.SeverityHard},
				{Severity: core.SeverityHard},
			},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineExitCode(tt.findings)
			if result != tt.expected {
				t.Errorf("determineExitCode() = %d, want %d", result, tt.expected)
			}
		})
	}
}
