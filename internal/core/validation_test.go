package core

import (
	"testing"
)

func TestValidationErrors_HasErrors(t *testing.T) {
	tests := []struct {
		name string
		errs ValidationErrors
		want bool
	}{
		{
			name: "no errors",
			errs: ValidationErrors{},
			want: false,
		},
		{
			name: "one error",
			errs: ValidationErrors{
				{Field: "id", Message: "required"},
			},
			want: true,
		},
		{
			name: "multiple errors",
			errs: ValidationErrors{
				{Field: "id", Message: "required"},
				{Field: "type", Message: "required"},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.errs.HasErrors(); got != tt.want {
				t.Errorf("HasErrors() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidationErrors_Error(t *testing.T) {
	tests := []struct {
		name string
		errs ValidationErrors
		want string
	}{
		{
			name: "no errors",
			errs: ValidationErrors{},
			want: "",
		},
		{
			name: "one error",
			errs: ValidationErrors{
				{Field: "id", Message: "required"},
			},
			want: "id: required",
		},
		{
			name: "multiple errors",
			errs: ValidationErrors{
				{Field: "id", Message: "required"},
				{Field: "type", Message: "required"},
			},
			want: "2 validation errors",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.errs.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidateSeverity(t *testing.T) {
	tests := []struct {
		name     string
		severity Severity
		wantErr  bool
	}{
		{
			name:     "hard severity",
			severity: SeverityHard,
			wantErr:  false,
		},
		{
			name:     "soft severity",
			severity: SeveritySoft,
			wantErr:  false,
		},
		{
			name:     "invalid severity",
			severity: Severity("invalid"),
			wantErr:  true,
		},
		{
			name:     "empty severity",
			severity: Severity(""),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSeverity(tt.severity)
			hasErr := err != nil

			if hasErr != tt.wantErr {
				t.Errorf("validateSeverity() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
