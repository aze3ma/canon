package checker

import "strings"

func matches(tokens []string, text string, tags []string) bool {
	text = strings.ToLower(text)

	// Build a map of normalized tags for O(1) lookup
	tagMap := make(map[string]bool, len(tags))
	for _, tag := range tags {
		tagMap[strings.ToLower(tag)] = true
	}

	for _, token := range tokens {
		if strings.Contains(text, token) {
			return true
		}

		// Check tag map for O(1) lookup instead of O(n) iteration
		// Normalize token to lowercase for case-insensitive tag matching
		if tagMap[strings.ToLower(token)] {
			return true
		}
	}

	return false
}
