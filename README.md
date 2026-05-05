# go_I_guess

A beginner-friendly Go project that teaches you by building a complete Task CLI application.

## What You Are Building

A command-line task manager with:

- Add task
- List tasks with filters
- Edit task title and description
- Mark task as done
- Delete task
- Persistent storage in JSON
- Unit and integration-style tests

This project is intentionally small, but includes the same moving parts used in real Go applications: package boundaries, domain logic, persistence abstractions, error handling, and tests.

## Project Layout

- main.go: application entrypoint and wiring
- cmd/: command parsing and user-facing behavior
- internal/task/: core domain model and business logic
- internal/storage/: persistence abstraction and JSON implementation

## Quick Start

1. Make sure Go is installed.
2. From this project root, run:

```bash
go test ./...
go run . help
```

## Usage Examples

```bash
# Add tasks
go run . add -title "Learn Go structs"
go run . add -title "Read about interfaces" -desc "Go by Example"
go run . add -title "Practice slices" -due 2026-05-10

# List tasks
go run . list
go run . list -filter todo
go run . list -filter done

# Edit tasks
# Replace description and title
go run . edit 1 -title "Master Go structs" -desc "Read docs and write examples"

# Append text to description
go run . edit 1 -append-desc " then review pointers"

# Remove specific text from description
go run . edit 1 -remove-text "review"

# Clear description
go run . edit 1 -desc ""

# Mark complete and delete
go run . done 1
go run . delete 2
```

Data is saved to tasks.json in the project directory.

## Learning Milestones

1. Read and run the app.
2. Trace a command from CLI to domain to storage.
3. Read tests and explain what each one protects.
4. Make one safe extension and add tests.

Suggested next extension ideas:

- Add priority field (low, medium, high)
- Add due date editing with --clear-due
- Sort list output by due date then id

## Key Go Concepts Practiced

- Structs and methods
- Package design and visibility
- Error values and wrapping
- Interfaces for decoupling
- JSON marshaling and unmarshaling
- Table-driven and focused tests

## Practice Checklist

- Run go test ./... until it is green.
- Add a new command without breaking old behavior.
- Keep functions small and return explicit errors.
- Update tests before refactoring.