package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/meko-christian/cucumber-kitchen/internal/engine"
	"github.com/meko-christian/cucumber-kitchen/internal/state"
)

// GameContext holds the test context for scenarios
type GameContext struct {
	dictionary    *engine.Dictionary
	gameState     *state.GameState
	lastResult    *engine.RecipeResult
	lastPoints    int
	previousScore int
}

// reset clears the game context for a new scenario
func (gc *GameContext) reset() {
	gc.dictionary = nil
	gc.gameState = nil
	gc.lastResult = nil
	gc.lastPoints = 0
	gc.previousScore = 0
}

// theGameIsInitializedWithTheDictionary loads the dictionary
func (gc *GameContext) theGameIsInitializedWithTheDictionary() error {
	dict, err := engine.LoadDictionary("data/dictionary.yaml")
	if err != nil {
		return fmt.Errorf("failed to load dictionary: %w", err)
	}
	gc.dictionary = dict
	gc.gameState = state.NewGameState()
	return nil
}

// iCombine processes a recipe combination
func (gc *GameContext) iCombine(input string) error {
	if gc.dictionary == nil || gc.gameState == nil {
		return fmt.Errorf("game not initialized")
	}

	// Store previous score to track changes
	gc.previousScore = gc.gameState.Score

	// Validate recipe
	gc.lastResult = engine.ValidateRecipe(input, gc.dictionary)

	// If successful, record the dish
	if gc.lastResult.Type == engine.ResultSuccess {
		points, _, _ := gc.gameState.RecordDish(gc.lastResult.Recipe)
		gc.lastPoints = points
	} else {
		gc.lastPoints = 0
	}

	return nil
}

// iShouldSee verifies the recipe name
func (gc *GameContext) iShouldSee(recipeName string) error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	if gc.lastResult.Type != engine.ResultSuccess {
		return fmt.Errorf("expected success but got %s: %s", gc.lastResult.Type, gc.lastResult.Message)
	}

	if gc.lastResult.Recipe.Name != recipeName {
		return fmt.Errorf("expected recipe '%s' but got '%s'", recipeName, gc.lastResult.Recipe.Name)
	}

	return nil
}

// myScoreShouldIncreaseBy verifies point increase
func (gc *GameContext) myScoreShouldIncreaseBy(points int) error {
	if gc.lastPoints != points {
		return fmt.Errorf("expected %d points but got %d", points, gc.lastPoints)
	}
	return nil
}

// myScoreShouldNotChange verifies score didn't change
func (gc *GameContext) myScoreShouldNotChange() error {
	if gc.gameState.Score != gc.previousScore {
		return fmt.Errorf("expected score to remain %d but got %d", gc.previousScore, gc.gameState.Score)
	}
	return nil
}

// myTotalScoreShouldBe verifies total score
func (gc *GameContext) myTotalScoreShouldBe(expectedScore int) error {
	if gc.gameState.Score != expectedScore {
		return fmt.Errorf("expected total score %d but got %d", expectedScore, gc.gameState.Score)
	}
	return nil
}

// iShouldSeeAMissingToolWarning verifies missing tool warning
func (gc *GameContext) iShouldSeeAMissingToolWarning() error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	if gc.lastResult.Type != engine.ResultMissingTool {
		return fmt.Errorf("expected missing tool warning but got %s", gc.lastResult.Type)
	}

	return nil
}

// theWarningShouldMention verifies a specific word is in the warning
func (gc *GameContext) theWarningShouldMention(word string) error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	message := strings.ToLower(gc.lastResult.Message)
	wordLower := strings.ToLower(word)

	// Check in message
	if strings.Contains(message, wordLower) {
		return nil
	}

	// Check in missing tools list
	for _, tool := range gc.lastResult.MissingTools {
		if strings.ToLower(tool) == wordLower {
			return nil
		}
	}

	return fmt.Errorf("expected warning to mention '%s' but it didn't", word)
}

// theWarningShouldMentionEither verifies one of two words is mentioned
func (gc *GameContext) theWarningShouldMentionEither(word1, word2 string) error {
	err1 := gc.theWarningShouldMention(word1)
	if err1 == nil {
		return nil
	}

	err2 := gc.theWarningShouldMention(word2)
	if err2 == nil {
		return nil
	}

	return fmt.Errorf("expected warning to mention either '%s' or '%s' but it mentioned neither", word1, word2)
}

// iShouldSeeAnUnknownWordError verifies unknown word error
func (gc *GameContext) iShouldSeeAnUnknownWordError() error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	if gc.lastResult.Type != engine.ResultUnknownWord {
		return fmt.Errorf("expected unknown word error but got %s", gc.lastResult.Type)
	}

	return nil
}

// iShouldSeeANoMatchError verifies no match error
func (gc *GameContext) iShouldSeeANoMatchError() error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	if gc.lastResult.Type != engine.ResultNoMatch {
		return fmt.Errorf("expected no match error but got %s", gc.lastResult.Type)
	}

	return nil
}

// iShouldSeeAnErrorMessage verifies any error message
func (gc *GameContext) iShouldSeeAnErrorMessage() error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	if gc.lastResult.Type == engine.ResultSuccess {
		return fmt.Errorf("expected an error but got success")
	}

	return nil
}

