package checker

import (
	"testing"

	"github.com/aze3ma/canon/internal/core"
	"github.com/aze3ma/canon/internal/loader"
)

func TestCheckDecisions(t *testing.T) {
	canon := &loader.Canon{
		Decisions: []core.Decision{
			{
				ID:       "async-decision",
				Summary:  "Use asynchronous processing for orders",
				Severity: core.SeverityHard,
			},
		},
	}

	findings, err := Check("make order processing synchronous", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(findings))
	}

	if len(findings) > 0 {
		if findings[0].ID != "async-decision" {
			t.Errorf("Expected finding ID 'async-decision', got '%s'", findings[0].ID)
		}
		if findings[0].Severity != core.SeverityHard {
			t.Errorf("Expected severity 'hard', got '%s'", findings[0].Severity)
		}
	}
}

func TestCheckInvariants(t *testing.T) {
	canon := &loader.Canon{
		Invariants: []core.Invariant{
			{
				ID:          "auth-required",
				Description: "All API endpoints must require authentication",
				Severity:    core.SeverityHard,
				Scope:       []string{"api", "security"},
			},
		},
	}

	findings, err := Check("Add unauthenticated API endpoint", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(findings))
	}

	if len(findings) > 0 {
		if findings[0].ID != "auth-required" {
			t.Errorf("Expected finding ID 'auth-required', got '%s'", findings[0].ID)
		}
	}
}

func TestCheckConstraints(t *testing.T) {
	canon := &loader.Canon{
		Constraints: []core.Constraint{
			{
				ID:       "response-time",
				Type:     "latency",
				Severity: core.SeveritySoft,
				Scope:    []string{"api"},
			},
		},
	}

	findings, err := Check("Increase API latency timeout", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(findings))
	}

	if len(findings) > 0 {
		if findings[0].Severity != core.SeveritySoft {
			t.Errorf("Expected severity 'soft', got '%s'", findings[0].Severity)
		}
	}
}

func TestCheckNoMatch(t *testing.T) {
	canon := &loader.Canon{
		Decisions: []core.Decision{
			{
				ID:       "test-decision",
				Summary:  "Use PostgreSQL for database",
				Severity: core.SeverityHard,
			},
		},
	}

	findings, err := Check("Add logging to the application", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected 0 findings, got %d", len(findings))
	}
}

func TestCheckMultipleMatches(t *testing.T) {
	canon := &loader.Canon{
		Decisions: []core.Decision{
			{
				ID:       "decision-1",
				Summary:  "API must use REST",
				Severity: core.SeverityHard,
			},
		},
		Invariants: []core.Invariant{
			{
				ID:          "invariant-1",
				Description: "All API endpoints must require authentication",
				Severity:    core.SeveritySoft,
			},
		},
	}

	findings, err := Check("Add new API endpoint", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 2 {
		t.Errorf("Expected 2 findings, got %d", len(findings))
	}
}

func TestCheckWithTags(t *testing.T) {
	canon := &loader.Canon{
		Decisions: []core.Decision{
			{
				ID:       "caching-decision",
				Summary:  "Use Redis for caching",
				Tags:     []string{"cache", "redis", "performance"},
				Severity: core.SeverityHard,
			},
		},
	}

	findings, err := Check("Add caching layer", canon)
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}

	if len(findings) != 1 {
		t.Errorf("Expected 1 finding, got %d", len(findings))
	}
}
