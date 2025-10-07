# 🥒 Cucumber Kitchen CLI – Implementation Plan

## 📋 Project Overview

A time-based command-line cooking game built with Go and Cobra where players race against the clock to prepare ordered dishes. The game serves as a practical demonstration of BDD testing with godog (Cucumber for Go).

---

## 🎯 Project Goals

1. Create an engaging time-based CLI cooking game
2. Demonstrate BDD/TDD principles with godog
3. Showcase Cobra CLI framework capabilities
4. Build an expandable recipe system with progressive difficulty

---

## 🏗️ Project Structure

```
cucumber-kitchen/
├── cmd/
│   └── root.go           # Cobra root command setup
├── internal/
│   ├── engine/
│   │   ├── engine.go     # Recipe validation logic
│   │   ├── parser.go     # Input parsing
│   │   └── dictionary.go # Dictionary loading
│   ├── state/
│   │   ├── state.go      # Game state management
│   │   ├── score.go      # Scoring system
│   │   └── timer.go      # Timer and time management
│   └── ui/
│       ├── output.go     # Colored terminal output
│       └── feedback.go   # User feedback messages
├── data/
│   └── dictionary.yaml   # Game dictionary (words & recipes)
├── features/
│   ├── timed_gameplay.feature
│   ├── dish_ordering.feature
│   ├── scoring.feature
│   └── step_definitions/
│       └── game_steps.go # Godog step definitions
├── main.go
├── go.mod
├── go.sum
└── README.md
```

---

## ✅ Completed Foundation

The following components are already implemented and tested:
- Project setup with all dependencies (Cobra, godog, color, YAML)
- Dictionary system with 26 words and 8 recipes
- Core engine (parser, recipe validation, categorization)
- Game state management with scoring system
- UI/Output system with colors and emojis
- Comprehensive godog BDD tests (53 scenarios, 249 steps, all passing)

---

## 📝 Implementation Phases

### **Phase 1a: Timed Order System** ⏱️

**Goal:** Implement the core time-based dish ordering mechanic

**New Game Flow:**
1. Game starts with 5-minute countdown (300 seconds)
2. System randomly selects and displays a dish order (e.g., "Order: Pickled Cucumbers 🥒")
3. Player has 30 seconds to prepare the dish
4. Player enters ingredients to create the dish
5. When complete, system evaluates:
   - **All basic ingredients present:** Full points + bonus for optional ingredients
   - **Missing one basic ingredient:** Half points (rounded down)
   - **Missing multiple basic ingredients or wrong dish:** No points, move to next order
6. New dish is immediately ordered
7. Repeat until 5-minute timer expires
8. Display final score and statistics

**Tasks:**
- [x] Design recipe structure with basic vs. optional ingredients
  - Dictionary.yaml already has `optional_ingredients` field for all 14 recipes
  - Basic ingredients in `ingredients` field, optional in `optional_ingredients`
- [x] Create simple starter recipes with progressive difficulty:
  - **Level 1:** 2-3 basic ingredients (Pickled Cucumbers, Cucumber Salad, etc.)
  - **Level 2:** 3-4 basic ingredients (Garden Salad, Cucumber Bread, etc.)
  - **Level 3:** 4+ basic ingredients (Cucumber Curry, Stuffed Cucumbers, etc.)
  - 14 recipes total with 2-4 basic ingredients each
- [x] Implement timer system (`internal/state/timer.go`)
  - Game timer (5 minutes / 300 seconds) ✅
  - Per-dish timer (30 seconds, resets on completion) ✅
  - Pause/Resume/Reset functionality ✅
  - Thread-safe with mutex ✅
  - GameTimerManager for coordinated control ✅
  - 15 comprehensive unit tests (all passing) ✅
- [x] Implement order selection system
  - `SelectRandomOrder()` - random dish selection ✅
  - `SelectProgressiveOrder()` - difficulty based on score ✅
  - Score thresholds: <30 (easy), 30-60 (medium), >60 (all) ✅
  - Current order tracking in GameState ✅
  - DishesAttempted and DishesCompleted counters ✅
