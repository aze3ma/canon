package ui

import (
	"strings"
	"testing"

	"github.com/aze3ma/canon/internal/core"
)

func TestRenderDecisionsTable_Empty(t *testing.T) {
	decisions := []core.Decision{}
	result := RenderDecisionsTable(decisions)

	if !strings.Contains(result, "(none)") {
		t.Error("Empty decisions table should display '(none)'")
	}
}

func TestRenderDecisionsTable_SingleDecision(t *testing.T) {
	decisions := []core.Decision{
		{
			ID:       "test-decision",
			Summary:  "Test decision summary",
			Severity: core.SeverityHard,
		},
	}

	result := RenderDecisionsTable(decisions)

	if !strings.Contains(result, "test-decision") {
		t.Error("Table should contain decision ID")
	}

	if !strings.Contains(result, "HARD") {
		t.Error("Table should contain uppercase severity")
	}

	if !strings.Contains(result, "Test decision summary") {
		t.Error("Table should contain summary")
	}
}

func TestRenderDecisionsTable_MultipleDecisions(t *testing.T) {
	decisions := []core.Decision{
		{
			ID:       "decision-1",
			Summary:  "First decision",
			Severity: core.SeverityHard,
		},
		{
			ID:       "decision-2",
			Summary:  "Second decision",
			Severity: core.SeveritySoft,
		},
	}

	result := RenderDecisionsTable(decisions)

	if !strings.Contains(result, "decision-1") {
		t.Error("Table should contain first decision ID")
	}

	if !strings.Contains(result, "decision-2") {
		t.Error("Table should contain second decision ID")
	}

	if !strings.Contains(result, "HARD") {
		t.Error("Table should contain HARD severity")
	}

	if !strings.Contains(result, "SOFT") {
		t.Error("Table should contain SOFT severity")
	}
}

func TestRenderInvariantsTable_Empty(t *testing.T) {
	invariants := []core.Invariant{}
	result := RenderInvariantsTable(invariants)

	if !strings.Contains(result, "(none)") {
		t.Error("Empty invariants table should display '(none)'")
	}
}

func TestRenderInvariantsTable_Single(t *testing.T) {
	invariants := []core.Invariant{
		{
			ID:          "test-invariant",
			Description: "Test invariant description",
			Severity:    core.SeverityHard,
		},
	}

	result := RenderInvariantsTable(invariants)

	if !strings.Contains(result, "test-invariant") {
		t.Error("Table should contain invariant ID")
	}

	if !strings.Contains(result, "Test invariant description") {
		t.Error("Table should contain description")
	}
}

func TestRenderConstraintsTable_Empty(t *testing.T) {
	constraints := []core.Constraint{}
	result := RenderConstraintsTable(constraints)

	if !strings.Contains(result, "(none)") {
		t.Error("Empty constraints table should display '(none)'")
	}
}

func TestRenderConstraintsTable_WithLimit(t *testing.T) {
	constraints := []core.Constraint{
		{
			ID:       "latency-constraint",
			Type:     "latency",
			LimitMS:  500,
			Severity: core.SeveritySoft,
		},
	}

	result := RenderConstraintsTable(constraints)

	if !strings.Contains(result, "latency-constraint") {
		t.Error("Table should contain constraint ID")
	}

	if !strings.Contains(result, "latency") {
		t.Error("Table should contain type")
	}

	if !strings.Contains(result, "500ms") {
		t.Error("Table should contain formatted limit")
	}
}

func TestRenderConstraintsTable_NoLimit(t *testing.T) {
	constraints := []core.Constraint{
		{
			ID:       "count-constraint",
			Type:     "count",
			LimitMS:  0,
			Severity: core.SeverityHard,
		},
	}

	result := RenderConstraintsTable(constraints)

	if !strings.Contains(result, "-") {
		t.Error("Table should show '-' for constraints with no limit")
	}
}

func TestTablesHaveHeaders(t *testing.T) {
	decisions := []core.Decision{
		{ID: "d1", Summary: "Summary", Severity: core.SeverityHard},
	}

	invariants := []core.Invariant{
		{ID: "i1", Description: "Description", Severity: core.SeverityHard},
	}

	constraints := []core.Constraint{
		{ID: "c1", Type: "type", Severity: core.SeverityHard},
	}

	decisionsTable := RenderDecisionsTable(decisions)
	if !strings.Contains(decisionsTable, "ID") ||
		!strings.Contains(decisionsTable, "SEVERITY") ||
		!strings.Contains(decisionsTable, "SUMMARY") {
		t.Error("Decisions table should have ID, SEVERITY, SUMMARY headers")
	}

	invariantsTable := RenderInvariantsTable(invariants)
	if !strings.Contains(invariantsTable, "ID") ||
		!strings.Contains(invariantsTable, "SEVERITY") ||
		!strings.Contains(invariantsTable, "DESCRIPTION") {
		t.Error("Invariants table should have ID, SEVERITY, DESCRIPTION headers")
	}

	constraintsTable := RenderConstraintsTable(constraints)
	if !strings.Contains(constraintsTable, "ID") ||
		!strings.Contains(constraintsTable, "SEVERITY") ||
		!strings.Contains(constraintsTable, "TYPE") ||
		!strings.Contains(constraintsTable, "LIMIT") {
		t.Error("Constraints table should have ID, SEVERITY, TYPE, LIMIT headers")
	}
}
