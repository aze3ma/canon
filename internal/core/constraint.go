package core

type Constraint struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	LimitMS  int      `json:"limit_ms,omitempty"`
	Scope    []string `json:"scope"`
	Severity Severity `json:"severity"`
}

func (c *Constraint) Validate() ValidationErrors {
	var errs ValidationErrors

	if c.ID == "" {
		errs = append(errs, ValidationError{Field: "id", Message: "required"})
	}

	if c.Type == "" {
		errs = append(errs, ValidationError{Field: "type", Message: "required"})
	}

	if err := validateSeverity(c.Severity); err != nil {
		errs = append(errs, ValidationError{Field: "severity", Message: err.Error()})
	}

	return errs
}