- [x] Update scoring logic in `internal/state/state.go`:
  - `CalculateDishScore()` function with detailed breakdown ✅
  - Full points: all basic ingredients present ✅
  - +2 points per optional ingredient ✅
  - Half points: exactly one basic ingredient missing ✅
  - Zero points: multiple basic ingredients missing ✅
  - +5 point time bonus when >15 seconds remaining ✅
  - Best combo tracking ✅
  - Success rate calculation ✅
- [x] Write BDD tests for timed gameplay:
  - `features/timed_gameplay.feature` created ✅
  - 23 scenarios covering all game mechanics ✅
  - Timer scenarios (game/dish expiration) ✅
  - Scoring scenarios (full/partial/zero points) ✅
  - Progressive difficulty scenarios ✅
  - Success rate and statistics scenarios ✅

**Deliverables:**
- ✅ Dictionary with 14 recipes, all have optional_ingredients
- ✅ Progressive difficulty (2-4 basic ingredients per recipe)
- ✅ Complete timer system with 15 passing unit tests
- ✅ Order selection (random + progressive) with tracking
- ✅ New scoring system with time bonuses and penalties
- ✅ 25 unit tests for state functionality (all passing)
- ✅ BDD feature file with 23 comprehensive scenarios

---

### **Phase 1b: Game Flow & Feedback** 🎮 ✅

**Goal:** Polish the timed gameplay experience with clear feedback and smooth flow

**Tasks:**
- [x] Implement enhanced game loop in `play` command:
  - Goroutine-based input handling with channels ✅
  - Display game timer and per-dish timer side-by-side (color-coded) ✅
  - Show current order with recipe emoji and name in box ✅
  - Automatic dish completion and immediate next order ✅
  - Smooth timer expiration handling ✅
- [x] Add visual feedback for timer states:
  - Color-coded timers based on percentage remaining ✅
  - Green (>66%), Yellow (33-66%), Red (<33%) ✅
  - `PrintTimers()` function updates every 500ms ✅
- [x] Implement result feedback:
  - `PrintDishResult()` with 5 types: perfect/good/almost/wrong/timeout ✅
  - Points breakdown display (base, optional, time bonus) ✅
  - "🌟 PERFECT!" for all basic + all optional ✅
  - "✅ GOOD!" for all basic ingredients ✅
  - "⚠️  ALMOST!" for missing one basic (half points) ✅
  - "❌ WRONG!" and "⏱️  TIME'S UP!" for failures ✅
- [x] Add end-game summary:
  - `PrintGameSummary()` with full statistics ✅
  - Total dishes completed/attempted ✅
  - Total points and success rate ✅
  - Best combo tracking ✅
  - Total time bonuses earned ✅
- [x] Handle edge cases:
  - "quit" or "exit" commands end game gracefully ✅
  - "help" command pauses timers ✅
  - Dish timer expiration triggers automatic new order ✅
  - Game timer expiration ends game with summary ✅
  - Empty input ignored ✅
- [x] BDD test framework:
  - `features/timed_gameplay.feature` with 23 scenarios ✅
  - (Note: Step definitions would be implemented in Phase 7)

**Deliverables:**
- ✅ Complete rewrite of play command (330 lines)
- ✅ Goroutine-based concurrent input and timer handling
- ✅ 12 new UI functions for timers and feedback
- ✅ Color-coded timer display (green/yellow/red)
- ✅ 5 different result message types with point breakdowns
- ✅ End-game summary with 6 key statistics
- ✅ Edge case handling (quit, help, timeouts)
- ✅ All unit tests passing (40 tests)

---

### **Phase 2: Helper Slash Commands** 🔍 ✅

**Goal:** Add in-game reference commands to help players without breaking flow

