package engine

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Word represents a word in the dictionary (ingredient, tool, spice, concept)
type Word struct {
	Name        string   `yaml:"name"`
	Emoji       string   `yaml:"emoji"`
	RequiresPrep bool    `yaml:"requires_prep,omitempty"`
	PrepTools   []string `yaml:"prep_tools,omitempty"`
}

// Recipe represents a recipe that can be created
type Recipe struct {
	Name                 string   `yaml:"name"`
	Emoji                string   `yaml:"emoji"`
	Description          string   `yaml:"description"`
	Ingredients          []string `yaml:"ingredients"`
	Tools                []string `yaml:"tools"`
	OptionalIngredients  []string `yaml:"optional_ingredients,omitempty"`
	BasePoints           int      `yaml:"base_points"`
}

// Categories holds all word categories
type Categories struct {
	Ingredients []Word `yaml:"ingredients"`
	Tools       []Word `yaml:"tools"`
	Concepts    []Word `yaml:"concepts"`
	Spices      []Word `yaml:"spices"`
}

// Dictionary represents the complete game dictionary
type Dictionary struct {
	Categories Categories `yaml:"categories"`
	Recipes    []Recipe   `yaml:"recipes"`
}

// LoadDictionary loads the dictionary from a YAML file
func LoadDictionary(filepath string) (*Dictionary, error) {
	// Read the file
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read dictionary file: %w", err)
	}

	// Parse YAML
	var dict Dictionary
	if err := yaml.Unmarshal(data, &dict); err != nil {
		return nil, fmt.Errorf("failed to parse dictionary YAML: %w", err)
	}

	// Validate dictionary
	if err := dict.Validate(); err != nil {
		return nil, fmt.Errorf("dictionary validation failed: %w", err)
	}

	return &dict, nil
}

// Validate checks if the dictionary is valid
func (d *Dictionary) Validate() error {
	// Check that we have at least some words
	totalWords := len(d.Categories.Ingredients) +
		len(d.Categories.Tools) +
		len(d.Categories.Concepts) +
		len(d.Categories.Spices)

	if totalWords == 0 {
		return fmt.Errorf("dictionary must contain at least one word")
	}

	// Check that we have at least one recipe
	if len(d.Recipes) == 0 {
		return fmt.Errorf("dictionary must contain at least one recipe")
	}

	// Build a map of all known words for validation
	knownWords := make(map[string]bool)

	for _, word := range d.Categories.Ingredients {
		if word.Name == "" {
			return fmt.Errorf("ingredient with empty name found")
		}
		knownWords[word.Name] = true
	}

	for _, word := range d.Categories.Tools {
		if word.Name == "" {
			return fmt.Errorf("tool with empty name found")
		}
		knownWords[word.Name] = true
	}

	for _, word := range d.Categories.Concepts {
		if word.Name == "" {
			return fmt.Errorf("concept with empty name found")
		}
		knownWords[word.Name] = true
	}

	for _, word := range d.Categories.Spices {
		if word.Name == "" {
			return fmt.Errorf("spice with empty name found")
		}
		knownWords[word.Name] = true
	}

	// Validate recipes
	for i, recipe := range d.Recipes {
		if recipe.Name == "" {
			return fmt.Errorf("recipe #%d has empty name", i)
		}
		if len(recipe.Ingredients) == 0 {
			return fmt.Errorf("recipe '%s' has no ingredients", recipe.Name)
		}
		if recipe.BasePoints <= 0 {
			return fmt.Errorf("recipe '%s' has invalid base_points: %d", recipe.Name, recipe.BasePoints)
		}

		// Check that all ingredients exist in the dictionary
		for _, ing := range recipe.Ingredients {
			if !knownWords[ing] {
				return fmt.Errorf("recipe '%s' references unknown ingredient: %s", recipe.Name, ing)
			}
		}

		// Check that all required tools exist
		for _, tool := range recipe.Tools {
			if !knownWords[tool] {
				return fmt.Errorf("recipe '%s' references unknown tool: %s", recipe.Name, tool)
			}
		}

		// Check optional ingredients
		for _, ing := range recipe.OptionalIngredients {
			if !knownWords[ing] {
				return fmt.Errorf("recipe '%s' references unknown optional ingredient: %s", recipe.Name, ing)
			}
		}
	}

	return nil
}

// GetWordByName finds a word by name across all categories
func (d *Dictionary) GetWordByName(name string) (*Word, string, bool) {
	// Check ingredients
	for _, word := range d.Categories.Ingredients {
		if word.Name == name {
			return &word, "ingredient", true
		}
	}

	// Check tools
	for _, word := range d.Categories.Tools {
		if word.Name == name {
			return &word, "tool", true
		}
	}

	// Check concepts
	for _, word := range d.Categories.Concepts {
		if word.Name == name {
			return &word, "concept", true
		}
	}

	// Check spices
	for _, word := range d.Categories.Spices {
		if word.Name == name {
			return &word, "spice", true
		}
	}

	return nil, "", false
}

// GetAllWords returns all words with their categories
func (d *Dictionary) GetAllWords() map[string][]Word {
	return map[string][]Word{
		"ingredients": d.Categories.Ingredients,
		"tools":       d.Categories.Tools,
		"concepts":    d.Categories.Concepts,
		"spices":      d.Categories.Spices,
	}
}

// GetRecipeByName finds a recipe by name
func (d *Dictionary) GetRecipeByName(name string) (*Recipe, bool) {
	for _, recipe := range d.Recipes {
		if recipe.Name == name {
			return &recipe, true
		}
	}
	return nil, false
}

// GetAllRecipes returns all recipes
func (d *Dictionary) GetAllRecipes() []Recipe {
	return d.Recipes
}
