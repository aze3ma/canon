package core

type Severity string

const (
	SeverityHard Severity = "hard"
	SeveritySoft Severity = "soft"
)

type Decision struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Summary   string   `json:"summary"`
	Rationale string   `json:"rationale"`
	Severity  Severity `json:"severity"`
	Scope     []string `json:"scope"`
	Tags      []string `json:"tags"`
}

func (d *Decision) Validate() ValidationErrors {
	var errs ValidationErrors

	if d.ID == "" {
		errs = append(errs, ValidationError{Field: "id", Message: "required"})
	}

	if d.Summary == "" {
		errs = append(errs, ValidationError{Field: "summary", Message: "required"})
	}

	if err := validateSeverity(d.Severity); err != nil {
		errs = append(errs, ValidationError{Field: "severity", Message: err.Error()})
	}

	return errs
}
