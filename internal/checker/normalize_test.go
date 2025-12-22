package checker

import "testing"

func TestTokenize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "simple text",
			input:    "add caching layer",
			expected: []string{"add", "caching", "layer"},
		},
		{
			name:     "with noise words",
			input:    "make the change to update the API",
			expected: []string{"api"},
		},
		{
			name:     "mixed case",
			input:    "Add Caching Layer",
			expected: []string{"add", "caching", "layer"},
		},
		{
			name:     "with punctuation",
			input:    "add caching, remove logging",
			expected: []string{"add", "caching,", "remove", "logging"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "only noise words",
			input:    "the a an is are to for of",
			expected: []string{},
		},
		{
			name:     "complex sentence",
			input:    "Change the database to use PostgreSQL for better performance",
			expected: []string{"database", "use", "postgresql", "better", "performance"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenize(tt.input)

			if len(result) != len(tt.expected) {
				t.Errorf("tokenize(%q) = %v (len=%d), want %v (len=%d)",
					tt.input, result, len(result), tt.expected, len(tt.expected))
				return
			}

			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("tokenize(%q)[%d] = %q, want %q", tt.input, i, result[i], tt.expected[i])
				}
			}
		})
	}
}
