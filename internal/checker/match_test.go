package checker

import "testing"

func TestMatches(t *testing.T) {
	tests := []struct {
		name     string
		tokens   []string
		text     string
		tags     []string
		expected bool
	}{
		{
			name:     "match in text",
			tokens:   []string{"database", "postgresql"},
			text:     "Use PostgreSQL for database",
			tags:     []string{},
			expected: true,
		},
		{
			name:     "match in tag",
			tokens:   []string{"cache"},
			text:     "Use Redis",
			tags:     []string{"cache", "performance"},
			expected: true,
		},
		{
			name:     "no match",
			tokens:   []string{"logging"},
			text:     "Use PostgreSQL for database",
			tags:     []string{"database"},
			expected: false,
		},
		{
			name:     "case insensitive match",
			tokens:   []string{"api"},
			text:     "API endpoints must be secure",
			tags:     []string{},
			expected: true,
		},
		{
			name:     "partial match in text",
			tokens:   []string{"sync"},
			text:     "Use asynchronous processing",
			tags:     []string{},
			expected: true,
		},
		{
			name:     "match with multiple tokens",
			tokens:   []string{"logging", "api", "database"},
			text:     "All API endpoints",
			tags:     []string{},
			expected: true,
		},
		{
			name:     "empty tokens",
			tokens:   []string{},
			text:     "Some text",
			tags:     []string{"tag"},
			expected: false,
		},
		{
			name:     "tag exact match case insensitive",
			tokens:   []string{"CACHE"},
			text:     "Some text",
			tags:     []string{"cache"},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matches(tt.tokens, tt.text, tt.tags)
			if result != tt.expected {
				t.Errorf("matches(%v, %q, %v) = %v, want %v",
					tt.tokens, tt.text, tt.tags, result, tt.expected)
			}
		})
	}
}
