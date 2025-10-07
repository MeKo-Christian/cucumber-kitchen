package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/meko-christian/cucumber-kitchen/internal/engine"
	"github.com/meko-christian/cucumber-kitchen/internal/state"
	"github.com/meko-christian/cucumber-kitchen/internal/ui"
	"github.com/spf13/cobra"
)

var playCmd = &cobra.Command{
	Use:   "play",
	Short: "Start the Cucumber Kitchen game",
	Long: `Enter the Cucumber Kitchen and start cooking!
Race against the clock to prepare ordered dishes in 5 minutes.`,
	Run: func(cmd *cobra.Command, args []string) {
		startTimedGame()
	},
}

func init() {
	rootCmd.AddCommand(playCmd)
}

func startTimedGame() {
	// Load dictionary
	dict, err := engine.LoadDictionary("data/dictionary.yaml")
	if err != nil {
		log.Fatalf("Failed to load dictionary: %v", err)
	}

	// Create game state
	gameState := state.NewGameState()

	// Create timer manager (5 minutes game, 30 seconds per dish)
	timerManager := state.NewGameTimerManager(5*time.Minute, 30*time.Second)

	// Print welcome banner
	printTimedGameBanner()

	// Wait for player to be ready
	fmt.Print("Press ENTER to start the game...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	fmt.Println()

	// Start the timers
	timerManager.StartGame()

	// Select first order
	order := gameState.SelectProgressiveOrder(dict)
	if order == nil {
		log.Fatal("Failed to select initial order")
	}
	ui.PrintOrder(order.Name, order.Emoji, len(order.Ingredients))

	// Create channels
	inputChan := make(chan string)
	quitChan := make(chan bool)

	// Start input goroutine
	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			select {
			case <-quitChan:
				return
			default:
				input, err := reader.ReadString('\n')
				if err != nil {
					continue
				}
				inputChan <- strings.TrimSpace(input)
			}
		}
	}()

	// Print initial timer display
	fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
		formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
		formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))

	// Main game loop
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	gameOver := false
	lastTimerPrint := time.Now()
	waitingForInput := true

	for !gameOver {
		select {
		case <-ticker.C:
			// Check if game timer expired
			if timerManager.IsGameOver() {
				gameOver = true
				break
			}

			// Check if dish timer expired
			if timerManager.IsDishTimeUp() {
				handleDishTimeout(gameState, timerManager, dict)
				order = gameState.GetCurrentOrder()
				if order != nil {
					ui.PrintOrder(order.Name, order.Emoji, len(order.Ingredients))
					// Reprint timer line and prompt
					fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
						formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
						formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
					lastTimerPrint = time.Now()
					waitingForInput = true
				}
			}

			// Only update timer if we're waiting for input (not actively processing)
			// Update in place using ANSI codes - save cursor, move up, update, restore cursor
			if waitingForInput && time.Since(lastTimerPrint) >= 1*time.Second {
				// Save cursor position, move up, clear line, print timer, restore cursor
				fmt.Printf("\0337\033[1A\r\033[K⏱️  Game: %s | Dish: %s\0338",
					formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
					formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
				lastTimerPrint = time.Now()
			}

		case input := <-inputChan:
			waitingForInput = false // Stop timer updates while processing
			fmt.Printf("\r\033[K🥒 >>> %s\n", input)

			if input == "" {
				// Reprint timer line and prompt
				fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
					formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
					formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
				waitingForInput = true
				lastTimerPrint = time.Now()
				continue
			}

			// Handle quit command
			if input == "quit" || input == "exit" {
				gameOver = true
				fmt.Println("\n👋 Quitting game...")
				break
			}

			// Handle slash commands (e.g., /ingredients, /tools, /recipes, /hint)
			if strings.HasPrefix(input, "/") {
				timerManager.PauseAll()
				handled := handleSlashCommand(input, dict, gameState)
				if !handled {
					ui.ColorError.Printf("❌ Unknown command: %s\n", input)
					fmt.Println()
					ui.ColorInfo.Println("Available commands: /ingredients, /tools, /recipes, /hint")
					fmt.Println()
				}
				fmt.Print("Press ENTER to continue...")
				bufio.NewReader(os.Stdin).ReadBytes('\n')
				timerManager.ResumeAll()
				order = gameState.GetCurrentOrder()
				if order != nil {
					ui.PrintOrder(order.Name, order.Emoji, len(order.Ingredients))
				}
				// Reprint timer line and prompt
				fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
					formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
					formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
				waitingForInput = true
				lastTimerPrint = time.Now()
				continue
			}

			// Handle help command
			if input == "help" {
				timerManager.PauseAll()
				printGameHelp()
				fmt.Print("\nPress ENTER to continue...")
				bufio.NewReader(os.Stdin).ReadBytes('\n')
				timerManager.ResumeAll()
				order = gameState.GetCurrentOrder()
				if order != nil {
					ui.PrintOrder(order.Name, order.Emoji, len(order.Ingredients))
				}
				// Reprint timer line and prompt
				fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
					formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
					formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
				waitingForInput = true
				lastTimerPrint = time.Now()
				continue
			}

			// Process ingredient combination
			handleIngredientInput(input, gameState, timerManager, dict)

			// Get next order if current is complete
			order = gameState.GetCurrentOrder()
			if order != nil {
				ui.PrintOrder(order.Name, order.Emoji, len(order.Ingredients))
			}

			// Reprint timer line and prompt
			fmt.Printf("⏱️  Game: %s | Dish: %s\n🥒 >>> ",
				formatTimerDisplay(timerManager.GameTimer().RemainingSeconds(), 300),
				formatTimerDisplay(timerManager.DishTimer().RemainingSeconds(), 30))
			waitingForInput = true
			lastTimerPrint = time.Now()
		}
	}

	// Stop input goroutine
	close(quitChan)

	// Stop timers
	timerManager.StopAll()

	// Clear timer line
	ui.ClearLine()
	fmt.Println()

	// Print final summary
	printGameSummary(gameState)
}

