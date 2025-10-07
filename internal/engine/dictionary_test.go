package engine

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDictionary(t *testing.T) {
	// Test loading the actual dictionary file
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err, "Should load dictionary without error")
	require.NotNil(t, dict, "Dictionary should not be nil")

	// Verify we have words in each category
	assert.NotEmpty(t, dict.Categories.Ingredients, "Should have ingredients")
	assert.NotEmpty(t, dict.Categories.Tools, "Should have tools")
	assert.NotEmpty(t, dict.Categories.Spices, "Should have spices")

	// Verify we have recipes
	assert.NotEmpty(t, dict.Recipes, "Should have recipes")
}

func TestLoadDictionaryInvalidPath(t *testing.T) {
	_, err := LoadDictionary("nonexistent.yaml")
	assert.Error(t, err, "Should error on invalid path")
}

func TestLoadDictionaryInvalidYAML(t *testing.T) {
	// Create temporary invalid YAML file
	tmpfile, err := os.CreateTemp("", "invalid*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpfile.Name())

	_, err = tmpfile.Write([]byte("invalid: yaml: content: [[["))
	require.NoError(t, err)
	tmpfile.Close()

	_, err = LoadDictionary(tmpfile.Name())
	assert.Error(t, err, "Should error on invalid YAML")
}

func TestDictionaryValidate(t *testing.T) {
	tests := []struct {
		name        string
		dict        Dictionary
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid dictionary",
			dict: Dictionary{
				Categories: Categories{
					Ingredients: []Word{{Name: "cucumber", Emoji: "🥒"}},
					Tools:       []Word{{Name: "knife", Emoji: "🔪"}},
				},
				Recipes: []Recipe{
					{
						Name:        "Test Recipe",
						Ingredients: []string{"cucumber"},
						Tools:       []string{"knife"},
						BasePoints:  10,
					},
				},
			},
			expectError: false,
		},
		{
			name: "Empty dictionary",
			dict: Dictionary{
				Categories: Categories{},
				Recipes:    []Recipe{},
			},
			expectError: true,
			errorMsg:    "must contain at least one word",
		},
		{
			name: "No recipes",
			dict: Dictionary{
				Categories: Categories{
					Ingredients: []Word{{Name: "cucumber", Emoji: "🥒"}},
				},
				Recipes: []Recipe{},
			},
			expectError: true,
			errorMsg:    "must contain at least one recipe",
		},
		{
			name: "Recipe with unknown ingredient",
			dict: Dictionary{
				Categories: Categories{
					Ingredients: []Word{{Name: "cucumber", Emoji: "🥒"}},
				},
				Recipes: []Recipe{
					{
						Name:        "Test Recipe",
						Ingredients: []string{"tomato"}, // Unknown
						BasePoints:  10,
					},
				},
			},
			expectError: true,
			errorMsg:    "unknown ingredient",
		},
		{
			name: "Recipe with invalid points",
			dict: Dictionary{
				Categories: Categories{
					Ingredients: []Word{{Name: "cucumber", Emoji: "🥒"}},
				},
				Recipes: []Recipe{
					{
						Name:        "Test Recipe",
						Ingredients: []string{"cucumber"},
						BasePoints:  0, // Invalid
					},
				},
			},
			expectError: true,
			errorMsg:    "invalid base_points",
		},
		{
			name: "Ingredient with empty name",
			dict: Dictionary{
				Categories: Categories{
					Ingredients: []Word{{Name: "", Emoji: "🥒"}},
				},
				Recipes: []Recipe{
					{
						Name:        "Test",
						Ingredients: []string{""},
						BasePoints:  10,
					},
				},
			},
			expectError: true,
			errorMsg:    "empty name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dict.Validate()
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorMsg != "" {
					assert.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetWordByName(t *testing.T) {
	dict := Dictionary{
		Categories: Categories{
			Ingredients: []Word{
				{Name: "cucumber", Emoji: "🥒"},
				{Name: "tomato", Emoji: "🍅"},
			},
			Tools: []Word{
				{Name: "knife", Emoji: "🔪"},
			},
			Spices: []Word{
				{Name: "salt", Emoji: "🧂"},
			},
		},
	}

	tests := []struct {
		name         string
		searchName   string
		expectFound  bool
		expectCategory string
	}{
		{"Find ingredient", "cucumber", true, "ingredient"},
		{"Find tool", "knife", true, "tool"},
		{"Find spice", "salt", true, "spice"},
		{"Not found", "chocolate", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			word, category, found := dict.GetWordByName(tt.searchName)
			assert.Equal(t, tt.expectFound, found)
			if found {
				assert.Equal(t, tt.expectCategory, category)
				assert.Equal(t, tt.searchName, word.Name)
			}
		})
	}
}

func TestGetRecipeByName(t *testing.T) {
	dict := Dictionary{
		Recipes: []Recipe{
			{Name: "Pickled Cucumbers", BasePoints: 10},
			{Name: "Cucumber Salad", BasePoints: 12},
		},
	}

	// Test finding existing recipe
	recipe, found := dict.GetRecipeByName("Pickled Cucumbers")
	assert.True(t, found)
	assert.Equal(t, "Pickled Cucumbers", recipe.Name)
	assert.Equal(t, 10, recipe.BasePoints)

	// Test not finding recipe
	_, found = dict.GetRecipeByName("Nonexistent Recipe")
	assert.False(t, found)
}

func TestGetAllWords(t *testing.T) {
	dict := Dictionary{
		Categories: Categories{
			Ingredients: []Word{{Name: "cucumber"}},
			Tools:       []Word{{Name: "knife"}},
			Concepts:    []Word{{Name: "time"}},
			Spices:      []Word{{Name: "salt"}},
		},
	}

	allWords := dict.GetAllWords()
	assert.Len(t, allWords, 4)
	assert.Len(t, allWords["ingredients"], 1)
	assert.Len(t, allWords["tools"], 1)
	assert.Len(t, allWords["concepts"], 1)
	assert.Len(t, allWords["spices"], 1)
}

func TestGetAllRecipes(t *testing.T) {
	dict := Dictionary{
		Recipes: []Recipe{
			{Name: "Recipe 1"},
			{Name: "Recipe 2"},
			{Name: "Recipe 3"},
		},
	}

	recipes := dict.GetAllRecipes()
	assert.Len(t, recipes, 3)
}

func TestActualDictionaryContent(t *testing.T) {
	// Load the actual dictionary and verify content
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	// Verify specific words exist
	cucumber, category, found := dict.GetWordByName("cucumber")
	assert.True(t, found, "Cucumber should exist")
	assert.Equal(t, "ingredient", category)
	assert.Equal(t, "🥒", cucumber.Emoji)
	assert.True(t, cucumber.RequiresPrep, "Cucumber should require prep")
	assert.Contains(t, cucumber.PrepTools, "knife")

	knife, category, found := dict.GetWordByName("knife")
	assert.True(t, found, "Knife should exist")
	assert.Equal(t, "tool", category)
	assert.Equal(t, "🔪", knife.Emoji)

	// Verify specific recipes exist
	recipe, found := dict.GetRecipeByName("Pickled Cucumbers")
	assert.True(t, found, "Pickled Cucumbers recipe should exist")
	assert.Contains(t, recipe.Ingredients, "cucumber")
	assert.Contains(t, recipe.Ingredients, "vinegar")
	assert.Contains(t, recipe.Ingredients, "salt")
	assert.Equal(t, 10, recipe.BasePoints)

	saladRecipe, found := dict.GetRecipeByName("Cucumber Salad")
	assert.True(t, found, "Cucumber Salad recipe should exist")
	assert.Contains(t, saladRecipe.Tools, "knife")
	assert.Equal(t, 12, saladRecipe.BasePoints)
}
