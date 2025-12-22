package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aze3ma/canon/internal/core"
)

// Validator is an interface for types that can be validated.
type Validator interface {
	Validate() core.ValidationErrors
}

// LoadCanon loads all canonical rules from the given root directory.
func LoadCanon(root string) (*Canon, error) {
	c := &Canon{}

	metadata, err := loadMetadata(filepath.Join(root, "canon.json"))
	if err != nil {
		return nil, fmt.Errorf("loading metadata: %w", err)
	}
	c.Metadata = metadata

	decisions, err := loadFromDir[*core.Decision](filepath.Join(root, "decisions"))
	if err != nil {
		return nil, fmt.Errorf("loading decisions: %w", err)
	}
	// Convert pointers to values
	c.Decisions = make([]core.Decision, len(decisions))
	for i, d := range decisions {
		c.Decisions[i] = *d
	}

	invariants, err := loadFromDir[*core.Invariant](filepath.Join(root, "invariants"))
	if err != nil {
		return nil, fmt.Errorf("loading invariants: %w", err)
	}
	// Convert pointers to values
	c.Invariants = make([]core.Invariant, len(invariants))
	for i, inv := range invariants {
		c.Invariants[i] = *inv
	}

	constraints, err := loadFromDir[*core.Constraint](filepath.Join(root, "constraints"))
	if err != nil {
		return nil, fmt.Errorf("loading constraints: %w", err)
	}
	// Convert pointers to values
	c.Constraints = make([]core.Constraint, len(constraints))
	for i, con := range constraints {
		c.Constraints[i] = *con
	}

	return c, nil
}

// loadFromDir loads all JSON files from a directory into a slice of type T.
// It validates each item after loading and only ignores "not found" errors.
// T must be a pointer type that implements Validator.
func loadFromDir[T Validator](dir string) ([]T, error) {
	var items []T

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return items, nil // Directory doesn't exist, return empty slice
		}
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}

		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", path, err)
		}

		var item T
		if err := json.Unmarshal(data, &item); err != nil {
			return nil, fmt.Errorf("parsing %s: %w", path, err)
		}

		// Validate the loaded item
		if errs := item.Validate(); errs.HasErrors() {
			return nil, fmt.Errorf("validating %s: %w", path, errs)
		}

		items = append(items, item)
	}

	return items, nil
}

func loadMetadata(path string) (Metadata, error) {
	var metadata Metadata

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return metadata, nil // File doesn't exist, return empty metadata
		}
		return metadata, fmt.Errorf("reading %s: %w", path, err)
	}

	if err := json.Unmarshal(data, &metadata); err != nil {
		return metadata, fmt.Errorf("parsing %s: %w", path, err)
	}

	return metadata, nil
}
