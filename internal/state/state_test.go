package state

import (
	"testing"
	"time"

	"github.com/meko-christian/cucumber-kitchen/internal/engine"
	"github.com/stretchr/testify/assert"
)

func TestNewGameState(t *testing.T) {
	state := NewGameState()

	assert.Equal(t, 0, state.Score)
	assert.Equal(t, 0, state.TotalDishes)
	assert.Empty(t, state.DishesMade)
	assert.Empty(t, state.DiscoveredRecipes)
	assert.NotZero(t, state.SessionStarted)
}

func TestRecordDish_FirstTime(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:       "Test Recipe",
		BasePoints: 10,
	}

	points, isNew, timesCreated := state.RecordDish(recipe)

	assert.Equal(t, 10, points, "First time should give full points")
	assert.True(t, isNew, "Should be marked as new")
	assert.Equal(t, 1, timesCreated, "Should be created once")
	assert.Equal(t, 10, state.Score, "Score should be updated")
	assert.Equal(t, 1, state.TotalDishes, "Total dishes should be 1")
	assert.Contains(t, state.DiscoveredRecipes, "Test Recipe")
}

func TestRecordDish_Repeat(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:       "Test Recipe",
		BasePoints: 12,
	}

	// First time
	points1, isNew1, _ := state.RecordDish(recipe)
	assert.Equal(t, 12, points1)
	assert.True(t, isNew1)

	// Second time
	points2, isNew2, timesCreated2 := state.RecordDish(recipe)
	assert.Equal(t, 4, points2, "Repeat should give 1/3 points (12/3=4)")
	assert.False(t, isNew2, "Should not be marked as new")
	assert.Equal(t, 2, timesCreated2, "Should be created twice")
	assert.Equal(t, 16, state.Score, "Score should be 12 + 4")
	assert.Equal(t, 2, state.TotalDishes, "Total dishes should be 2")
}

func TestRecordDish_MultipleRepeats(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:       "Test Recipe",
		BasePoints: 10,
	}

	// Make the same dish 5 times
	expectedScores := []int{10, 13, 16, 19, 22} // 10, +3, +3, +3, +3

	for i := 0; i < 5; i++ {
		points, isNew, timesCreated := state.RecordDish(recipe)

		if i == 0 {
			assert.Equal(t, 10, points)
			assert.True(t, isNew)
		} else {
			assert.Equal(t, 3, points, "10/3 = 3")
			assert.False(t, isNew)
		}

		assert.Equal(t, i+1, timesCreated)
		assert.Equal(t, expectedScores[i], state.Score)
	}

	assert.Equal(t, 5, state.TotalDishes)
	assert.Len(t, state.DiscoveredRecipes, 1)
}

func TestRecordDish_MinimumPoints(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:       "Low Point Recipe",
		BasePoints: 2,
	}

	// First time
	state.RecordDish(recipe)

	// Second time - should get minimum 1 point (2/3 = 0, but min is 1)
	points, _, _ := state.RecordDish(recipe)
	assert.Equal(t, 1, points, "Should get minimum 1 point for repeats")
}

func TestRecordDish_MultipleDifferentRecipes(t *testing.T) {
	state := NewGameState()

	recipe1 := &engine.Recipe{Name: "Recipe 1", BasePoints: 10}
	recipe2 := &engine.Recipe{Name: "Recipe 2", BasePoints: 15}
	recipe3 := &engine.Recipe{Name: "Recipe 3", BasePoints: 12}

	state.RecordDish(recipe1)
	state.RecordDish(recipe2)
	state.RecordDish(recipe3)

	assert.Equal(t, 37, state.Score, "Score should be 10 + 15 + 12")
	assert.Equal(t, 3, state.TotalDishes)
	assert.Len(t, state.DiscoveredRecipes, 3)
	assert.Contains(t, state.DiscoveredRecipes, "Recipe 1")
	assert.Contains(t, state.DiscoveredRecipes, "Recipe 2")
	assert.Contains(t, state.DiscoveredRecipes, "Recipe 3")
}

