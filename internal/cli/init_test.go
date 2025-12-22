package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunInit(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	err := runInit(nil, nil)
	if err != nil {
		t.Fatalf("runInit failed: %v", err)
	}

	canonDir := filepath.Join(tmpDir, ".canon")
	if _, err := os.Stat(canonDir); os.IsNotExist(err) {
		t.Error(".canon directory was not created")
	}

	decisionsDir := filepath.Join(canonDir, "decisions")
	if _, err := os.Stat(decisionsDir); os.IsNotExist(err) {
		t.Error(".canon/decisions directory was not created")
	}

	invariantsDir := filepath.Join(canonDir, "invariants")
	if _, err := os.Stat(invariantsDir); os.IsNotExist(err) {
		t.Error(".canon/invariants directory was not created")
	}

	constraintsDir := filepath.Join(canonDir, "constraints")
	if _, err := os.Stat(constraintsDir); os.IsNotExist(err) {
		t.Error(".canon/constraints directory was not created")
	}

	canonJSON := filepath.Join(canonDir, "canon.json")
	if _, err := os.Stat(canonJSON); os.IsNotExist(err) {
		t.Error(".canon/canon.json file was not created")
	}

	exampleDecision := filepath.Join(decisionsDir, "example-decision.json")
	if _, err := os.Stat(exampleDecision); os.IsNotExist(err) {
		t.Error("example decision file was not created")
	}
}

func TestRunInitAlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	if err := os.Mkdir(".canon", 0755); err != nil {
		t.Fatalf("Failed to create .canon dir: %v", err)
	}

	err := runInit(nil, nil)
	if err == nil {
		t.Error("Expected error when .canon already exists, got nil")
	}
}
