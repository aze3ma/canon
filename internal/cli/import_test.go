package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aze3ma/canon/internal/core"
	"github.com/aze3ma/canon/internal/loader"
)

func TestRunImport(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	if err := runInit(nil, nil); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	testCanon := loader.Canon{
		Metadata: loader.Metadata{
			Version:   1,
			Owner:     "test-team",
			CreatedAt: "2025-12-21",
		},
		Decisions: []core.Decision{
			{
				ID:       "test-decision",
				Summary:  "Test decision",
				Severity: core.SeverityHard,
			},
		},
		Invariants: []core.Invariant{
			{
				ID:          "test-invariant",
				Description: "Test invariant",
				Severity:    core.SeveritySoft,
			},
		},
	}

	importFile := filepath.Join(tmpDir, "test-import.json")
	file, err := os.Create(importFile)
	if err != nil {
		t.Fatalf("Failed to create import file: %v", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(testCanon); err != nil {
		t.Fatalf("Failed to encode test canon: %v", err)
	}
	_ = file.Close()

	importInput = importFile
	importOverwrite = false

	err = runImport(nil, nil)
	if err != nil {
		t.Fatalf("runImport failed: %v", err)
	}

	decisionPath := filepath.Join(".canon", "decisions", "test-decision.json")
	if _, err := os.Stat(decisionPath); os.IsNotExist(err) {
		t.Error("decision file was not created")
	}

	invariantPath := filepath.Join(".canon", "invariants", "test-invariant.json")
	if _, err := os.Stat(invariantPath); os.IsNotExist(err) {
		t.Error("invariant file was not created")
	}
}

func TestRunImportNoCanonDir(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	importInput = "test.json"
	err := runImport(nil, nil)
	if err == nil {
		t.Error("Expected error when .canon directory doesn't exist, got nil")
	}
}

func TestRunImportWithoutOverwrite(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	if err := runInit(nil, nil); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	testCanon := loader.Canon{
		Decisions: []core.Decision{
			{
				ID:       "example-decision",
				Summary:  "This should be skipped",
				Severity: core.SeverityHard,
			},
		},
	}

	importFile := filepath.Join(tmpDir, "test-import.json")
	file, err := os.Create(importFile)
	if err != nil {
		t.Fatalf("Failed to create import file: %v", err)
	}

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(testCanon); err != nil {
		t.Fatalf("Failed to encode test canon: %v", err)
	}
	_ = file.Close()

	importInput = importFile
	importOverwrite = false

	err = runImport(nil, nil)
	if err != nil {
		t.Fatalf("runImport failed: %v", err)
	}

	decisionPath := filepath.Join(".canon", "decisions", "example-decision.json")
	data, err := os.ReadFile(decisionPath)
	if err != nil {
		t.Fatalf("Failed to read decision file: %v", err)
	}

	var decision core.Decision
	if err := json.Unmarshal(data, &decision); err != nil {
		t.Fatalf("Failed to unmarshal decision: %v", err)
	}

	if decision.Summary == "This should be skipped" {
		t.Error("File was overwritten when it shouldn't have been")
	}
}