func TestGetDiscoveredRecipesCount(t *testing.T) {
	state := NewGameState()

	assert.Equal(t, 0, state.GetDiscoveredRecipesCount())

	state.RecordDish(&engine.Recipe{Name: "Recipe 1", BasePoints: 10})
	assert.Equal(t, 1, state.GetDiscoveredRecipesCount())

	state.RecordDish(&engine.Recipe{Name: "Recipe 1", BasePoints: 10}) // Repeat
	assert.Equal(t, 1, state.GetDiscoveredRecipesCount(), "Count shouldn't increase on repeat")

	state.RecordDish(&engine.Recipe{Name: "Recipe 2", BasePoints: 10})
	assert.Equal(t, 2, state.GetDiscoveredRecipesCount())
}

func TestHasDiscovered(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{Name: "Test Recipe", BasePoints: 10}

	assert.False(t, state.HasDiscovered("Test Recipe"))

	state.RecordDish(recipe)
	assert.True(t, state.HasDiscovered("Test Recipe"))
	assert.False(t, state.HasDiscovered("Unknown Recipe"))
}

func TestGetTimesCreated(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{Name: "Test Recipe", BasePoints: 10}

	assert.Equal(t, 0, state.GetTimesCreated("Test Recipe"))

	state.RecordDish(recipe)
	assert.Equal(t, 1, state.GetTimesCreated("Test Recipe"))

	state.RecordDish(recipe)
	assert.Equal(t, 2, state.GetTimesCreated("Test Recipe"))
}

func TestGetSessionDuration(t *testing.T) {
	state := NewGameState()

	// Sleep a bit to get measurable duration
	time.Sleep(10 * time.Millisecond)

	duration := state.GetSessionDuration()
	assert.True(t, duration > 0, "Duration should be positive")
	assert.True(t, duration >= 10*time.Millisecond, "Duration should be at least 10ms")
}

func TestGetStats(t *testing.T) {
	state := NewGameState()

	recipe1 := &engine.Recipe{Name: "Recipe 1", BasePoints: 10}
	recipe2 := &engine.Recipe{Name: "Recipe 2", BasePoints: 15}

	state.RecordDish(recipe1)
	state.RecordDish(recipe2)
	state.RecordDish(recipe1) // Repeat

	stats := state.GetStats()
	assert.Equal(t, 28, stats.Score, "Score: 10 + 15 + 3")
	assert.Equal(t, 3, stats.TotalDishes)
	assert.Equal(t, 2, stats.UniqueRecipes)
	assert.True(t, stats.SessionDuration > 0)
}

func TestReset(t *testing.T) {
	state := NewGameState()

	// Add some data
	state.RecordDish(&engine.Recipe{Name: "Recipe 1", BasePoints: 10})
	state.RecordDish(&engine.Recipe{Name: "Recipe 2", BasePoints: 15})

	assert.NotEqual(t, 0, state.Score)
	assert.NotEqual(t, 0, state.TotalDishes)

	// Reset
	state.Reset()

	assert.Equal(t, 0, state.Score)
	assert.Equal(t, 0, state.TotalDishes)
	assert.Empty(t, state.DishesMade)
	assert.Empty(t, state.DiscoveredRecipes)
	assert.NotZero(t, state.SessionStarted)
}

func TestComplexScenario(t *testing.T) {
	state := NewGameState()

	// Create a realistic game scenario
	recipes := []*engine.Recipe{
		{Name: "Pickled Cucumbers", BasePoints: 10},
		{Name: "Cucumber Salad", BasePoints: 12},
		{Name: "Onion Soup", BasePoints: 13},
	}

	// Player makes: Pickled Cucumbers, Cucumber Salad, Pickled Cucumbers (repeat), Onion Soup
	state.RecordDish(recipes[0]) // 10 points
	state.RecordDish(recipes[1]) // 12 points
	state.RecordDish(recipes[0]) // 3 points (repeat)
	state.RecordDish(recipes[2]) // 13 points

	assert.Equal(t, 38, state.Score, "Total: 10 + 12 + 3 + 13")
	assert.Equal(t, 4, state.TotalDishes)
	assert.Equal(t, 3, state.GetDiscoveredRecipesCount())
	assert.Equal(t, 2, state.GetTimesCreated("Pickled Cucumbers"))
	assert.Equal(t, 1, state.GetTimesCreated("Cucumber Salad"))
	assert.Equal(t, 1, state.GetTimesCreated("Onion Soup"))
}

