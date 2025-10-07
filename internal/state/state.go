package state

import (
	"math/rand"
	"time"

	"github.com/meko-christian/cucumber-kitchen/internal/engine"
)

// GameState tracks the player's progress and score
type GameState struct {
	Score             int                `json:"score"`
	DishesMade        map[string]int     `json:"dishes_made"`        // recipe name -> count
	DiscoveredRecipes []string           `json:"discovered_recipes"` // list of discovered recipe names
	SessionStarted    time.Time          `json:"session_started"`
	TotalDishes       int                `json:"total_dishes"`
	CurrentOrder      *engine.Recipe     `json:"current_order"`       // currently ordered dish
	DishesAttempted   int                `json:"dishes_attempted"`    // total dishes attempted
	DishesCompleted   int                `json:"dishes_completed"`    // total dishes completed successfully
	BestCombo         int                `json:"best_combo"`          // highest points earned in one dish
	TotalTimeBonus    int                `json:"total_time_bonus"`    // total time bonus points earned
	rand              *rand.Rand         // random number generator for order selection
}

// NewGameState creates a new game state
func NewGameState() *GameState {
	return &GameState{
		Score:             0,
		DishesMade:        make(map[string]int),
		DiscoveredRecipes: []string{},
		SessionStarted:    time.Now(),
		TotalDishes:       0,
		DishesAttempted:   0,
		DishesCompleted:   0,
		BestCombo:         0,
		TotalTimeBonus:    0,
		rand:              rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// RecordDish records that a dish was made and calculates points
func (gs *GameState) RecordDish(recipe *engine.Recipe) (points int, isNew bool, timesCreated int) {
	// Check if this is a new recipe
	isNew = gs.DishesMade[recipe.Name] == 0

	// Increment the count
	gs.DishesMade[recipe.Name]++
	gs.TotalDishes++
	timesCreated = gs.DishesMade[recipe.Name]

	// Calculate points
	if isNew {
		// First time: full points
		points = recipe.BasePoints
		gs.DiscoveredRecipes = append(gs.DiscoveredRecipes, recipe.Name)
	} else {
		// Repeat: 1/3 of base points (rounded down)
		points = recipe.BasePoints / 3
		if points < 1 {
			points = 1 // Minimum 1 point
		}
	}

	// Add points to total score
	gs.Score += points

	return points, isNew, timesCreated
}

// GetDiscoveredRecipesCount returns the number of unique recipes discovered
func (gs *GameState) GetDiscoveredRecipesCount() int {
	return len(gs.DiscoveredRecipes)
}

// HasDiscovered checks if a recipe has been discovered
func (gs *GameState) HasDiscovered(recipeName string) bool {
	return gs.DishesMade[recipeName] > 0
}

// GetTimesCreated returns how many times a recipe has been created
func (gs *GameState) GetTimesCreated(recipeName string) int {
	return gs.DishesMade[recipeName]
}

// GetSessionDuration returns how long the current session has been running
func (gs *GameState) GetSessionDuration() time.Duration {
	return time.Since(gs.SessionStarted)
}

// GetStats returns summary statistics
func (gs *GameState) GetStats() Stats {
	return Stats{
		Score:            gs.Score,
		TotalDishes:      gs.TotalDishes,
		UniqueRecipes:    len(gs.DiscoveredRecipes),
		SessionDuration:  gs.GetSessionDuration(),
	}
}

// Stats holds summary statistics
type Stats struct {
	Score           int
	TotalDishes     int
	UniqueRecipes   int
	SessionDuration time.Duration
}

// Reset resets the game state
func (gs *GameState) Reset() {
	gs.Score = 0
	gs.DishesMade = make(map[string]int)
	gs.DiscoveredRecipes = []string{}
	gs.SessionStarted = time.Now()
	gs.TotalDishes = 0
	gs.DishesAttempted = 0
	gs.DishesCompleted = 0
	gs.BestCombo = 0
	gs.TotalTimeBonus = 0
	gs.CurrentOrder = nil
	gs.rand = rand.New(rand.NewSource(time.Now().UnixNano()))
}

// SelectRandomOrder selects a random recipe from the available recipes
func (gs *GameState) SelectRandomOrder(dict *engine.Dictionary) *engine.Recipe {
	recipes := dict.GetAllRecipes()
	if len(recipes) == 0 {
		return nil
	}

	// Select a random recipe
	idx := gs.rand.Intn(len(recipes))
	recipe := recipes[idx]
	gs.CurrentOrder = &recipe
	gs.DishesAttempted++

	return gs.CurrentOrder
}

// SelectProgressiveOrder selects an order based on current score (progressive difficulty)
func (gs *GameState) SelectProgressiveOrder(dict *engine.Dictionary) *engine.Recipe {
	recipes := dict.GetAllRecipes()
	if len(recipes) == 0 {
		return nil
	}

	// Categorize recipes by difficulty based on ingredient count
	easy := []engine.Recipe{}    // 2-3 basic ingredients
	medium := []engine.Recipe{}  // 4 basic ingredients
	hard := []engine.Recipe{}    // 5+ basic ingredients

	for _, recipe := range recipes {
		ingredientCount := len(recipe.Ingredients)
		if ingredientCount <= 3 {
			easy = append(easy, recipe)
		} else if ingredientCount == 4 {
			medium = append(medium, recipe)
		} else {
			hard = append(hard, recipe)
		}
	}

	// Select based on score progression
	var selectedRecipe *engine.Recipe
	if gs.Score < 30 {
		// Early game: only easy recipes
		if len(easy) > 0 {
			idx := gs.rand.Intn(len(easy))
			selectedRecipe = &easy[idx]
		}
	} else if gs.Score < 60 {
		// Mid game: mix of easy and medium
		pool := append(easy, medium...)
		if len(pool) > 0 {
			idx := gs.rand.Intn(len(pool))
			selectedRecipe = &pool[idx]
		}
	} else {
		// Late game: all recipes available
		idx := gs.rand.Intn(len(recipes))
		selectedRecipe = &recipes[idx]
	}

	// Fallback to random if no recipe found
	if selectedRecipe == nil {
		idx := gs.rand.Intn(len(recipes))
		selectedRecipe = &recipes[idx]
	}

	gs.CurrentOrder = selectedRecipe
	gs.DishesAttempted++

	return gs.CurrentOrder
}

// GetCurrentOrder returns the current order
func (gs *GameState) GetCurrentOrder() *engine.Recipe {
	return gs.CurrentOrder
}

// ClearCurrentOrder clears the current order
func (gs *GameState) ClearCurrentOrder() {
	gs.CurrentOrder = nil
}

// CalculateDishScore calculates the score for a completed dish based on ingredients and time
func (gs *GameState) CalculateDishScore(recipe *engine.Recipe, providedIngredients []string, timeRemaining time.Duration) (totalPoints int, breakdown ScoreBreakdown) {
	breakdown = ScoreBreakdown{
		BasePoints:           recipe.BasePoints,
		OptionalIngredients:  0,
		TimeBonus:            0,
		MissingPenalty:       0,
		TotalPoints:          0,
	}

	// Check which basic ingredients are present
	missingBasicCount := 0
	for _, required := range recipe.Ingredients {
		found := false
		for _, provided := range providedIngredients {
			if provided == required {
				found = true
				break
			}
		}
		if !found {
			missingBasicCount++
		}
	}

	// Apply penalty for missing basic ingredients
	if missingBasicCount == 0 {
		// All basic ingredients present: full base points
		breakdown.BasePoints = recipe.BasePoints
	} else if missingBasicCount == 1 {
		// Exactly one basic ingredient missing: half points
		breakdown.BasePoints = recipe.BasePoints / 2
		breakdown.MissingPenalty = recipe.BasePoints - breakdown.BasePoints
	} else {
		// Multiple basic ingredients missing: no points
		breakdown.BasePoints = 0
		breakdown.MissingPenalty = recipe.BasePoints
		breakdown.TotalPoints = 0
		return 0, breakdown
	}

	// Count optional ingredients provided
	optionalCount := 0
	for _, optional := range recipe.OptionalIngredients {
		for _, provided := range providedIngredients {
			if provided == optional {
				optionalCount++
				break
			}
		}
	}
	breakdown.OptionalIngredients = optionalCount * 2 // 2 points per optional ingredient

	// Calculate time bonus (only if all basic ingredients present)
	if missingBasicCount == 0 && timeRemaining > 15*time.Second {
		breakdown.TimeBonus = 5
		gs.TotalTimeBonus += 5
	}

	// Calculate total
	breakdown.TotalPoints = breakdown.BasePoints + breakdown.OptionalIngredients + breakdown.TimeBonus

	// Update best combo
	if breakdown.TotalPoints > gs.BestCombo {
		gs.BestCombo = breakdown.TotalPoints
	}

	// Record completion
	gs.DishesCompleted++
	gs.Score += breakdown.TotalPoints

	return breakdown.TotalPoints, breakdown
}

// ScoreBreakdown shows how points were calculated
type ScoreBreakdown struct {
	BasePoints          int
	OptionalIngredients int
	TimeBonus           int
	MissingPenalty      int
	TotalPoints         int
}

// GetSuccessRate returns the success rate as a percentage
func (gs *GameState) GetSuccessRate() float64 {
	if gs.DishesAttempted == 0 {
		return 0
	}
	return (float64(gs.DishesCompleted) / float64(gs.DishesAttempted)) * 100
}

// GetAverageTimePerDish returns the average time per dish
func (gs *GameState) GetAverageTimePerDish() time.Duration {
	if gs.DishesCompleted == 0 {
		return 0
	}
	sessionDuration := gs.GetSessionDuration()
	return sessionDuration / time.Duration(gs.DishesCompleted)
}
