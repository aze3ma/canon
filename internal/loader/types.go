package loader

import (
	"fmt"

	"github.com/aze3ma/canon/internal/core"
)

type Canon struct {
	Metadata    Metadata
	Decisions   []core.Decision
	Invariants  []core.Invariant
	Constraints []core.Constraint
}

// Validate runs validation on all loaded decisions, invariants, and constraints.
// Returns aggregated validation errors from all items.
func (c *Canon) Validate() core.ValidationErrors {
	var errs core.ValidationErrors

	for i, d := range c.Decisions {
		if itemErrs := d.Validate(); itemErrs.HasErrors() {
			for _, err := range itemErrs {
				errs = append(errs, core.ValidationError{
					Field:   fmt.Sprintf("decisions[%d].%s", i, err.Field),
					Message: err.Message,
				})
			}
		}
	}

	for i, inv := range c.Invariants {
		if itemErrs := inv.Validate(); itemErrs.HasErrors() {
			for _, err := range itemErrs {
				errs = append(errs, core.ValidationError{
					Field:   fmt.Sprintf("invariants[%d].%s", i, err.Field),
					Message: err.Message,
				})
			}
		}
	}

	for i, cons := range c.Constraints {
		if itemErrs := cons.Validate(); itemErrs.HasErrors() {
			for _, err := range itemErrs {
				errs = append(errs, core.ValidationError{
					Field:   fmt.Sprintf("constraints[%d].%s", i, err.Field),
					Message: err.Message,
				})
			}
		}
	}

	return errs
}
