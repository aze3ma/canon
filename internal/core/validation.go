package core

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return ""
	}
	if len(ve) == 1 {
		return fmt.Sprintf("%s: %s", ve[0].Field, ve[0].Message)
	}
	return fmt.Sprintf("%d validation errors", len(ve))
}

func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

func validateSeverity(s Severity) error {
	if s != SeverityHard && s != SeveritySoft {
		return fmt.Errorf("severity must be 'hard' or 'soft', got '%s'", s)
	}
	return nil
}