func handleIngredientInput(input string, gameState *state.GameState, timerManager *state.GameTimerManager, dict *engine.Dictionary) {
	order := gameState.GetCurrentOrder()
	if order == nil {
		ui.PrintError("No current order!")
		return
	}

	// Parse ingredients
	words := engine.ParseInput(input)
	if len(words) == 0 {
		ui.PrintWarning("⚠️  Please enter ingredients separated by + or spaces")
		return
	}

	// Show what was entered
	fmt.Println()
	fmt.Println(ui.ShowColoredCombination(words, dict))
	fmt.Println()

	// Get remaining time for time bonus calculation
	timeRemaining := timerManager.DishTimer().Remaining()

	// Calculate score for the attempt
	totalPoints, breakdown := gameState.CalculateDishScore(order, words, timeRemaining)

	// Determine result type
	resultType := determineResultType(order, words, totalPoints, breakdown)

	// Show result
	ui.PrintDishResult(
		resultType,
		order.Name,
		order.Emoji,
		map[string]int{
			"base":     breakdown.BasePoints,
			"optional": breakdown.OptionalIngredients,
			"time":     breakdown.TimeBonus,
		},
		totalPoints,
	)

	// Show current score
	ui.ColorPoints.Printf("💰 Current Score: %d points\n", gameState.Score)
	fmt.Println()

	// Reset dish timer and get new order
	timerManager.ResetDishTimer()
	newOrder := gameState.SelectProgressiveOrder(dict)
	if newOrder == nil {
		ui.PrintError("No more orders available!")
	}
}

func determineResultType(order *engine.Recipe, providedIngredients []string, points int, breakdown state.ScoreBreakdown) string {
	// Count missing basic ingredients
	missingBasic := 0
	for _, required := range order.Ingredients {
		found := false
		for _, provided := range providedIngredients {
			if provided == required {
				found = true
				break
			}
		}
		if !found {
			missingBasic++
		}
	}

	// Check if all optionals are present
	hasAllOptionals := true
	if len(order.OptionalIngredients) > 0 {
		for _, optional := range order.OptionalIngredients {
			found := false
			for _, provided := range providedIngredients {
				if provided == optional {
					found = true
					break
				}
			}
			if !found {
				hasAllOptionals = false
				break
			}
		}
	}

	if missingBasic == 0 && hasAllOptionals && len(order.OptionalIngredients) > 0 {
		return "perfect"
	} else if missingBasic == 0 {
		return "good"
	} else if missingBasic == 1 {
		return "almost"
	}
	return "wrong"
}