// Test order selection functionality
func TestSelectRandomOrder(t *testing.T) {
	state := NewGameState()
	dict := createTestDictionary()

	order := state.SelectRandomOrder(dict)

	assert.NotNil(t, order)
	assert.Equal(t, order, state.GetCurrentOrder())
	assert.Equal(t, 1, state.DishesAttempted)

	// Select another order
	order2 := state.SelectRandomOrder(dict)
	assert.NotNil(t, order2)
	assert.Equal(t, 2, state.DishesAttempted)
}

func TestSelectProgressiveOrder(t *testing.T) {
	state := NewGameState()
	dict := createTestDictionary()

	// Early game (score < 30) should give easy recipes
	state.Score = 10
	order := state.SelectProgressiveOrder(dict)
	assert.NotNil(t, order)
	assert.LessOrEqual(t, len(order.Ingredients), 3, "Early game should give easy recipes")

	// Mid game (score 30-60) should give easy/medium recipes
	state.Score = 40
	order = state.SelectProgressiveOrder(dict)
	assert.NotNil(t, order)

	// Late game (score > 60) can give any recipe
	state.Score = 70
	order = state.SelectProgressiveOrder(dict)
	assert.NotNil(t, order)
}

func TestGetCurrentOrder(t *testing.T) {
	state := NewGameState()
	dict := createTestDictionary()

	assert.Nil(t, state.GetCurrentOrder())

	order := state.SelectRandomOrder(dict)
	assert.Equal(t, order, state.GetCurrentOrder())
}

func TestClearCurrentOrder(t *testing.T) {
	state := NewGameState()
	dict := createTestDictionary()

	state.SelectRandomOrder(dict)
	assert.NotNil(t, state.GetCurrentOrder())

	state.ClearCurrentOrder()
	assert.Nil(t, state.GetCurrentOrder())
}

// Test new scoring system
func TestCalculateDishScore_AllIngredientsPresent(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber", "tomato", "oil"},
		OptionalIngredients: []string{"salt", "pepper"},
	}

	providedIngredients := []string{"cucumber", "tomato", "oil", "salt"}
	timeRemaining := 20 * time.Second

	points, breakdown := state.CalculateDishScore(recipe, providedIngredients, timeRemaining)

	assert.Equal(t, 10, breakdown.BasePoints)
	assert.Equal(t, 2, breakdown.OptionalIngredients, "1 optional ingredient * 2 points")
	assert.Equal(t, 5, breakdown.TimeBonus)
	assert.Equal(t, 0, breakdown.MissingPenalty)
	assert.Equal(t, 17, breakdown.TotalPoints)
	assert.Equal(t, 17, points)
	assert.Equal(t, 1, state.DishesCompleted)
	assert.Equal(t, 17, state.BestCombo)
}

func TestCalculateDishScore_MissingOneBasicIngredient(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber", "tomato", "oil"},
	}

	providedIngredients := []string{"cucumber", "tomato"} // Missing oil
	timeRemaining := 20 * time.Second

	points, breakdown := state.CalculateDishScore(recipe, providedIngredients, timeRemaining)

	assert.Equal(t, 5, breakdown.BasePoints, "Half points for missing one ingredient")
	assert.Equal(t, 5, breakdown.MissingPenalty)
	assert.Equal(t, 0, breakdown.TimeBonus, "No time bonus when missing ingredient")
	assert.Equal(t, 5, breakdown.TotalPoints)
	assert.Equal(t, 5, points)
}

