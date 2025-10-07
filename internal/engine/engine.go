package engine

import (
	"fmt"
	"strings"
)

// RecipeResultType indicates the outcome of recipe validation
type RecipeResultType string

const (
	ResultSuccess         RecipeResultType = "success"          // Recipe created successfully
	ResultMissingTool     RecipeResultType = "missing_tool"     // Required tool not provided
	ResultUnprepared      RecipeResultType = "unprepared"       // Ingredient needs preparation
	ResultUnknownWord     RecipeResultType = "unknown_word"     // Unknown ingredient/tool
	ResultNoMatch         RecipeResultType = "no_match"         // No recipe matches
	ResultMissingIngredient RecipeResultType = "missing_ingredient" // Missing required ingredient
)

// RecipeResult holds the result of validating a recipe combination
type RecipeResult struct {
	Type        RecipeResultType
	Recipe      *Recipe
	Message     string
	Hints       []string
	UnknownWords []string
	MissingTools []string
	MissingIngredients []string
	UnpreparedIngredients []string
}

// ValidateRecipe checks if the input words form a valid recipe
func ValidateRecipe(input string, dict *Dictionary) *RecipeResult {
	// Parse input
	words := ParseInput(input)
	if len(words) == 0 {
		return &RecipeResult{
			Type:    ResultNoMatch,
			Message: "⚠️  Please provide some ingredients!",
		}
	}

	// Categorize words
	categorized := CategorizeWords(words, dict)

	// Check for unknown words
	if len(categorized.Unknown) > 0 {
		return &RecipeResult{
			Type:         ResultUnknownWord,
			UnknownWords: categorized.Unknown,
			Message:      fmt.Sprintf("❓ Unknown word(s): %s", strings.Join(categorized.Unknown, ", ")),
			Hints:       []string{"Type 'words' to see all known ingredients and tools"},
		}
	}

	// Combine ingredients and spices (spices can be ingredients)
	allIngredients := append(categorized.Ingredients, categorized.Spices...)

	// Try to match a recipe - first try exact match with tools
	matchedRecipe := findMatchingRecipe(allIngredients, categorized.Tools, dict)

	// If no exact match, try matching by ingredients only (to detect missing tools)
	if matchedRecipe == nil {
		matchedRecipe = findRecipeByIngredients(allIngredients, dict)
	}

	if matchedRecipe == nil {
		return &RecipeResult{
			Type:    ResultNoMatch,
			Message: "🤢 That combination didn't work out. No recipe found!",
			Hints:   generateRecipeHints(allIngredients, categorized.Tools, dict),
		}
	}

	// Check if all required tools are present
	missingTools := findMissingTools(matchedRecipe, categorized.Tools)
	if len(missingTools) > 0 {
		return &RecipeResult{
			Type:         ResultMissingTool,
			Recipe:       matchedRecipe,
			MissingTools: missingTools,
			Message:      fmt.Sprintf("⚠️  You need %s to make %s!", formatToolList(missingTools), matchedRecipe.Name),
			Hints:       []string{fmt.Sprintf("Try: %s", formatRecipeIngredients(matchedRecipe, categorized.Tools, missingTools))},
		}
	}

	// Check if recipe ingredients that require prep have the right tools from the recipe
	// Only check ingredients used in THIS recipe
	unprepared := findUnpreparedIngredientsForRecipe(matchedRecipe, categorized.Tools, dict)
	if len(unprepared) > 0 {
		return &RecipeResult{
			Type:                  ResultUnprepared,
			Recipe:                matchedRecipe,
			UnpreparedIngredients: unprepared,
			Message:               fmt.Sprintf("⚠️  %s need(s) to be prepared first!", formatIngredientList(unprepared)),
			Hints:                generatePrepHints(unprepared, dict),
		}
	}

	// Success!
	return &RecipeResult{
		Type:    ResultSuccess,
		Recipe:  matchedRecipe,
		Message: fmt.Sprintf("%s You made: %s! (+%d points)", matchedRecipe.Emoji, matchedRecipe.Name, matchedRecipe.BasePoints),
		Hints:   []string{matchedRecipe.Description},
	}
}

// findMatchingRecipe tries to find a recipe that matches the provided ingredients and tools
func findMatchingRecipe(ingredients, tools []string, dict *Dictionary) *Recipe {
	for _, recipe := range dict.Recipes {
		// Check if we have all required ingredients
		if !HasAll(ingredients, recipe.Ingredients) {
			continue
		}

		// Check if we have all required tools
		if !HasAll(tools, recipe.Tools) {
			continue
		}

		// Found a match!
		return &recipe
	}

	return nil
}

// findRecipeByIngredients finds a recipe matching only by ingredients (ignoring tools)
func findRecipeByIngredients(ingredients []string, dict *Dictionary) *Recipe {
	for _, recipe := range dict.Recipes {
		// Check if we have all required ingredients
		if HasAll(ingredients, recipe.Ingredients) {
			return &recipe
		}
	}

	return nil
}