**Tasks:**
- [x] Implement `/ingredients` command:
  - Lists all ingredients and spices with emojis ✅
  - Color-coded by category (green for ingredients, orange for spices) ✅
  - Shows which ingredients need preparation ✅
  - Optional filter by category (ingredients/spices) ✅
- [x] Implement `/tools` command:
  - Lists all available tools with emojis ✅
  - Color-coded in magenta ✅
  - Tip about tool requirements ✅
- [x] Implement `/recipes` command:
  - Default: show only discovered recipes ✅
  - `/recipes all` flag for spoiler mode (all recipes) ✅
  - Display basic and optional ingredients clearly ✅
  - Show point values and times created ✅
  - Discovery progress counter ✅
- [x] Implement `/hint` command:
  - Reveals one random basic ingredient for current order ✅
  - Costs 2 points (deducted from score) ✅
  - Checks for sufficient points before revealing ✅
  - Color-coded ingredient display ✅
- [x] Implement in-game command parsing:
  - `handleSlashCommand()` function detects `/` prefix ✅
  - All commands pause timers automatically ✅
  - "Press ENTER to continue" after command ✅
  - Timers resume after command execution ✅
  - Unknown command error handling ✅
- [x] Update game help and banner:
  - Added slash commands to help screen ✅
  - Updated welcome banner with command hints ✅

**Deliverables:**
- ✅ 4 slash commands implemented (230+ lines)
- ✅ `/ingredients` - Shows 21 ingredients + 12 spices with filters
- ✅ `/tools` - Shows 7 tools with tips
- ✅ `/recipes` - Two modes (discovered/all)
- ✅ `/hint` - Costs 2 points, reveals ingredient
- ✅ Timer pause/resume during all commands
- ✅ Integrated help screens updated
- ✅ Project builds successfully

---

### **Phase 3: Content Expansion** 📚

**Goal:** Expand recipes, ingredients, and tools for richer gameplay

**Tasks:**
- [ ] Expand dictionary to 40-50 words:
  - More ingredients (20-25 total)
  - More tools (8-10 total)
  - More spices and concepts
- [ ] Create 20-25 recipes with varied difficulty:
  - 5-8 simple recipes (2 basic ingredients)
  - 8-10 medium recipes (3 basic ingredients, 1-2 optional)
  - 5-7 complex recipes (4+ basic ingredients, 2-3 optional)
- [ ] Categorize recipes by difficulty:
  - Mark in dictionary: `difficulty: easy/medium/hard`
  - Use for progressive ordering system
- [ ] Balance point values:
  - Easy recipes: 5-8 points
  - Medium recipes: 10-15 points
  - Hard recipes: 18-25 points
  - Optional ingredients: +2-3 points each
  - Time bonus: +5 points for >15 seconds remaining
- [ ] Update dictionary validation:
  - Validate basic/optional ingredient flags
  - Validate difficulty levels
  - Ensure point balance
- [ ] Write unit tests for expanded content

**Deliverables:**
- Dictionary with 40-50 words and 20-25 recipes
- Balanced difficulty progression
- Updated validation
- Unit tests for new content

---

### **Phase 4: Polish & Documentation** ✨

**Goal:** Refine user experience and complete documentation

**Tasks:**
- [ ] Add difficulty modes:
  - Easy: 45 seconds per dish, no half-point penalty
  - Normal: 30 seconds per dish (default)
  - Hard: 20 seconds per dish, no time bonus
  - Flag: `--difficulty easy|normal|hard`
- [ ] Implement achievement system (optional):
  - "Speed Demon": Complete 3 dishes with >20s remaining
  - "Perfectionist": Get 5 perfect dishes (all ingredients)
  - "Comeback": Score after getting half points
  - Display achievements at end-game summary
- [ ] Add sound effects (optional, terminal beeps):
  - Success sound
  - Failure sound
  - Timer warning beep
