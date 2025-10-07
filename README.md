# 🥒 Cucumber Kitchen CLI

A command-line cooking game built with Go and Cobra, where you combine ingredients and tools to discover delicious recipes!

## 🎮 About

Cucumber Kitchen is an interactive CLI game that demonstrates BDD (Behavior-Driven Development) testing with godog (Cucumber for Go). Combine ingredients like cucumber, tomato, and vinegar with tools like knives and blenders to create dishes and earn points!

## 🚀 Quick Start

```bash
# Install dependencies
go mod download

# Run the game
go run main.go play

# Run tests
go test ./...

# Run BDD tests
godog run
```

## 📦 Project Status

**Current Phase:** Phase 1 Complete ✅ + Interactive Shell Added

- ✅ Go module initialized
- ✅ Dependencies installed (Cobra, godog, color, YAML, ishell)
- ✅ Project structure created
- ✅ Git repository initialized
- ✅ Interactive game shell with ishell

**Next Phase:** Phase 2 - Dictionary System

## 🏗️ Project Structure

```
cucumber-kitchen/
├── cmd/                    # Cobra commands
├── internal/
│   ├── engine/            # Game logic
│   ├── state/             # State management
│   └── ui/                # Terminal UI
├── data/                  # Game dictionary
├── features/              # BDD feature files
└── main.go
```

## 🧪 Technologies

- **Go 1.25** - Programming language
- **Cobra** - CLI framework
- **ishell** - Interactive shell for game loop
- **godog** - BDD testing framework
- **fatih/color** - Terminal colors
- **yaml.v3** - YAML parsing

## 📝 Development

See [PLAN.md](PLAN.md) for detailed implementation plan.

## 📄 License

See [LICENSE](LICENSE) file.
