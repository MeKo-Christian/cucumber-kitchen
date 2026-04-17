# 🥒 Cucumber Kitchen CLI

A time-based command-line cooking game where you race against the clock to prepare ordered dishes! Built with Go and Cobra, this game demonstrates BDD (Behavior-Driven Development) testing with godog while providing an engaging cooking experience.

## 🎮 About

Cucumber Kitchen is a fast-paced CLI game where you have **5 minutes** to complete as many dish orders as possible. Each dish has a **30-second timer** - combine the right ingredients, earn points for completeness and speed, and unlock harder recipes as your score grows!

### Key Features

- ⏱️ **Time-based gameplay** - 5-minute game with 30-second dish timers
- 🎯 **Progressive difficulty** - Recipes get harder as your score increases
- 💰 **Smart scoring system** - Base points, optional ingredient bonuses, and time bonuses
- 🔍 **Helper commands** - In-game reference for ingredients, tools, and recipes
- 🥒 **14 unique recipes** - From simple pickled cucumbers to complex curry dishes
- 🌈 **Colorful UI** - Category-based color coding with emojis
- 🧪 **BDD tested** - Comprehensive test coverage with godog

## 🚀 Quick Start

```bash
# Install dependencies
go mod download

# Run the game
go run main.go play

# Run tests
go test ./...

# Run BDD tests (requires godog)
godog run
```

## 🎮 How to Play

1. **Start the game** with `go run main.go play`
2. **Read the order** - You'll be given a dish to prepare (e.g., "🥗 Cucumber Salad")
3. **Enter ingredients** - Type ingredients separated by spaces or `+`
   - Example: `cucumber tomato oil knife`
4. **Watch the timers** - Game timer (5 min) and dish timer (30s) at the top
5. **Earn points:**
   - ✅ All basic ingredients = Full base points
   - ⭐ Optional ingredients = +2 points each
   - ⚡ >15 seconds remaining = +5 time bonus
   - ⚠️ Missing 1 basic ingredient = Half points
   - ❌ Missing 2+ basic ingredients = No points

### In-Game Commands

- `/ingredients [category]` - List all ingredients and spices
- `/tools` - Show available tools
- `/recipes` - Show discovered recipes
- `/recipes all` - Show all recipes (spoilers!)
- `/hint` - Get a hint for current order (costs 2 points)
- `help` - Show help screen
- `quit` - Exit game

All slash commands pause the timer!

## 🏗️ Project Structure

```
cucumber-kitchen/
├── cmd/
│   ├── root.go              # Cobra root command
│   └── play.go              # Timed gameplay (672 lines)
├── internal/
│   ├── engine/
│   │   ├── engine.go        # Recipe validation logic
│   │   ├── parser.go        # Input parsing
│   │   └── dictionary.go    # Dictionary loading
│   ├── state/
│   │   ├── state.go         # Game state & scoring
│   │   └── timer.go         # Timer system
│   └── ui/
│       ├── output.go        # Terminal output
│       ├── feedback.go      # Game feedback messages
│       └── colors.go        # Color definitions
├── data/
│   └── dictionary.yaml      # 33 words, 14 recipes
├── features/
│   ├── timed_gameplay.feature
│   └── step_definitions/
│       └── game_steps.go
└── main.go
```

## 🥒 Game Content

### Ingredients & Tools

- **21 Ingredients**: cucumber, tomato, onion, garlic, lettuce, avocado, and more
- **12 Spices**: salt, pepper, oil, vinegar, soy sauce, honey, etc.
- **7 Tools**: knife, pan, pot, oven, blender, bowl, press

### 14 Recipes by Difficulty

**Easy (2-3 ingredients):**
- 🥒 Pickled Cucumbers (10 pts)
- 🥗 Cucumber Salad (12 pts)
- 🍞 Cucumber Sandwich (12 pts)
- 🍞 Cucumber Bruschetta (13 pts)

**Medium (3-4 ingredients):**
- 🥣 Cucumber Dip (14 pts)
- 🥗 Garden Salad (14 pts)
- 🍜 Cucumber Noodles (14 pts)
- 🍞 Cucumber Bread (15 pts)
- 🥤 Cucumber Smoothie (15 pts)
- 🍣 Sushi Roll (16 pts)
- 🥬 Cucumber Kimchi (16 pts)

**Hard (3+ ingredients + tools):**
- 🌯 Cucumber Spring Rolls (17 pts)
- 🍲 Cucumber Gazpacho (18 pts)
- 🥒 Stuffed Cucumbers (19 pts)
- 🍛 Cucumber Curry (20 pts)

## 🧪 Technologies

- **Go 1.25** - Programming language
- **Cobra** - CLI framework
- **godog** - BDD testing framework (Cucumber for Go)
- **fatih/color** - Terminal colors
- **yaml.v3** - YAML parsing for dictionary

## 🧪 Testing

The project demonstrates BDD/TDD with comprehensive test coverage:

```bash
# Run unit tests
go test ./...

# Run BDD feature tests
godog run

# Run specific feature
godog run features/timed_gameplay.feature
```

**Test Coverage:**
- 40+ unit tests across engine, state, and timer packages
- 23 BDD scenarios in godog features
- All tests passing ✅

## 📝 Development

See [PLAN.md](PLAN.md) for:
- Detailed implementation roadmap
- Completed phases (Phase 1a, 1b, 2)
- Future enhancements (content expansion, difficulty modes, achievements)
- Timeline and success criteria

## 🤝 Contributing

This project is perfect for learning:
- Go CLI development with Cobra
- BDD/TDD with Cucumber/godog
- Game state management
- Time-based mechanics
- Terminal UI design

## 📄 License

See [LICENSE](LICENSE) file.
