package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConstraint_Validate(t *testing.T) {
	tests := []struct {
		name       string
		constraint Constraint
		wantError  bool
	}{
		{
			name: "valid constraint",
			constraint: Constraint{
				ID:       "c1",
				Type:     "latency",
				LimitMS:  100,
				Scope:    []string{"api"},
				Severity: SeverityHard,
			},
			wantError: false,
		},
		{
			name: "missing ID",
			constraint: Constraint{
				Type:     "latency",
				Severity: SeverityHard,
			},
			wantError: true,
		},
		{
			name: "missing type",
			constraint: Constraint{
				ID:       "c1",
				Severity: SeverityHard,
			},
			wantError: true,
		},
		{
			name: "invalid severity",
			constraint: Constraint{
				ID:       "c1",
				Type:     "latency",
				Severity: Severity("invalid"),
			},
			wantError: true,
		},
		{
			name: "soft severity",
			constraint: Constraint{
				ID:       "c1",
				Type:     "latency",
				Severity: SeveritySoft,
			},
			wantError: false,
		},
		{
			name: "empty scope",
			constraint: Constraint{
				ID:       "c1",
				Type:     "latency",
				Severity: SeverityHard,
				Scope:    []string{},
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.constraint.Validate()
			hasError := errs.HasErrors()

			if hasError != tt.wantError {
				t.Errorf("Validate() hasError = %v, want %v. Errors: %v", hasError, tt.wantError, errs)
			}
		})
	}
}

func TestConstraint_JSON(t *testing.T) {
	constraint := Constraint{
		ID:       "test-constraint",
		Type:     "latency",
		LimitMS:  200,
		Scope:    []string{"api", "db"},
		Severity: SeverityHard,
	}

	jsonData, err := json.Marshal(constraint)
	if err != nil {
		t.Fatalf("Failed to marshal constraint: %v", err)
	}

	var unmarshaled Constraint
	if err := json.Unmarshal(jsonData, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal constraint: %v", err)
	}

	if unmarshaled.ID != constraint.ID {
		t.Errorf("ID mismatch: got %q, want %q", unmarshaled.ID, constraint.ID)
	}
	if unmarshaled.Type != constraint.Type {
		t.Errorf("Type mismatch: got %q, want %q", unmarshaled.Type, constraint.Type)
	}
	if unmarshaled.LimitMS != constraint.LimitMS {
		t.Errorf("LimitMS mismatch: got %d, want %d", unmarshaled.LimitMS, constraint.LimitMS)
	}
	if unmarshaled.Severity != constraint.Severity {
		t.Errorf("Severity mismatch: got %q, want %q", unmarshaled.Severity, constraint.Severity)
	}

	// Check JSON contains expected fields
	jsonStr := string(jsonData)
	if !strings.Contains(jsonStr, `"id":"test-constraint"`) {
		t.Error("JSON missing id field")
	}
	if !strings.Contains(jsonStr, `"type":"latency"`) {
		t.Error("JSON missing type field")
	}
	if !strings.Contains(jsonStr, `"limit_ms":200`) {
		t.Error("JSON missing limit_ms field")
	}
	if !strings.Contains(jsonStr, `"severity":"hard"`) {
		t.Error("JSON missing severity field")
	}
}