func handleDishTimeout(gameState *state.GameState, timerManager *state.GameTimerManager, dict *engine.Dictionary) {
	ui.ClearLine()
	fmt.Println()

	order := gameState.GetCurrentOrder()
	if order != nil {
		ui.PrintDishResult("timeout", order.Name, order.Emoji, map[string]int{}, 0)
	}

	// Reset dish timer and get new order
	timerManager.ResetDishTimer()
	newOrder := gameState.SelectProgressiveOrder(dict)
	if newOrder == nil {
		ui.PrintError("No more orders available!")
	}
}

func printTimedGameBanner() {
	ui.PrintBanner()
	fmt.Println("⏱️  TIMED CHALLENGE MODE ⏱️")
	fmt.Println()
	ui.PrintSeparator()
	fmt.Println("🎯 Objective: Complete as many dishes as possible in 5 minutes!")
	fmt.Println()
	fmt.Println("📋 How it works:")
	fmt.Println("   • You'll receive orders for specific dishes")
	fmt.Println("   • Each dish must be completed within 30 seconds")
	fmt.Println("   • Enter ingredients separated by + or spaces")
	fmt.Println("   • Full points: all basic ingredients present")
	fmt.Println("   • Bonus: +2 points per optional ingredient")
	fmt.Println("   • Time bonus: +5 points if >15 seconds remain")
	fmt.Println("   • Half points: if exactly 1 basic ingredient missing")
	fmt.Println()
	fmt.Println("💡 Commands during game:")
	fmt.Println("   • /ingredients, /tools, /recipes, /hint - Helper commands (pauses timer)")
	fmt.Println("   • help - Show full help")
	fmt.Println("   • quit - Exit the game")
	fmt.Println()
	ui.PrintSeparator()
	fmt.Println()
}

func printGameHelp() {
	fmt.Println()
	ui.PrintTitle("💡 Game Help")
	ui.PrintSeparator()
	fmt.Println("\n📝 How to Play:")
	fmt.Println("• Enter ingredients for the current order")
	fmt.Println("• Separate with + or spaces (e.g., cucumber tomato oil)")
	fmt.Println("• Don't forget tools like 'knife' if needed!")
	fmt.Println("• Optional ingredients give bonus points (+2 each)")
	fmt.Println("• Fast completion (>15s left) gives time bonus (+5)")
	fmt.Println("\n🔧 Slash Commands (pauses timer):")
	fmt.Println("• /ingredients - Show all available ingredients")
	fmt.Println("• /tools - Show all available tools")
	fmt.Println("• /recipes - Show discovered recipes (/recipes all for spoilers)")
	fmt.Println("• /hint - Get a hint for current order (costs 2 points)")
	fmt.Println("\n⌨️  Other Commands:")
	fmt.Println("• help - Show this help")
	fmt.Println("• quit - Exit the game")
	ui.PrintSeparator()
}

func printGameSummary(gameState *state.GameState) {
	stats := map[string]interface{}{
		"score":       gameState.Score,
		"completed":   gameState.DishesCompleted,
		"attempted":   gameState.DishesAttempted,
		"successRate": gameState.GetSuccessRate(),
		"bestCombo":   gameState.BestCombo,
		"timeBonus":   gameState.TotalTimeBonus,
	}

	ui.PrintGameSummary(stats)
}

