package ui

import (
	"fmt"

	"github.com/fatih/color"
)

// Color scheme for different categories
var (
	// Category colors
	ColorIngredient = color.New(color.FgGreen)
	ColorTool       = color.New(color.FgMagenta)
	ColorConcept    = color.New(color.FgYellow)
	ColorSpice      = color.New(color.FgHiYellow)
	ColorUnknown    = color.New(color.FgHiBlack)

	// UI element colors
	ColorSuccess = color.New(color.FgGreen, color.Bold)
	ColorWarning = color.New(color.FgYellow)
	ColorError   = color.New(color.FgRed)
	ColorInfo    = color.New(color.FgCyan)
	ColorTitle   = color.New(color.FgCyan, color.Bold)
	ColorPoints  = color.New(color.FgGreen, color.Bold)
)

// PrintBanner prints the game banner
func PrintBanner() {
	green := color.New(color.FgGreen, color.Bold)
	yellow := color.New(color.FgYellow)

	fmt.Println()
	green.Println("╔═══════════════════════════════════════════════════════════╗")
	green.Println("║                                                           ║")
	green.Println("║           🥒  CUCUMBER KITCHEN CLI GAME  🥒                ║")
	green.Println("║                                                           ║")
	green.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	yellow.Println("Welcome, Chef! 👨‍🍳")
	fmt.Println()
}

// PrintWelcomeInstructions prints the welcome instructions
func PrintWelcomeInstructions() {
	fmt.Println("Combine ingredients and tools to create delicious dishes!")
	fmt.Println()
	fmt.Println("📖 How to play:")
	fmt.Println("   • Type ingredients separated by + (e.g., cucumber + tomato + oil)")
	fmt.Println("   • Use tools like knife, pan, or blender to prepare ingredients")
	fmt.Println("   • Discover new recipes and earn points!")
	fmt.Println()
	PrintAvailableCommands()
	ColorInfo.Println("Let's start cooking! Try: knife + cucumber + tomato + oil")
	fmt.Println()
}

// PrintAvailableCommands prints the list of available commands
func PrintAvailableCommands() {
	fmt.Println("💡 Commands:")
	fmt.Println("   • recipes  - Show discovered recipes")
	fmt.Println("   • words    - Show known ingredients and tools")
	fmt.Println("   • score    - Show your current score")
	fmt.Println("   • help     - Show this help message")
	fmt.Println("   • clear    - Clear the screen")
	fmt.Println("   • exit     - Exit the game")
	fmt.Println()
}

// PrintSuccess prints a success message
func PrintSuccess(message string) {
	ColorSuccess.Println(message)
}

// PrintWarning prints a warning message
func PrintWarning(message string) {
	ColorWarning.Println(message)
}

// PrintError prints an error message
func PrintError(message string) {
	ColorError.Println(message)
}

// PrintInfo prints an info message
func PrintInfo(message string) {
	ColorInfo.Println(message)
}

// PrintTitle prints a section title
func PrintTitle(title string) {
	ColorTitle.Println(title)
}

// PrintSeparator prints a visual separator
func PrintSeparator() {
	fmt.Println("─────────────────────────")
}

// FormatCategory returns the colored category name
func FormatCategory(category string) string {
	switch category {
	case "ingredient":
		return ColorIngredient.Sprint("🟩 Ingredients")
	case "tool":
		return ColorTool.Sprint("🟪 Tools")
	case "concept":
		return ColorConcept.Sprint("🟨 Concepts")
	case "spice":
		return ColorSpice.Sprint("🟧 Spices")
	default:
		return ColorUnknown.Sprint("⚫ Unknown")
	}
}

// FormatPoints formats points with color
func FormatPoints(points int) string {
	return ColorPoints.Sprintf("+%d points", points)
}

// FormatScore formats the total score
func FormatScore(score int) string {
	return ColorPoints.Sprintf("Total score: %d", score)
}

// PrintRecipeDiscovery prints a recipe discovery celebration
func PrintRecipeDiscovery(recipeName string, emoji string, points int, score int) {
	ColorSuccess.Printf("%s You made: %s! (%s)\n", emoji, recipeName, FormatPoints(points))
	fmt.Println()
	ColorInfo.Printf("🎉 New recipe discovered! %s\n", FormatScore(score))
}

// PrintRecipeRepeat prints a recipe repeat message
func PrintRecipeRepeat(recipeName string, emoji string, points int, timesCreated int, score int) {
	ColorWarning.Printf("%s You made: %s again. (%s)\n", emoji, recipeName, FormatPoints(points))
	fmt.Printf("Times created: %d | %s\n", timesCreated, FormatScore(score))
}

// PrintHint prints a hint message
func PrintHint(hint string) {
	ColorInfo.Println(hint)
}

// PrintEmptyLine prints an empty line for spacing
func PrintEmptyLine() {
	fmt.Println()
}

// Timer display colors
var (
	ColorTimerGood    = color.New(color.FgGreen, color.Bold)
	ColorTimerWarning = color.New(color.FgYellow, color.Bold)
	ColorTimerDanger  = color.New(color.FgRed, color.Bold)
)

