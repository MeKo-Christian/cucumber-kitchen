package ui

import (
	"fmt"
	"strings"

	"github.com/meko-christian/cucumber-kitchen/internal/engine"
)

// FeedbackMessage holds a formatted feedback message
type FeedbackMessage struct {
	Lines []string
}

// Print outputs the feedback message
func (fm *FeedbackMessage) Print() {
	for _, line := range fm.Lines {
		fmt.Println(line)
	}
}

// NewFeedbackMessage creates a new feedback message
func NewFeedbackMessage() *FeedbackMessage {
	return &FeedbackMessage{
		Lines: []string{},
	}
}

// AddLine adds a line to the feedback
func (fm *FeedbackMessage) AddLine(line string) {
	fm.Lines = append(fm.Lines, line)
}

// AddEmptyLine adds spacing
func (fm *FeedbackMessage) AddEmptyLine() {
	fm.Lines = append(fm.Lines, "")
}

// FormatValidationResult formats a recipe validation result into a feedback message
func FormatValidationResult(result *engine.RecipeResult) *FeedbackMessage {
	fm := NewFeedbackMessage()
	fm.AddEmptyLine()

	switch result.Type {
	case engine.ResultSuccess:
		// This is handled separately in the play command with state
		fm.AddLine(ColorSuccess.Sprintf("%s %s", result.Recipe.Emoji, result.Message))

	case engine.ResultMissingTool:
		fm.AddLine(ColorWarning.Sprint(result.Message))
		if len(result.Hints) > 0 {
			for _, hint := range result.Hints {
				fm.AddLine(ColorInfo.Sprint(hint))
			}
		}

	case engine.ResultUnprepared:
		fm.AddLine(ColorWarning.Sprint(result.Message))
		if len(result.Hints) > 0 {
			fm.AddLine(ColorInfo.Sprint("💡 Try adding:"))
			for _, hint := range result.Hints {
				fm.AddLine(ColorInfo.Sprintf("   %s", hint))
			}
		}

	case engine.ResultUnknownWord:
		fm.AddLine(ColorError.Sprint(result.Message))
		if len(result.Hints) > 0 {
			for _, hint := range result.Hints {
				fm.AddLine(ColorInfo.Sprint(hint))
			}
		}

	case engine.ResultNoMatch:
		fm.AddLine(ColorWarning.Sprint(result.Message))
		if len(result.Hints) > 0 {
			for _, hint := range result.Hints {
				fm.AddLine(ColorInfo.Sprint(hint))
			}
		}

	default:
		fm.AddLine(result.Message)
	}

	fm.AddEmptyLine()
	return fm
}

// FormatWordList formats a list of words with emojis
func FormatWordList(words []string, emojis []string) string {
	var parts []string
	for i, word := range words {
		emoji := ""
		if i < len(emojis) {
			emoji = emojis[i]
		}
		if emoji != "" {
			parts = append(parts, fmt.Sprintf("%s %s", word, emoji))
		} else {
			parts = append(parts, word)
		}
	}
	return strings.Join(parts, ", ")
}

// FormatProgressBar creates a simple text-based progress bar
func FormatProgressBar(current, total int, width int) string {
	if total == 0 {
		return "[" + strings.Repeat(" ", width) + "]"
	}

	filled := (current * width) / total
	if filled > width {
		filled = width
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	percentage := (current * 100) / total

	return fmt.Sprintf("[%s] %d%%", bar, percentage)
}

// PrintDiscoveryStats prints recipe discovery statistics with a progress bar
func PrintDiscoveryStats(discovered, total int) {
	ColorTitle.Printf("\n📊 Discovery Progress:\n")
	PrintSeparator()

	// Progress bar
	bar := FormatProgressBar(discovered, total, 20)
	fmt.Printf("%s (%d / %d recipes)\n", bar, discovered, total)

	// Encouragement message
	remaining := total - discovered
	if remaining == 0 {
		ColorSuccess.Println("\n🎉 Congratulations! You've discovered all recipes!")
	} else if discovered >= total/2 {
		ColorInfo.Printf("\n💪 Keep going! Only %d recipes left to discover!\n", remaining)
	} else if discovered > 0 {
		ColorInfo.Printf("\n👍 Good start! %d more recipes to discover.\n", remaining)
	} else {
		ColorInfo.Println("\n🔍 Start combining ingredients to discover recipes!")
	}

	PrintEmptyLine()
}

// GetEncouragementMessage returns an encouraging message based on progress
func GetEncouragementMessage(score int, dishesCount int) string {
	if dishesCount == 0 {
		return "🌟 Ready to start your culinary adventure?"
	} else if dishesCount == 1 {
		return "🎯 Great first dish! Keep experimenting!"
	} else if dishesCount < 5 {
		return "🚀 You're on a roll! Keep cooking!"
	} else if dishesCount < 10 {
		return "👨‍🍳 You're becoming quite the chef!"
	} else if dishesCount < 20 {
		return "⭐ Master chef in training!"
	} else {
		return "🏆 Legendary chef status achieved!"
	}
}

// PrintEncouragement prints an encouraging message
func PrintEncouragement(score int, dishesCount int) {
	msg := GetEncouragementMessage(score, dishesCount)
	ColorInfo.Println(msg)
}