// formatTimerDisplay formats a timer with color based on remaining time
func formatTimerDisplay(seconds, maxSeconds int) string {
	percent := float64(seconds) / float64(maxSeconds) * 100

	var colorCode string
	if percent > 66 {
		colorCode = "\033[32m" // Green
	} else if percent > 33 {
		colorCode = "\033[33m" // Yellow
	} else {
		colorCode = "\033[31m" // Red
	}
	resetCode := "\033[0m"

	minutes := seconds / 60
	secs := seconds % 60

	if minutes > 0 {
		return fmt.Sprintf("%s%d:%02d%s", colorCode, minutes, secs, resetCode)
	}
	return fmt.Sprintf("%s%ds%s", colorCode, secs, resetCode)
}

// handleSlashCommand processes slash commands during gameplay
func handleSlashCommand(cmd string, dict *engine.Dictionary, gameState *state.GameState) bool {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return false
	}

	command := strings.ToLower(parts[0])

	switch command {
	case "/ingredients":
		showIngredientsCommand(dict, parts[1:])
		return true
	case "/tools":
		showToolsCommand(dict)
		return true
	case "/recipes":
		showRecipesCommand(dict, gameState, parts[1:])
		return true
	case "/hint":
		showHintCommand(dict, gameState)
		return true
	default:
		return false
	}
}

