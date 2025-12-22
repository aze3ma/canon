package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInvariant_Validate(t *testing.T) {
	tests := []struct {
		name      string
		invariant Invariant
		wantError bool
	}{
		{
			name: "valid invariant",
			invariant: Invariant{
				ID:          "i1",
				Description: "API must be stateless",
				Scope:       []string{"api"},
				Severity:    SeverityHard,
			},
			wantError: false,
		},
		{
			name: "missing ID",
			invariant: Invariant{
				Description: "API must be stateless",
				Severity:    SeverityHard,
			},
			wantError: true,
		},
		{
			name: "missing description",
			invariant: Invariant{
				ID:       "i1",
				Severity: SeverityHard,
			},
			wantError: true,
		},
		{
			name: "invalid severity",
			invariant: Invariant{
				ID:          "i1",
				Description: "API must be stateless",
				Severity:    Severity("invalid"),
			},
			wantError: true,
		},
		{
			name: "soft severity",
			invariant: Invariant{
				ID:          "i1",
				Description: "API should be stateless",
				Severity:    SeveritySoft,
			},
			wantError: false,
		},
		{
			name: "empty scope",
			invariant: Invariant{
				ID:          "i1",
				Description: "API must be stateless",
				Severity:    SeverityHard,
				Scope:       []string{},
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.invariant.Validate()
			hasError := errs.HasErrors()

			if hasError != tt.wantError {
				t.Errorf("Validate() hasError = %v, want %v. Errors: %v", hasError, tt.wantError, errs)
			}
		})
	}
}

func TestInvariant_JSON(t *testing.T) {
	invariant := Invariant{
		ID:          "test-invariant",
		Description: "API must be stateless",
		Scope:       []string{"api", "backend"},
		Severity:    SeverityHard,
	}

	jsonData, err := json.Marshal(invariant)
	if err != nil {
		t.Fatalf("Failed to marshal invariant: %v", err)
	}

	var unmarshaled Invariant
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal invariant: %v", err)
	}

	if unmarshaled.ID != invariant.ID {
		t.Errorf("ID mismatch: got %q, want %q", unmarshaled.ID, invariant.ID)
	}
	if unmarshaled.Description != invariant.Description {
		t.Errorf("Description mismatch: got %q, want %q", unmarshaled.Description, invariant.Description)
	}
	if unmarshaled.Severity != invariant.Severity {
		t.Errorf("Severity mismatch: got %q, want %q", unmarshaled.Severity, invariant.Severity)
	}

	// Check JSON contains expected fields
	jsonStr := string(jsonData)
	if !strings.Contains(jsonStr, `"id":"test-invariant"`) {
		t.Error("JSON missing id field")
	}
	if !strings.Contains(jsonStr, `"description":"API must be stateless"`) {
		t.Error("JSON missing description field")
	}
	if !strings.Contains(jsonStr, `"severity":"hard"`) {
		t.Error("JSON missing severity field")
	}
}
