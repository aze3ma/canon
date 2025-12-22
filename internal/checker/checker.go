package checker

import "github.com/aze3ma/canon/internal/loader"

func Check(change string, canon *loader.Canon) ([]Finding, error) {
	tokens := tokenize(change)

	var findings []Finding

	for _, d := range canon.Decisions {
		if matches(tokens, d.Summary, d.Tags) {
			findings = append(findings, Finding{
				ID:        d.ID,
				Severity:  d.Severity,
				Message:   d.Summary,
				Rationale: d.Rationale,
			})
		}
	}

	for _, inv := range canon.Invariants {
		if matches(tokens, inv.Description, inv.Scope) {
			findings = append(findings, Finding{
				ID:       inv.ID,
				Severity: inv.Severity,
				Message:  inv.Description,
			})
		}
	}

	for _, cons := range canon.Constraints {
		if matches(tokens, cons.Type, cons.Scope) {
			findings = append(findings, Finding{
				ID:       cons.ID,
				Severity: cons.Severity,
				Message:  cons.Type,
			})
		}
	}

	return findings, nil
}
