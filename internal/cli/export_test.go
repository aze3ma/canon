package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aze3ma/canon/internal/loader"
)

func TestRunExport(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	if err := runInit(nil, nil); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	exportOutput = filepath.Join(tmpDir, "test-export.json")
	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport failed: %v", err)
	}

	if _, err := os.Stat(exportOutput); os.IsNotExist(err) {
		t.Error("export file was not created")
	}

	file, err := os.Open(exportOutput)
	if err != nil {
		t.Fatalf("Failed to open export file: %v", err)
	}
	defer func() { _ = file.Close() }()

	var canon loader.Canon
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&canon); err != nil {
		t.Fatalf("Failed to decode export file: %v", err)
	}

	if len(canon.Decisions) != 1 {
		t.Errorf("Expected 1 decision in export, got %d", len(canon.Decisions))
	}

	if canon.Metadata.Version != 1 {
		t.Errorf("Expected metadata version 1, got %d", canon.Metadata.Version)
	}
}

func TestRunExportEmptyCanon(t *testing.T) {
	tmpDir := t.TempDir()
	originalWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(originalWd) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Failed to change to temp dir: %v", err)
	}

	exportOutput = filepath.Join(tmpDir, "test-export.json")
	err := runExport(nil, nil)
	if err != nil {
		t.Fatalf("runExport failed: %v", err)
	}

	file, err := os.Open(exportOutput)
	if err != nil {
		t.Fatalf("Failed to open export file: %v", err)
	}
	defer func() { _ = file.Close() }()

	var canon loader.Canon
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&canon); err != nil {
		t.Fatalf("Failed to decode export file: %v", err)
	}

	if len(canon.Decisions) != 0 {
		t.Errorf("Expected 0 decisions in empty export, got %d", len(canon.Decisions))
	}
}