// showIngredientsCommand shows all available ingredients
func showIngredientsCommand(dict *engine.Dictionary, args []string) {
	fmt.Println()
	ui.PrintTitle("🟩 Available Ingredients")
	ui.PrintSeparator()
	fmt.Println()

	// Check if filtering by category
	filter := ""
	if len(args) > 0 {
		filter = strings.ToLower(args[0])
	}

	if filter == "" || filter == "ingredients" {
		fmt.Println("Ingredients:")
		for i, word := range dict.Categories.Ingredients {
			if i > 0 && i%5 == 0 {
				fmt.Println()
			}
			ui.ColorIngredient.Printf("  %s %s", word.Emoji, word.Name)
			if word.RequiresPrep {
				ui.ColorWarning.Print(" (needs prep)")
			}
			if (i+1)%5 != 0 && i < len(dict.Categories.Ingredients)-1 {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}

	if filter == "" || filter == "spices" {
		fmt.Println("\nSpices:")
		for i, word := range dict.Categories.Spices {
			if i > 0 && i%5 == 0 {
				fmt.Println()
			}
			ui.ColorSpice.Printf("  %s %s", word.Emoji, word.Name)
			if (i+1)%5 != 0 && i < len(dict.Categories.Spices)-1 {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}

	fmt.Printf("\nTotal: %d ingredients, %d spices\n",
		len(dict.Categories.Ingredients), len(dict.Categories.Spices))
	fmt.Println()
}

// showToolsCommand shows all available tools
func showToolsCommand(dict *engine.Dictionary) {
	fmt.Println()
	ui.PrintTitle("🟪 Available Tools")
	ui.PrintSeparator()
	fmt.Println()

	for i, word := range dict.Categories.Tools {
		if i > 0 && i%5 == 0 {
			fmt.Println()
		}
		ui.ColorTool.Printf("  %s %s", word.Emoji, word.Name)
		if (i+1)%5 != 0 && i < len(dict.Categories.Tools)-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()

	fmt.Printf("\nTotal: %d tools\n", len(dict.Categories.Tools))
	fmt.Println()
	ui.ColorInfo.Println("💡 Tip: Some ingredients require specific tools for preparation!")
	fmt.Println()
}

// showRecipesCommand shows recipes (discovered only by default)
func showRecipesCommand(dict *engine.Dictionary, gameState *state.GameState, args []string) {
	fmt.Println()

	// Check if "all" flag is provided
	showAll := false
	if len(args) > 0 && strings.ToLower(args[0]) == "all" {
		showAll = true
	}

	if showAll {
		ui.PrintTitle("📖 All Recipes (SPOILERS!)")
		ui.PrintSeparator()
		fmt.Println()

		for _, recipe := range dict.Recipes {
			ui.ColorSuccess.Printf("%s %s", recipe.Emoji, recipe.Name)
			fmt.Printf(" (%d points)\n", recipe.BasePoints)
			fmt.Print("   Basic: ")
			for i, ing := range recipe.Ingredients {
				if i > 0 {
					fmt.Print(", ")
				}
				fmt.Print(ing)
			}
			if len(recipe.OptionalIngredients) > 0 {
				fmt.Print(" | Optional: ")
				for i, ing := range recipe.OptionalIngredients {
					if i > 0 {
						fmt.Print(", ")
					}
					fmt.Print(ing)
				}
			}
			if len(recipe.Tools) > 0 {
				fmt.Print(" | Tools: ")
				for i, tool := range recipe.Tools {
					if i > 0 {
						fmt.Print(", ")
					}
					fmt.Print(tool)
				}
			}
			fmt.Println()
			fmt.Println()
		}

		fmt.Printf("Total: %d recipes\n", len(dict.Recipes))
	} else {
		ui.PrintTitle("📖 Discovered Recipes")
		ui.PrintSeparator()
		fmt.Println()

		if len(gameState.DiscoveredRecipes) == 0 {
			ui.ColorWarning.Println("No recipes discovered yet!")
			fmt.Println()
			ui.ColorInfo.Println("💡 Tip: Use '/recipes all' to see all recipes (spoilers!)")
		} else {
			for _, recipeName := range gameState.DiscoveredRecipes {
				recipe, found := dict.GetRecipeByName(recipeName)
				if !found {
					continue
				}

				ui.ColorSuccess.Printf("%s %s", recipe.Emoji, recipe.Name)
				fmt.Printf(" (%d points)\n", recipe.BasePoints)
				fmt.Printf("   Times created: %d\n", gameState.GetTimesCreated(recipeName))
				fmt.Println()
			}

			fmt.Printf("Discovered: %d/%d recipes\n", len(gameState.DiscoveredRecipes), len(dict.Recipes))
		}
	}

	fmt.Println()
}

// showHintCommand shows a hint for the current order (with penalty)
func showHintCommand(dict *engine.Dictionary, gameState *state.GameState) {
	fmt.Println()

	order := gameState.GetCurrentOrder()
	if order == nil {
		ui.ColorError.Println("❌ No current order!")
		fmt.Println()
		return
	}

	// Check if hint was already used for this dish (simple check - could be improved)
	if gameState.Score < 2 {
		ui.ColorError.Println("❌ Not enough points for a hint! (Costs 2 points)")
		fmt.Println()
		return
	}

	ui.PrintTitle("💡 Hint")
	ui.PrintSeparator()
	fmt.Println()

	// Reveal one basic ingredient (prefer non-cucumber ingredients)
	if len(order.Ingredients) > 0 {
		// Try to find a non-cucumber ingredient first
		var selectedIngredient string
		nonCucumberIngredients := []string{}

		for _, ing := range order.Ingredients {
			if ing != "cucumber" {
				nonCucumberIngredients = append(nonCucumberIngredients, ing)
			}
		}

		// If there are non-cucumber ingredients, pick from those
		if len(nonCucumberIngredients) > 0 {
			randomIndex := time.Now().UnixNano() % int64(len(nonCucumberIngredients))
			selectedIngredient = nonCucumberIngredients[randomIndex]
		} else {
			// All ingredients are cucumber, so reveal it
			selectedIngredient = order.Ingredients[0]
		}

		word, category, found := dict.GetWordByName(selectedIngredient)
		if found {
			ui.ColorInfo.Print("💡 One ingredient you need: ")
			switch category {
			case "ingredient":
				ui.ColorIngredient.Printf("%s %s", word.Emoji, word.Name)
			case "spice":
				ui.ColorSpice.Printf("%s %s", word.Emoji, word.Name)
			default:
				fmt.Printf("%s %s", word.Emoji, word.Name)
			}
			fmt.Println()
		} else {
			ui.ColorInfo.Printf("💡 One ingredient you need: %s\n", selectedIngredient)
		}

		// Apply penalty
		gameState.Score -= 2
		ui.ColorWarning.Printf("\n⚠️  Hint cost: -2 points (Current score: %d)\n", gameState.Score)
	} else {
		ui.ColorError.Println("❌ No ingredients to hint about!")
	}

	fmt.Println()
	ui.ColorInfo.Println("💡 Remember: You need ALL basic ingredients to complete the dish!")
	fmt.Println()
}
