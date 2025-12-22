package core

type Invariant struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Scope       []string `json:"scope"`
	Severity    Severity `json:"severity"`
}

func (i *Invariant) Validate() ValidationErrors {
	var errs ValidationErrors

	if i.ID == "" {
		errs = append(errs, ValidationError{Field: "id", Message: "required"})
	}

	if i.Description == "" {
		errs = append(errs, ValidationError{Field: "description", Message: "required"})
	}

	if err := validateSeverity(i.Severity); err != nil {
		errs = append(errs, ValidationError{Field: "severity", Message: err.Error()})
	}

	return errs
}
