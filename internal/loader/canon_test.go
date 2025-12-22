package loader

import (
	"strings"
	"testing"

	"github.com/aze3ma/canon/internal/core"
)

func TestCanon_Validate_Valid(t *testing.T) {
	canon := &Canon{
		Decisions: []core.Decision{
			{
				ID:       "valid-decision",
				Summary:  "Valid decision",
				Severity: core.SeverityHard,
			},
		},
		Invariants: []core.Invariant{
			{
				ID:          "valid-invariant",
				Description: "Valid invariant",
				Severity:    core.SeveritySoft,
			},
		},
		Constraints: []core.Constraint{
			{
				ID:       "valid-constraint",
				Type:     "latency",
				Severity: core.SeverityHard,
				LimitMS:  100,
			},
		},
	}

	errs := canon.Validate()

	if errs.HasErrors() {
		t.Errorf("Expected no errors for valid canon, got %d errors: %v", len(errs), errs)
	}
}

func TestCanon_Validate_InvalidDecision(t *testing.T) {
	canon := &Canon{
		Decisions: []core.Decision{
			{
				// Missing ID and Summary
				Severity: core.SeverityHard,
			},
		},
	}

	errs := canon.Validate()

	if !errs.HasErrors() {
		t.Error("Expected errors for invalid decision, got none")
	}

	// Should have at least 2 errors (missing id and missing summary)
	if len(errs) < 2 {
		t.Errorf("Expected at least 2 errors, got %d", len(errs))
	}

	// Check that error fields are properly formatted
	if len(errs) > 0 && errs[0].Field != "decisions[0].id" && errs[0].Field != "decisions[0].summary" {
		t.Errorf("Expected error field to start with 'decisions[0].', got %q", errs[0].Field)
	}
}

func TestCanon_Validate_InvalidInvariant(t *testing.T) {
	canon := &Canon{
		Invariants: []core.Invariant{
			{
				// Missing ID and Description
				Severity: core.SeverityHard,
			},
		},
	}

	errs := canon.Validate()

	if !errs.HasErrors() {
		t.Error("Expected errors for invalid invariant, got none")
	}

	// Should have at least 2 errors (missing id and missing description)
	if len(errs) < 2 {
		t.Errorf("Expected at least 2 errors, got %d", len(errs))
	}

	// Check that error fields are properly formatted
	foundInvariantError := false
	for _, err := range errs {
		if err.Field == "invariants[0].id" || err.Field == "invariants[0].description" {
			foundInvariantError = true
			break
		}
	}
	if !foundInvariantError {
		t.Error("Expected error field to reference invariants[0]")
	}
}

func TestCanon_Validate_InvalidConstraint(t *testing.T) {
	canon := &Canon{
		Constraints: []core.Constraint{
			{
				// Missing ID and Type
				Severity: core.SeverityHard,
			},
		},
	}

	errs := canon.Validate()

	if !errs.HasErrors() {
		t.Error("Expected errors for invalid constraint, got none")
	}

	// Should have at least 2 errors (missing id and missing type)
	if len(errs) < 2 {
		t.Errorf("Expected at least 2 errors, got %d", len(errs))
	}

	// Check that error fields are properly formatted
	foundConstraintError := false
	for _, err := range errs {
		if err.Field == "constraints[0].id" || err.Field == "constraints[0].type" {
			foundConstraintError = true
			break
		}
	}
	if !foundConstraintError {
		t.Error("Expected error field to reference constraints[0]")
	}
}

func TestCanon_Validate_MultipleErrors(t *testing.T) {
	canon := &Canon{
		Decisions: []core.Decision{
			{ID: "valid", Summary: "Valid", Severity: core.SeverityHard},
			{Severity: core.SeverityHard}, // Invalid: missing ID and Summary
		},
		Invariants: []core.Invariant{
			{Severity: core.SeverityHard}, // Invalid: missing ID and Description
		},
		Constraints: []core.Constraint{
			{ID: "valid", Type: "latency", Severity: core.SeverityHard},
			{Severity: core.SeverityHard}, // Invalid: missing ID and Type
		},
	}

	errs := canon.Validate()

	if !errs.HasErrors() {
		t.Error("Expected errors for invalid canon, got none")
	}

	// Should have errors from all three invalid items
	// Decision[1]: 2 errors (missing id, summary)
	// Invariant[0]: 2 errors (missing id, description)
	// Constraint[1]: 2 errors (missing id, type)
	// Total: 6 errors
	if len(errs) < 6 {
		t.Errorf("Expected at least 6 errors, got %d: %v", len(errs), errs)
	}

	// Verify we have errors from all three types
	hasDecisionError := false
	hasInvariantError := false
	hasConstraintError := false

	for _, err := range errs {
		if strings.HasPrefix(err.Field, "decisions[") {
			hasDecisionError = true
		}
		if strings.HasPrefix(err.Field, "invariants[") {
			hasInvariantError = true
		}
		if strings.HasPrefix(err.Field, "constraints[") {
			hasConstraintError = true
		}
	}

	if !hasDecisionError {
		t.Error("Expected decision validation error")
	}
	if !hasInvariantError {
		t.Error("Expected invariant validation error")
	}
	if !hasConstraintError {
		t.Error("Expected constraint validation error")
	}
}

func TestCanon_Validate_EmptyCanon(t *testing.T) {
	canon := &Canon{}

	errs := canon.Validate()

	if errs.HasErrors() {
		t.Errorf("Expected no errors for empty canon, got %d errors: %v", len(errs), errs)
	}
}
