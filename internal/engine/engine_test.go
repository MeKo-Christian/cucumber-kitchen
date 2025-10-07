package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Plus separated",
			input:    "cucumber + tomato + oil",
			expected: []string{"cucumber", "tomato", "oil"},
		},
		{
			name:     "Space separated",
			input:    "cucumber tomato oil",
			expected: []string{"cucumber", "tomato", "oil"},
		},
		{
			name:     "Mixed case",
			input:    "Cucumber + TOMATO + Oil",
			expected: []string{"cucumber", "tomato", "oil"},
		},
		{
			name:     "Extra spaces",
			input:    "  cucumber  +  tomato  +  oil  ",
			expected: []string{"cucumber", "tomato", "oil"},
		},
		{
			name:     "Empty input",
			input:    "",
			expected: []string{},
		},
		{
			name:     "Single word",
			input:    "cucumber",
			expected: []string{"cucumber"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseInput(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCategorizeWords(t *testing.T) {
	dict := &Dictionary{
		Categories: Categories{
			Ingredients: []Word{
				{Name: "cucumber"},
				{Name: "tomato"},
			},
			Tools: []Word{
				{Name: "knife"},
			},
			Spices: []Word{
				{Name: "salt"},
			},
		},
	}

	words := []string{"cucumber", "tomato", "knife", "salt", "chocolate"}
	result := CategorizeWords(words, dict)

	assert.Equal(t, []string{"cucumber", "tomato"}, result.Ingredients)
	assert.Equal(t, []string{"knife"}, result.Tools)
	assert.Equal(t, []string{"salt"}, result.Spices)
	assert.Equal(t, []string{"chocolate"}, result.Unknown)
}

func TestHasAll(t *testing.T) {
	haystack := []string{"a", "b", "c", "d"}

	assert.True(t, HasAll(haystack, []string{"a", "b"}))
	assert.True(t, HasAll(haystack, []string{"a", "b", "c", "d"}))
	assert.True(t, HasAll(haystack, []string{}))
	assert.False(t, HasAll(haystack, []string{"a", "e"}))
	assert.False(t, HasAll(haystack, []string{"x"}))
}

func TestContains(t *testing.T) {
	slice := []string{"a", "b", "c"}

	assert.True(t, Contains(slice, "a"))
	assert.True(t, Contains(slice, "b"))
	assert.True(t, Contains(slice, "c"))
	assert.False(t, Contains(slice, "d"))
	assert.False(t, Contains(slice, ""))
}

func TestValidateRecipe_Success(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	// Test Pickled Cucumbers (no tools needed)
	result := ValidateRecipe("cucumber + vinegar + salt", dict)
	assert.Equal(t, ResultSuccess, result.Type)
	assert.NotNil(t, result.Recipe)
	assert.Equal(t, "Pickled Cucumbers", result.Recipe.Name)
	assert.Equal(t, 10, result.Recipe.BasePoints)
	assert.Contains(t, result.Message, "Pickled Cucumbers")
	assert.Contains(t, result.Message, "+10 points")
}

func TestValidateRecipe_SuccessWithTools(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	// Test Cucumber Salad (requires knife)
	result := ValidateRecipe("knife + cucumber + tomato + oil", dict)
	assert.Equal(t, ResultSuccess, result.Type)
	assert.NotNil(t, result.Recipe)
	assert.Equal(t, "Cucumber Salad", result.Recipe.Name)
	assert.Equal(t, 12, result.Recipe.BasePoints)
}

func TestValidateRecipe_MissingTool(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	// Try Cucumber Salad without knife
	result := ValidateRecipe("cucumber + tomato + oil", dict)
	assert.Equal(t, ResultMissingTool, result.Type)
	assert.NotNil(t, result.Recipe)
	assert.Contains(t, result.MissingTools, "knife")
	assert.Contains(t, result.Message, "knife")
	assert.Contains(t, result.Message, "Cucumber Salad")
}

func TestValidateRecipe_UnknownWord(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	result := ValidateRecipe("cucumber + chocolate + oil", dict)
	assert.Equal(t, ResultUnknownWord, result.Type)
	assert.Contains(t, result.UnknownWords, "chocolate")
	assert.Contains(t, result.Message, "chocolate")
}

func TestValidateRecipe_NoMatch(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	result := ValidateRecipe("cucumber + fish", dict)
	assert.Equal(t, ResultNoMatch, result.Type)
	assert.Nil(t, result.Recipe)
	assert.Contains(t, result.Message, "didn't work out")
}

func TestValidateRecipe_EmptyInput(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	result := ValidateRecipe("", dict)
	assert.Equal(t, ResultNoMatch, result.Type)
	assert.Contains(t, result.Message, "provide some ingredients")
}

func TestValidateRecipe_MultipleRecipes(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	tests := []struct {
		name         string
		input        string
		expectedRecipe string
		expectedPoints int
	}{
		{"Pickled Cucumbers", "cucumber + vinegar + salt", "Pickled Cucumbers", 10},
		{"Cucumber Salad", "knife + cucumber + tomato + oil", "Cucumber Salad", 12},
		{"Cucumber Dip", "blender + cucumber + yogurt + garlic", "Cucumber Dip", 14},
		{"Sushi Roll", "knife + cucumber + rice + fish", "Sushi Roll", 16},
		{"Cucumber Curry", "knife + pot + cucumber + coconut-milk + onion", "Cucumber Curry", 20},
		{"Cucumber Sandwich", "knife + cucumber + bread + cream", "Cucumber Sandwich", 12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateRecipe(tt.input, dict)
			assert.Equal(t, ResultSuccess, result.Type)
			assert.Equal(t, tt.expectedRecipe, result.Recipe.Name)
			assert.Equal(t, tt.expectedPoints, result.Recipe.BasePoints)
		})
	}
}

func TestFindMatchingRecipe(t *testing.T) {
	dict := &Dictionary{
		Recipes: []Recipe{
			{
				Name:        "Test Recipe",
				Ingredients: []string{"a", "b"},
				Tools:       []string{"tool1"},
			},
		},
	}

	// Match found
	recipe := findMatchingRecipe([]string{"a", "b", "c"}, []string{"tool1"}, dict)
	assert.NotNil(t, recipe)
	assert.Equal(t, "Test Recipe", recipe.Name)

	// No match - missing ingredient
	recipe = findMatchingRecipe([]string{"a"}, []string{"tool1"}, dict)
	assert.Nil(t, recipe)

	// No match - missing tool
	recipe = findMatchingRecipe([]string{"a", "b"}, []string{}, dict)
	assert.Nil(t, recipe)
}

func TestFindMissingTools(t *testing.T) {
	recipe := &Recipe{
		Tools: []string{"knife", "pan"},
	}

	// No tools missing
	missing := findMissingTools(recipe, []string{"knife", "pan"})
	assert.Empty(t, missing)

	// One tool missing
	missing = findMissingTools(recipe, []string{"knife"})
	assert.Equal(t, []string{"pan"}, missing)

	// All tools missing
	missing = findMissingTools(recipe, []string{})
	assert.Equal(t, []string{"knife", "pan"}, missing)
}

func TestFindUnpreparedIngredients(t *testing.T) {
	dict := &Dictionary{
		Categories: Categories{
			Ingredients: []Word{
				{Name: "cucumber", RequiresPrep: true, PrepTools: []string{"knife"}},
				{Name: "tomato", RequiresPrep: true, PrepTools: []string{"knife"}},
				{Name: "salt", RequiresPrep: false},
			},
		},
	}

	// All prepared (knife present)
	unprepared := findUnpreparedIngredients([]string{"cucumber", "tomato"}, []string{"knife"}, dict)
	assert.Empty(t, unprepared)

	// Missing knife
	unprepared = findUnpreparedIngredients([]string{"cucumber", "tomato"}, []string{}, dict)
	assert.Equal(t, []string{"cucumber", "tomato"}, unprepared)

	// Salt doesn't need prep
	unprepared = findUnpreparedIngredients([]string{"salt"}, []string{}, dict)
	assert.Empty(t, unprepared)

	// One prepared, one not
	unprepared = findUnpreparedIngredients([]string{"cucumber", "salt"}, []string{}, dict)
	assert.Equal(t, []string{"cucumber"}, unprepared)
}

func TestValidateRecipe_CaseInsensitive(t *testing.T) {
	dict, err := LoadDictionary("../../data/dictionary.yaml")
	require.NoError(t, err)

	// Test with different cases
	result1 := ValidateRecipe("CUCUMBER + VINEGAR + SALT", dict)
	result2 := ValidateRecipe("Cucumber + Vinegar + Salt", dict)
	result3 := ValidateRecipe("cucumber + vinegar + salt", dict)

	assert.Equal(t, ResultSuccess, result1.Type)
	assert.Equal(t, ResultSuccess, result2.Type)
	assert.Equal(t, ResultSuccess, result3.Type)
	assert.Equal(t, "Pickled Cucumbers", result1.Recipe.Name)
	assert.Equal(t, "Pickled Cucumbers", result2.Recipe.Name)
	assert.Equal(t, "Pickled Cucumbers", result3.Recipe.Name)
}
