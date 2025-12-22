package checker

import "github.com/aze3ma/canon/internal/core"

type Finding struct {
	ID        string
	Severity  core.Severity
	Message   string
	Rationale string
}
