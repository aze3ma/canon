package core

import (
	"encoding/json"
	"testing"
)

func TestDecisionJSONSerialization(t *testing.T) {
	// Test that Decision can be marshaled and unmarshaled correctly
	original := Decision{
		ID:        "async-order-processing",
		Status:    "accepted",
		Summary:   "Orders are processed asynchronously via events",
		Rationale: "Scalability and fault isolation under peak load",
		Severity:  SeverityHard,
		Scope:     []string{"order-service"},
		Tags:      []string{"architecture", "messaging"},
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal decision: %v", err)
	}

	// Verify the JSON contains lowercase "severity"
	jsonStr := string(data)
	if !contains(jsonStr, `"severity":"hard"`) {
		t.Errorf("JSON should contain lowercase 'severity', got: %s", jsonStr)
	}

	// Unmarshal back
	var decoded Decision
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal decision: %v", err)
	}

	// Verify fields match
	if decoded.ID != original.ID {
		t.Errorf("ID mismatch: got %q, want %q", decoded.ID, original.ID)
	}
	if decoded.Severity != original.Severity {
		t.Errorf("Severity mismatch: got %q, want %q", decoded.Severity, original.Severity)
	}
}

func TestDecisionUnmarshalFromFile(t *testing.T) {
	// Test unmarshaling from a JSON file with lowercase "severity"
	jsonData := `{
		"id": "test-decision",
		"status": "accepted",
		"summary": "Test summary",
		"rationale": "Test rationale",
		"severity": "hard",
		"scope": ["test"],
		"tags": ["test-tag"]
	}`

	var decision Decision
	if err := json.Unmarshal([]byte(jsonData), &decision); err != nil {
		t.Fatalf("failed to unmarshal decision: %v", err)
	}

	if decision.Severity != SeverityHard {
		t.Errorf("Severity mismatch: got %q, want %q", decision.Severity, SeverityHard)
	}
}

func TestDecision_Validate(t *testing.T) {
	tests := []struct {
		name     string
		decision Decision
		wantErrs int
	}{
		{
			name: "valid decision",
			decision: Decision{
				ID:       "test-id",
				Summary:  "Test summary",
				Severity: SeverityHard,
			},
			wantErrs: 0,
		},
		{
			name: "missing id",
			decision: Decision{
				Summary:  "Test summary",
				Severity: SeverityHard,
			},
			wantErrs: 1,
		},
		{
			name: "missing summary",
			decision: Decision{
				ID:       "test-id",
				Severity: SeverityHard,
			},
			wantErrs: 1,
		},
		{
			name: "invalid severity",
			decision: Decision{
				ID:       "test-id",
				Summary:  "Test summary",
				Severity: Severity("invalid"),
			},
			wantErrs: 1,
		},
		{
			name: "empty severity",
			decision: Decision{
				ID:       "test-id",
				Summary:  "Test summary",
				Severity: "",
			},
			wantErrs: 1,
		},
		{
			name:     "all fields missing",
			decision: Decision{},
			wantErrs: 3, // missing id, missing summary, empty severity
		},
		{
			name: "multiple errors",
			decision: Decision{
				Severity: Severity("wrong"),
			},
			wantErrs: 3, // missing id, missing summary, invalid severity
		},
		{
			name: "valid with optional fields",
			decision: Decision{
				ID:        "test-id",
				Summary:   "Test summary",
				Severity:  SeveritySoft,
				Status:    "accepted",
				Rationale: "Some rationale",
				Scope:     []string{"test-scope"},
				Tags:      []string{"tag1", "tag2"},
			},
			wantErrs: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := tt.decision.Validate()

			if len(errs) != tt.wantErrs {
				t.Errorf("got %d errors, want %d\nErrors: %v", len(errs), tt.wantErrs, errs)
			}

			// Verify errors have required fields
			for _, err := range errs {
				if err.Field == "" {
					t.Errorf("validation error missing Field: %+v", err)
				}
				if err.Message == "" {
					t.Errorf("validation error missing Message: %+v", err)
				}
			}
		})
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
