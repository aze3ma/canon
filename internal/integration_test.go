package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aze3ma/canon/internal/checker"
	"github.com/aze3ma/canon/internal/core"
	"github.com/aze3ma/canon/internal/loader"
)

// TestFullWorkflow tests the complete workflow:
// 1. Create .canon/ structure
// 2. Add decision, invariant, constraint files
// 3. Load canon
// 4. Validate canon
// 5. Check against change descriptions
func TestFullWorkflow(t *testing.T) {
	// Create temporary directory
	tmpDir := t.TempDir()
	canonDir := filepath.Join(tmpDir, ".canon")

	// Step 1: Create .canon/ structure
	if err := os.MkdirAll(filepath.Join(canonDir, "decisions"), 0755); err != nil {
		t.Fatalf("failed to create decisions directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(canonDir, "invariants"), 0755); err != nil {
		t.Fatalf("failed to create invariants directory: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(canonDir, "constraints"), 0755); err != nil {
		t.Fatalf("failed to create constraints directory: %v", err)
	}

	// Step 2: Create canon.json metadata
	metadata := loader.Metadata{
		Version:   1,
		CreatedAt: "2025-12-22",
		Owner:     "integration-test",
	}
	metadataJSON, _ := json.MarshalIndent(metadata, "", "  ")
	if err := os.WriteFile(filepath.Join(canonDir, "canon.json"), metadataJSON, 0644); err != nil {
		t.Fatalf("failed to write canon.json: %v", err)
	}

	// Step 3: Add a decision
	decision := core.Decision{
		ID:        "no-sync-processing",
		Status:    "accepted",
		Summary:   "All order processing must be asynchronous",
		Rationale: "Synchronous processing blocks threads and doesn't scale",
		Severity:  core.SeverityHard,
		Scope:     []string{"orders"},
		Tags:      []string{"async", "scalability", "synchronous"},
	}
	decisionJSON, _ := json.MarshalIndent(decision, "", "  ")
	if err := os.WriteFile(filepath.Join(canonDir, "decisions", "no-sync-processing.json"), decisionJSON, 0644); err != nil {
		t.Fatalf("failed to write decision file: %v", err)
	}

	// Step 4: Add an invariant
	invariant := core.Invariant{
		ID:          "auth-required",
		Description: "All API endpoints must require authentication",
		Severity:    core.SeverityHard,
		Scope:       []string{"api", "security"},
	}
	invariantJSON, _ := json.MarshalIndent(invariant, "", "  ")
	if err := os.WriteFile(filepath.Join(canonDir, "invariants", "auth-required.json"), invariantJSON, 0644); err != nil {
		t.Fatalf("failed to write invariant file: %v", err)
	}

	// Step 5: Add a constraint
	constraint := core.Constraint{
		ID:       "api-latency",
		Type:     "latency",
		Severity: core.SeverityHard,
		LimitMS:  200,
		Scope:    []string{"api"},
	}
	constraintJSON, _ := json.MarshalIndent(constraint, "", "  ")
	if err := os.WriteFile(filepath.Join(canonDir, "constraints", "api-latency.json"), constraintJSON, 0644); err != nil {
		t.Fatalf("failed to write constraint file: %v", err)
	}

	// Step 6: Load canon
	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		t.Fatalf("failed to load canon: %v", err)
	}

	// Step 7: Verify loaded data
	if len(canon.Decisions) != 1 {
		t.Errorf("expected 1 decision, got %d", len(canon.Decisions))
	}
	if len(canon.Invariants) != 1 {
		t.Errorf("expected 1 invariant, got %d", len(canon.Invariants))
	}
	if len(canon.Constraints) != 1 {
		t.Errorf("expected 1 constraint, got %d", len(canon.Constraints))
	}

	// Step 8: Validate canon
	if errs := canon.Validate(); errs.HasErrors() {
		t.Errorf("canon validation failed: %v", errs)
	}

	// Step 9: Check against various change descriptions
	testCases := []struct {
		change       string
		shouldMatch  bool
		expectedType string // "decision", "invariant", "constraint"
	}{
		{
			change:       "Make order processing synchronous",
			shouldMatch:  true,
			expectedType: "decision",
		},
		{
			change:       "Add public API endpoint without auth",
			shouldMatch:  true,
			expectedType: "invariant",
		},
		{
			change:       "Increase API latency to 500ms",
			shouldMatch:  true,
			expectedType: "constraint",
		},
		{
			change:       "Refactor database connection pool",
			shouldMatch:  false,
			expectedType: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.change, func(t *testing.T) {
			findings, err := checker.Check(tc.change, canon)
			if err != nil {
				t.Fatalf("check failed: %v", err)
			}

			if tc.shouldMatch && len(findings) == 0 {
				t.Errorf("expected findings for %q, got none", tc.change)
			}
			if !tc.shouldMatch && len(findings) > 0 {
				t.Errorf("expected no findings for %q, got %d", tc.change, len(findings))
			}

			// Verify finding type if match expected
			if tc.shouldMatch && len(findings) > 0 {
				// Just verify we got a finding with correct severity
				if findings[0].Severity != core.SeverityHard {
					t.Errorf("expected hard severity, got %s", findings[0].Severity)
				}
			}
		})
	}
}

// TestLoadCanonWithMissingDirectory verifies graceful handling of missing .canon/
func TestLoadCanonWithMissingDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	canonDir := filepath.Join(tmpDir, "nonexistent")

	canon, err := loader.LoadCanon(canonDir)
	if err != nil {
		t.Fatalf("expected no error for missing directory, got: %v", err)
	}

	// Should return empty canon
	if len(canon.Decisions) != 0 {
		t.Errorf("expected 0 decisions, got %d", len(canon.Decisions))
	}
	if len(canon.Invariants) != 0 {
		t.Errorf("expected 0 invariants, got %d", len(canon.Invariants))
	}
	if len(canon.Constraints) != 0 {
		t.Errorf("expected 0 constraints, got %d", len(canon.Constraints))
	}
}

