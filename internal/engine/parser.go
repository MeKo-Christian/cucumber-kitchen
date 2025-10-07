package engine

import (
	"strings"
)

// ParseInput splits and normalizes user input
// Accepts formats like: "cucumber + tomato + oil" or "cucumber tomato oil"
func ParseInput(input string) []string {
	// Normalize the input
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)

	// Return empty slice for empty input
	if input == "" {
		return []string{}
	}

	var words []string

	// Split by + or space
	if strings.Contains(input, "+") {
		parts := strings.Split(input, "+")
		for _, part := range parts {
			word := strings.TrimSpace(part)
			if word != "" {
				words = append(words, word)
			}
		}
	} else {
		// Split by whitespace
		parts := strings.Fields(input)
		for _, word := range parts {
			if word != "" {
				words = append(words, word)
			}
		}
	}

	return words
}

// CategorizedInput holds parsed input organized by category
type CategorizedInput struct {
	Ingredients []string
	Tools       []string
	Concepts    []string
	Spices      []string
	Unknown     []string
}

// CategorizeWords maps input words to their categories
func CategorizeWords(words []string, dict *Dictionary) *CategorizedInput {
	result := &CategorizedInput{}

	for _, word := range words {
		_, category, found := dict.GetWordByName(word)
		if !found {
			result.Unknown = append(result.Unknown, word)
			continue
		}

		switch category {
		case "ingredient":
			result.Ingredients = append(result.Ingredients, word)
		case "tool":
			result.Tools = append(result.Tools, word)
		case "concept":
			result.Concepts = append(result.Concepts, word)
		case "spice":
			result.Spices = append(result.Spices, word)
		}
	}

	return result
}

// HasAll checks if a slice contains all elements from another slice
func HasAll(haystack, needles []string) bool {
	for _, needle := range needles {
		found := false
		for _, item := range haystack {
			if item == needle {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Contains checks if a slice contains a specific element
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