// theErrorShouldMention verifies error mentions a word
func (gc *GameContext) theErrorShouldMention(word string) error {
	if gc.lastResult == nil {
		return fmt.Errorf("no result available")
	}

	message := strings.ToLower(gc.lastResult.Message)
	wordLower := strings.ToLower(word)

	// Check in message
	if strings.Contains(message, wordLower) {
		return nil
	}

	// Check in unknown words list
	for _, unknownWord := range gc.lastResult.UnknownWords {
		if strings.ToLower(unknownWord) == wordLower {
			return nil
		}
	}

	return fmt.Errorf("expected error to mention '%s' but it didn't", word)
}

// iShouldHaveDiscovered verifies recipe discovery count
func (gc *GameContext) iShouldHaveDiscovered(count int) error {
	discovered := gc.gameState.GetDiscoveredRecipesCount()
	if discovered != count {
		return fmt.Errorf("expected %d discovered recipes but got %d", count, discovered)
	}
	return nil
}

// iShouldHaveMade verifies total dishes made
func (gc *GameContext) iShouldHaveMade(count int) error {
	if gc.gameState.TotalDishes != count {
		return fmt.Errorf("expected %d total dishes but got %d", count, gc.gameState.TotalDishes)
	}
	return nil
}

// theDiscoveredRecipesShouldInclude verifies a recipe is discovered
func (gc *GameContext) theDiscoveredRecipesShouldInclude(recipeName string) error {
	if !gc.gameState.HasDiscovered(recipeName) {
		return fmt.Errorf("expected to have discovered '%s' but didn't", recipeName)
	}
	return nil
}

// theNthDiscoveredRecipeShouldBe returns a step function for checking nth recipe
func (gc *GameContext) theNthDiscoveredRecipeShouldBe(index int, recipeName string) error {
	if len(gc.gameState.DiscoveredRecipes) <= index {
		return fmt.Errorf("not enough discovered recipes (have %d, need at least %d)",
			len(gc.gameState.DiscoveredRecipes), index+1)
	}

	actual := gc.gameState.DiscoveredRecipes[index]
	if actual != recipeName {
		return fmt.Errorf("expected recipe at position %d to be '%s' but got '%s'",
			index+1, recipeName, actual)
	}

	return nil
}

// iSeeMyCurrentScore is a no-op that represents viewing the score
func (gc *GameContext) iSeeMyCurrentScore() error {
	// This step just represents the player checking their score
	// The score is always available in the state
	return nil
}

// theSessionShouldHaveADuration verifies session duration exists
func (gc *GameContext) theSessionShouldHaveADuration() error {
	duration := gc.gameState.GetSessionDuration()
	if duration < 0 {
		return fmt.Errorf("session duration is negative: %v", duration)
	}
	// Give a small buffer for test execution time
	if duration > 1*time.Minute {
		return fmt.Errorf("session duration seems too long for a test: %v", duration)
	}
	return nil
}

// InitializeScenario initializes step definitions
func InitializeScenario(ctx *godog.ScenarioContext) {
	gc := &GameContext{}

	// Background steps
	ctx.Step(`^the game is initialized with the dictionary$`, gc.theGameIsInitializedWithTheDictionary)

	// Input steps
	ctx.Step(`^I combine "([^"]*)"$`, gc.iCombine)

	// Result verification steps
	ctx.Step(`^I should see "([^"]*)"$`, gc.iShouldSee)
	ctx.Step(`^my score should increase by (\d+) points$`, gc.myScoreShouldIncreaseBy)
	ctx.Step(`^my score should not change$`, gc.myScoreShouldNotChange)
	ctx.Step(`^my total score should be (\d+) points$`, gc.myTotalScoreShouldBe)

	// Tool requirement steps
	ctx.Step(`^I should see a missing tool warning$`, gc.iShouldSeeAMissingToolWarning)
	ctx.Step(`^the warning should mention "([^"]*)"$`, gc.theWarningShouldMention)
	ctx.Step(`^the warning should mention either "([^"]*)" or "([^"]*)"$`, gc.theWarningShouldMentionEither)

	// Error handling steps
	ctx.Step(`^I should see an unknown word error$`, gc.iShouldSeeAnUnknownWordError)
	ctx.Step(`^I should see a no match error$`, gc.iShouldSeeANoMatchError)
	ctx.Step(`^I should see an error message$`, gc.iShouldSeeAnErrorMessage)
	ctx.Step(`^the error should mention "([^"]*)"$`, gc.theErrorShouldMention)

	// Discovery and progress steps
	ctx.Step(`^I should have discovered (\d+) recipes$`, gc.iShouldHaveDiscovered)
	ctx.Step(`^I should have made (\d+) dishes total$`, gc.iShouldHaveMade)
	ctx.Step(`^the discovered recipes should include "([^"]*)"$`, gc.theDiscoveredRecipesShouldInclude)
	ctx.Step(`^the first discovered recipe should be "([^"]*)"$`, func(name string) error {
		return gc.theNthDiscoveredRecipeShouldBe(0, name)
	})
	ctx.Step(`^the second discovered recipe should be "([^"]*)"$`, func(name string) error {
		return gc.theNthDiscoveredRecipeShouldBe(1, name)
	})
	ctx.Step(`^the third discovered recipe should be "([^"]*)"$`, func(name string) error {
		return gc.theNthDiscoveredRecipeShouldBe(2, name)
	})

	// Session steps
	ctx.Step(`^I see my current score$`, gc.iSeeMyCurrentScore)
	ctx.Step(`^the session should have a duration$`, gc.theSessionShouldHaveADuration)

	// Hooks
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		gc.reset()
		return ctx, nil
	})
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features"},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run feature tests")
	}
}