// findMissingTools returns tools required by recipe but not provided
func findMissingTools(recipe *Recipe, providedTools []string) []string {
	var missing []string
	for _, requiredTool := range recipe.Tools {
		if !Contains(providedTools, requiredTool) {
			missing = append(missing, requiredTool)
		}
	}
	return missing
}

// findUnpreparedIngredients checks if ingredients need prep and have the right tools
func findUnpreparedIngredients(ingredients, tools []string, dict *Dictionary) []string {
	var unprepared []string

	for _, ingName := range ingredients {
		word, _, found := dict.GetWordByName(ingName)
		if !found {
			continue
		}

		// Check if this ingredient requires prep
		if word.RequiresPrep {
			// Check if any of the required prep tools are present
			hasRequiredTool := false
			for _, prepTool := range word.PrepTools {
				if Contains(tools, prepTool) {
					hasRequiredTool = true
					break
				}
			}

			if !hasRequiredTool {
				unprepared = append(unprepared, ingName)
			}
		}
	}

	return unprepared
}

// findUnpreparedIngredientsForRecipe checks if recipe ingredients need prep
// Only validates preparation if the recipe REQUIRES tools for preparation
func findUnpreparedIngredientsForRecipe(recipe *Recipe, providedTools []string, dict *Dictionary) []string {
	var unprepared []string

	// For each ingredient in the recipe
	for _, ingName := range recipe.Ingredients {
		word, _, found := dict.GetWordByName(ingName)
		if !found || !word.RequiresPrep {
			continue
		}

		// Check if any of the required prep tools for this ingredient
		// are listed as required tools in the recipe
		needsPrepInRecipe := false
		for _, prepTool := range word.PrepTools {
			if Contains(recipe.Tools, prepTool) {
				needsPrepInRecipe = true
				break
			}
		}

		// If recipe requires a prep tool for this ingredient, check if it's provided
		if needsPrepInRecipe {
			hasRequiredTool := false
			for _, prepTool := range word.PrepTools {
				if Contains(providedTools, prepTool) {
					hasRequiredTool = true
					break
				}
			}

			if !hasRequiredTool {
				unprepared = append(unprepared, ingName)
			}
		}
	}

	return unprepared
}

// generateRecipeHints provides suggestions when no recipe matches
func generateRecipeHints(ingredients, tools []string, dict *Dictionary) []string {
	hints := []string{}

	// Find recipes that have some matching ingredients
	type recipeMatch struct {
		recipe        *Recipe
		matchingCount int
		missingCount  int
	}

	var matches []recipeMatch

	for _, recipe := range dict.Recipes {
		matching := 0
		for _, ing := range recipe.Ingredients {
			if Contains(ingredients, ing) {
				matching++
			}
		}

		if matching > 0 {
			matches = append(matches, recipeMatch{
				recipe:        &recipe,
				matchingCount: matching,
				missingCount:  len(recipe.Ingredients) - matching,
			})
		}
	}

	// Sort by best match and suggest top 2
	if len(matches) > 0 {
		hints = append(hints, "💡 You're close! Try these recipes:")
		for i, match := range matches {
			if i >= 2 {
				break
			}
			hints = append(hints, fmt.Sprintf("   • %s: needs %s",
				match.recipe.Name,
				formatRecipeIngredients(match.recipe, tools, nil)))
		}
	} else {
		hints = append(hints, "💡 Try combining ingredients like: cucumber + tomato + oil + knife")
	}

	return hints
}

// generatePrepHints suggests how to prepare ingredients
func generatePrepHints(unprepared []string, dict *Dictionary) []string {
	hints := []string{}

	for _, ingName := range unprepared {
		word, _, found := dict.GetWordByName(ingName)
		if !found || len(word.PrepTools) == 0 {
			continue
		}

		toolList := strings.Join(word.PrepTools, " or ")
		hints = append(hints, fmt.Sprintf("   • %s needs: %s", ingName, toolList))
	}

	return hints
}

// formatToolList formats tools with emojis
func formatToolList(tools []string) string {
	if len(tools) == 1 {
		return "a " + tools[0]
	}
	return strings.Join(tools, " and ")
}

// formatIngredientList formats ingredients
func formatIngredientList(ingredients []string) string {
	if len(ingredients) == 1 {
		return ingredients[0]
	}
	return strings.Join(ingredients, " and ")
}

// formatRecipeIngredients shows what a recipe needs
func formatRecipeIngredients(recipe *Recipe, providedTools []string, missingTools []string) string {
	parts := []string{}

	// Add missing tools
	if len(missingTools) > 0 {
		for _, tool := range missingTools {
			parts = append(parts, tool)
		}
	} else {
		// Add provided tools that are required
		for _, tool := range recipe.Tools {
			if Contains(providedTools, tool) {
				parts = append(parts, tool)
			}
		}
	}

	// Add ingredients
	parts = append(parts, recipe.Ingredients...)

	return strings.Join(parts, " + ")
}