// FormatTimer formats a timer with color based on remaining time
func FormatTimer(label string, seconds int, maxSeconds int) string {
	var c *color.Color
	percent := float64(seconds) / float64(maxSeconds) * 100

	if percent > 66 {
		c = ColorTimerGood
	} else if percent > 33 {
		c = ColorTimerWarning
	} else {
		c = ColorTimerDanger
	}

	minutes := seconds / 60
	secs := seconds % 60

	if minutes > 0 {
		return c.Sprintf("%s: %d:%02d", label, minutes, secs)
	}
	return c.Sprintf("%s: %ds", label, secs)
}

// FormatDishTimer formats the dish timer specifically
func FormatDishTimer(seconds int) string {
	return FormatTimer("Dish", seconds, 30)
}

// FormatGameTimer formats the game timer specifically
func FormatGameTimer(seconds int) string {
	return FormatTimer("Game", seconds, 300)
}

// PrintTimers prints both timers on one line
func PrintTimers(gameSeconds, dishSeconds int) {
	gameTimer := FormatGameTimer(gameSeconds)
	dishTimer := FormatDishTimer(dishSeconds)
	fmt.Printf("\r⏱️  %s  |  %s  ", gameTimer, dishTimer)
}

// PrintOrder prints the current order prominently
func PrintOrder(recipeName, emoji string, ingredientCount int) {
	ColorTitle.Println("\n╔═══════════════════════════════════════════════════════════╗")
	ColorTitle.Printf("║  📋 ORDER: %s %s", emoji, recipeName)
	// Pad to align with box
	padding := 54 - len(recipeName) - len(emoji)
	if padding > 0 {
		fmt.Print(string(make([]byte, padding)))
	}
	ColorTitle.Println("║")
	ColorTitle.Println("╚═══════════════════════════════════════════════════════════╝")
	ColorInfo.Printf("   ⏰ You have 30 seconds! (%d basic ingredients needed)\n", ingredientCount)
	fmt.Println()
}

// PrintDishResult prints the result of a dish attempt
func PrintDishResult(resultType string, recipeName, emoji string, breakdown map[string]int, totalPoints int) {
	fmt.Println()

	switch resultType {
	case "perfect":
		ColorSuccess.Printf("🌟 PERFECT! %s %s\n", emoji, recipeName)
		ColorSuccess.Println("✨ All ingredients + optionals!")
	case "good":
		ColorSuccess.Printf("✅ GOOD! %s %s\n", emoji, recipeName)
		ColorInfo.Println("All basic ingredients present!")
	case "almost":
		ColorWarning.Printf("⚠️  ALMOST! %s %s\n", emoji, recipeName)
		ColorWarning.Println("Missing one basic ingredient (half points)")
	case "wrong":
		ColorError.Println("❌ WRONG DISH!")
		ColorError.Println("Missing multiple ingredients or wrong recipe")
	case "timeout":
		ColorError.Println("⏱️  TIME'S UP!")
		ColorError.Println("Too slow! Moving to next order...")
	default:
		ColorError.Println("❌ FAILED!")
	}

	// Show point breakdown if points were earned
	if totalPoints > 0 {
		fmt.Println()
		ColorInfo.Println("📊 Points Breakdown:")
		if base, ok := breakdown["base"]; ok && base > 0 {
			fmt.Printf("   Base points: +%d\n", base)
		}
		if optional, ok := breakdown["optional"]; ok && optional > 0 {
			fmt.Printf("   Optional ingredients: +%d\n", optional)
		}
		if timeBonus, ok := breakdown["time"]; ok && timeBonus > 0 {
			ColorSuccess.Printf("   ⚡ Time bonus: +%d\n", timeBonus)
		}
		ColorPoints.Printf("\n   Total: +%d points\n", totalPoints)
	} else {
		ColorError.Println("\n   No points earned")
	}

	fmt.Println()
}

// PrintGameSummary prints the end-game summary
func PrintGameSummary(stats map[string]interface{}) {
	fmt.Println()
	ColorTitle.Println("╔═══════════════════════════════════════════════════════════╗")
	ColorTitle.Println("║                    🎮 GAME OVER! 🎮                       ║")
	ColorTitle.Println("╚═══════════════════════════════════════════════════════════╝")
	fmt.Println()

	ColorSuccess.Printf("🏆 Final Score: %d points\n", stats["score"])
	fmt.Println()

	ColorInfo.Println("📊 Statistics:")
	PrintSeparator()
	fmt.Printf("   Dishes completed: %d\n", stats["completed"])
	fmt.Printf("   Dishes attempted: %d\n", stats["attempted"])

	if successRate, ok := stats["successRate"].(float64); ok {
		fmt.Printf("   Success rate: %.1f%%\n", successRate)
	}

	if bestCombo, ok := stats["bestCombo"].(int); ok && bestCombo > 0 {
		ColorSuccess.Printf("   Best combo: %d points\n", bestCombo)
	}

	if timeBonus, ok := stats["timeBonus"].(int); ok && timeBonus > 0 {
		fmt.Printf("   Total time bonuses: +%d\n", timeBonus)
	}

	fmt.Println()
	ColorWarning.Println("Thanks for playing! 🥒👨‍🍳")
	fmt.Println()
}

// ClearLine clears the current line (for timer updates)
func ClearLine() {
	fmt.Print("\r\033[K")
}
