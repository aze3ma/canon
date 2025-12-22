package loader

import (
	"testing"
)

func TestLoadCanonMultipleDecisions(t *testing.T) {
	// Test loading a directory with multiple decision files
	// This will fail with the current bug - only loads last file
	canon, err := LoadCanon("testdata")
	if err != nil {
		t.Fatalf("LoadCanon failed: %v", err)
	}

	// We created 2 decision files, so we should get 2 decisions
	wantCount := 2
	gotCount := len(canon.Decisions)

	if gotCount != wantCount {
		t.Errorf("Expected %d decisions, got %d", wantCount, gotCount)
		if gotCount > 0 {
			t.Logf("Loaded decisions:")
			for i, d := range canon.Decisions {
				t.Logf("  [%d] ID: %s, Summary: %s", i, d.ID, d.Summary)
			}
		}
	}

	// Verify we got both specific decisions
	foundDecision1 := false
	foundDecision2 := false

	for _, d := range canon.Decisions {
		if d.ID == "test-decision-1" {
			foundDecision1 = true
		}
		if d.ID == "test-decision-2" {
			foundDecision2 = true
		}
	}

	if !foundDecision1 {
		t.Error("Did not find test-decision-1")
	}
	if !foundDecision2 {
		t.Error("Did not find test-decision-2")
	}
}

func TestLoadCanonEmptyDirectory(t *testing.T) {
	// Test that loading from a directory with no files doesn't crash
	canon, err := LoadCanon("testdata/empty")
	if err != nil {
		// Empty directories should not error, just return empty slices
		t.Logf("Got error (may be expected): %v", err)
	}

	if canon != nil {
		if len(canon.Decisions) != 0 {
			t.Errorf("Expected 0 decisions from empty dir, got %d", len(canon.Decisions))
		}
	}
}