func TestCalculateDishScore_MissingMultipleBasicIngredients(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber", "tomato", "oil"},
	}

	providedIngredients := []string{"cucumber"} // Missing tomato and oil
	timeRemaining := 20 * time.Second

	points, breakdown := state.CalculateDishScore(recipe, providedIngredients, timeRemaining)

	assert.Equal(t, 0, breakdown.BasePoints, "No points for missing multiple ingredients")
	assert.Equal(t, 10, breakdown.MissingPenalty)
	assert.Equal(t, 0, breakdown.TotalPoints)
	assert.Equal(t, 0, points)
}

func TestCalculateDishScore_WithOptionalIngredients(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber", "tomato"},
		OptionalIngredients: []string{"salt", "pepper", "lemon"},
	}

	providedIngredients := []string{"cucumber", "tomato", "salt", "pepper", "lemon"}
	timeRemaining := 20 * time.Second

	_, breakdown := state.CalculateDishScore(recipe, providedIngredients, timeRemaining)

	assert.Equal(t, 10, breakdown.BasePoints)
	assert.Equal(t, 6, breakdown.OptionalIngredients, "3 optional ingredients * 2 points")
	assert.Equal(t, 5, breakdown.TimeBonus)
	assert.Equal(t, 21, breakdown.TotalPoints)
}

func TestCalculateDishScore_NoTimeBonus(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber", "tomato"},
	}

	providedIngredients := []string{"cucumber", "tomato"}
	timeRemaining := 10 * time.Second // Less than 15 seconds

	points, breakdown := state.CalculateDishScore(recipe, providedIngredients, timeRemaining)

	assert.Equal(t, 0, breakdown.TimeBonus, "No time bonus when < 15 seconds")
	assert.Equal(t, 10, breakdown.TotalPoints)
	assert.Equal(t, 10, points)
}

func TestGetSuccessRate(t *testing.T) {
	state := NewGameState()

	assert.Equal(t, 0.0, state.GetSuccessRate())

	state.DishesAttempted = 10
	state.DishesCompleted = 7

	rate := state.GetSuccessRate()
	assert.Equal(t, 70.0, rate)
}

func TestGetAverageTimePerDish(t *testing.T) {
	state := NewGameState()

	assert.Equal(t, time.Duration(0), state.GetAverageTimePerDish())

	// Simulate completing 2 dishes in 60 seconds
	state.DishesCompleted = 2
	time.Sleep(100 * time.Millisecond)

	avgTime := state.GetAverageTimePerDish()
	assert.True(t, avgTime > 0)
}

func TestBestComboTracking(t *testing.T) {
	state := NewGameState()
	recipe := &engine.Recipe{
		Name:        "Test Dish",
		BasePoints:  10,
		Ingredients: []string{"cucumber"},
		OptionalIngredients: []string{"salt", "pepper"},
	}

	// First dish with no optionals
	state.CalculateDishScore(recipe, []string{"cucumber"}, 10*time.Second)
	assert.Equal(t, 10, state.BestCombo)

	// Second dish with optionals and time bonus
	state.CalculateDishScore(recipe, []string{"cucumber", "salt", "pepper"}, 20*time.Second)
	assert.Equal(t, 19, state.BestCombo, "10 base + 4 optional + 5 time bonus")

	// Third dish with lower score shouldn't change best combo
	state.CalculateDishScore(recipe, []string{"cucumber"}, 10*time.Second)
	assert.Equal(t, 19, state.BestCombo)
}

// Helper function to create a test dictionary
func createTestDictionary() *engine.Dictionary {
	return &engine.Dictionary{
		Recipes: []engine.Recipe{
			{Name: "Easy Recipe 1", Ingredients: []string{"a", "b"}, BasePoints: 5},
			{Name: "Easy Recipe 2", Ingredients: []string{"c", "d"}, BasePoints: 6},
			{Name: "Medium Recipe", Ingredients: []string{"a", "b", "c", "d"}, BasePoints: 12},
			{Name: "Hard Recipe", Ingredients: []string{"a", "b", "c", "d", "e"}, BasePoints: 18},
		},
	}
}