- [ ] Write comprehensive README.md:
  - Installation instructions
  - How to play
  - Game rules and scoring
  - Command reference
  - Recipe list (spoiler section, collapsible)
  - Development setup
  - BDD testing guide
- [ ] Code documentation:
  - Add godoc comments to all exported functions
  - Document internal package structure
  - Add inline comments for complex logic
- [ ] Create demo materials:
  - Gameplay GIF (using asciinema)
  - Screenshots of key moments
- [ ] Performance optimization:
  - Profile timer performance
  - Optimize dictionary lookups
  - Reduce memory allocations

**Deliverables:**
- Difficulty modes
- Optional achievement system
- Complete README.md with screenshots/GIFs
- Full code documentation
- Optimized performance

---

### **Phase 5: CI/CD & Distribution** 🚀

**Goal:** Set up automation and easy distribution

**Tasks:**
- [ ] Set up GitHub Actions:
  - Run unit tests on push/PR
  - Run godog tests on push/PR
  - Check code coverage (goal: 80%+)
  - Lint with golangci-lint
- [ ] Set up releases:
  - Use GoReleaser for multi-platform builds
  - Build for Linux, macOS, Windows
  - Create release binaries
  - Publish to GitHub Releases
- [ ] Add installation methods:
  - `go install` command
  - Homebrew formula (for macOS)
  - Download binary instructions
- [ ] Create contribution guidelines:
  - CONTRIBUTING.md
  - Code of conduct
  - Issue templates
  - PR templates

**Deliverables:**
- GitHub Actions CI/CD pipeline
- Multi-platform releases
- Easy installation methods
- Contribution guidelines

---

## 🧪 Testing Strategy

### Unit Tests
- ✅ Dictionary loading and validation
- ✅ Parser logic
- ✅ Recipe matching
- ✅ State management
- ✅ Scoring calculations
- [ ] Timer functionality
- [ ] Order selection logic
- [ ] Basic/optional ingredient handling

### BDD Tests (Godog)
- ✅ Existing features (53 scenarios passing)
- [ ] Timed gameplay scenarios
- [ ] Dish ordering scenarios
- [ ] Updated scoring scenarios
- [ ] Helper command scenarios
- [ ] Complete game session scenarios

**Test Coverage Goal:** 80%+

---

## 🎯 Success Criteria

- [ ] Game runs with 5-minute countdown
- [ ] Dishes are ordered randomly with 30-second timers
- [ ] Scoring works with basic/optional ingredient logic
- [ ] Helper commands available without breaking flow
- [ ] 20+ recipes with progressive difficulty
- [ ] All godog tests passing
- [ ] 80%+ test coverage
- [ ] Complete documentation
- [ ] Fun and challenging gameplay!

---

## 🔮 Future Enhancements (Post-MVP)

- Leaderboard system (save high scores locally)
- Daily challenge mode (fixed seed for reproducibility)
- Endless mode (keep playing after 5 minutes)
- Multiplayer mode (hot-seat or network)
- Recipe creation mode (players submit recipes)
- Seasonal ingredients and limited-time recipes
- Web interface with WebAssembly

---

## 📅 Timeline Estimate

| Phase | Estimated Time | Priority |
|-------|---------------|----------|
| Phase 1a: Timed Order System | 6-8 hours | High |
| Phase 1b: Game Flow & Feedback | 4-5 hours | High |
| Phase 2: Helper Slash Commands | 3-4 hours | Medium |
| Phase 3: Content Expansion | 4-5 hours | Medium |
| Phase 4: Polish & Documentation | 4-6 hours | Medium |
| Phase 5: CI/CD & Distribution | 2-3 hours | Low |

**Total:** ~23-31 hours for complete refactor and enhancement

---

## 🤝 Contributing

This project is perfect for learning:
- Go programming
- CLI application development with Cobra
- BDD/TDD with Cucumber/godog
- Time-based game mechanics
- Terminal UI design

---

*Let's cook under pressure! 🥒⏱️👨‍🍳*
