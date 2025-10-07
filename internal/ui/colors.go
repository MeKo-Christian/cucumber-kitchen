package ui

import (
	"strings"

	"github.com/meko-christian/cucumber-kitchen/internal/engine"
)

// ColorizeWord colors a word based on its category in the dictionary
func ColorizeWord(word string, dict *engine.Dictionary) string {
	w, category, found := dict.GetWordByName(word)
	if !found {
		return ColorUnknown.Sprint(word)
	}

	emoji := ""
	if w.Emoji != "" {
		emoji = " " + w.Emoji
	}

	switch category {
	case "ingredient":
		return ColorIngredient.Sprint(word + emoji)
	case "tool":
		return ColorTool.Sprint(word + emoji)
	case "concept":
		return ColorConcept.Sprint(word + emoji)
	case "spice":
		return ColorSpice.Sprint(word + emoji)
	default:
		return word + emoji
	}
}

// ColorizeWords colors multiple words and joins them
func ColorizeWords(words []string, dict *engine.Dictionary, separator string) string {
	var colored []string
	for _, word := range words {
		colored = append(colored, ColorizeWord(word, dict))
	}
	return strings.Join(colored, separator)
}

// FormatRecipeIngredients formats recipe ingredients with colors
func FormatRecipeIngredients(recipe *engine.Recipe, dict *engine.Dictionary) string {
	var parts []string

	// Add tools first
	for _, tool := range recipe.Tools {
		parts = append(parts, ColorTool.Sprint(tool+" 🔪"))
	}

	// Add ingredients
	for _, ing := range recipe.Ingredients {
		word, _, _ := dict.GetWordByName(ing)
		emoji := ""
		if word != nil && word.Emoji != "" {
			emoji = " " + word.Emoji
		}
		parts = append(parts, ColorIngredient.Sprint(ing+emoji))
	}

	return strings.Join(parts, " + ")
}

// ShowColoredCombination displays what the user combined with colors
func ShowColoredCombination(words []string, dict *engine.Dictionary) string {
	return ColorInfo.Sprint("🧪 Combining: ") + ColorizeWords(words, dict, " + ")
}
