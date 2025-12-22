package checker

import "strings"

var noiseWords = map[string]bool{
	"the": true, "a": true, "an": true,
	"is": true, "are": true, "to": true,
	"for": true, "of": true, "make": true,
	"change": true, "update": true,
}

func tokenize(input string) []string {
	input = strings.ToLower(input)
	parts := strings.Fields(input)

	var tokens []string

	for _, p := range parts {
		if _, ok := noiseWords[p]; !ok {
			tokens = append(tokens, p)
		}
	}

	return tokens
}