// TestLoadCanonWithInvalidJSON verifies error handling for malformed JSON
func TestLoadCanonWithInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	canonDir := filepath.Join(tmpDir, ".canon")

	// Create directory structure
	if err := os.MkdirAll(filepath.Join(canonDir, "decisions"), 0755); err != nil {
		t.Fatalf("failed to create decisions directory: %v", err)
	}

	// Write invalid JSON
	invalidJSON := []byte(`{invalid json content}`)
	if err := os.WriteFile(filepath.Join(canonDir, "decisions", "bad.json"), invalidJSON, 0644); err != nil {
		t.Fatalf("failed to write invalid JSON: %v", err)
	}

	// Should return error
	_, err := loader.LoadCanon(canonDir)
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

// TestCheckWithEmptyCanon verifies checking against empty canon returns no findings
func TestCheckWithEmptyCanon(t *testing.T) {
	canon := &loader.Canon{}

	findings, err := checker.Check("any change description", canon)
	if err != nil {
		t.Fatalf("check failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("expected no findings for empty canon, got %d", len(findings))
	}
}

// TestExitCodeDetermination tests that findings produce correct exit codes
func TestExitCodeDetermination(t *testing.T) {
	testCases := []struct {
		name         string
		findings     []checker.Finding
		expectedCode int // 0=OK, 1=HARD, 2=SOFT
	}{
		{
			name:         "no findings",
			findings:     []checker.Finding{},
			expectedCode: 0,
		},
		{
			name: "hard violation",
			findings: []checker.Finding{
				{
					ID:       "test",
					Severity: core.SeverityHard,
					Message:  "Hard violation",
				},
			},
			expectedCode: 1,
		},
		{
			name: "soft warning",
			findings: []checker.Finding{
				{
					ID:       "test",
					Severity: core.SeveritySoft,
					Message:  "Soft warning",
				},
			},
			expectedCode: 2,
		},
		{
			name: "mixed hard and soft",
			findings: []checker.Finding{
				{
					ID:       "test1",
					Severity: core.SeveritySoft,
					Message:  "Soft warning",
				},
				{
					ID:       "test2",
					Severity: core.SeverityHard,
					Message:  "Hard violation",
				},
			},
			expectedCode: 1, // Hard takes precedence
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			exitCode := determineExitCode(tc.findings)
			if exitCode != tc.expectedCode {
				t.Errorf("expected exit code %d, got %d", tc.expectedCode, exitCode)
			}
		})
	}
}

// Helper function to determine exit code from findings
// (This mirrors the logic in internal/cli/check.go)
func determineExitCode(findings []checker.Finding) int {
	const (
		OK = iota
		HARD
		SOFT
	)

	hasHard := false
	hasSoft := false

	for _, f := range findings {
		switch f.Severity {
		case core.SeverityHard:
			hasHard = true
		case core.SeveritySoft:
			hasSoft = true
		}
	}

	if hasHard {
		return HARD
	}
	if hasSoft {
		return SOFT
	}
	return OK
}

// TestValidationErrors ensures validation catches invalid data
func TestValidationErrors(t *testing.T) {
	tmpDir := t.TempDir()
	canonDir := filepath.Join(tmpDir, ".canon")

	// Create directory structure
	if err := os.MkdirAll(filepath.Join(canonDir, "decisions"), 0755); err != nil {
		t.Fatalf("failed to create decisions directory: %v", err)
	}

	// Create invalid decision (missing required fields)
	invalidDecision := core.Decision{
		// Missing ID and Summary
		Severity: core.SeverityHard,
	}
	decisionJSON, _ := json.MarshalIndent(invalidDecision, "", "  ")
	if err := os.WriteFile(filepath.Join(canonDir, "decisions", "invalid.json"), decisionJSON, 0644); err != nil {
		t.Fatalf("failed to write decision file: %v", err)
	}

	// Load should fail due to validation during load
	_, err := loader.LoadCanon(canonDir)
	if err == nil {
		t.Error("expected validation error, got nil")
	}
}
