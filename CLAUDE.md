# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This is a Go language learning playground containing structured exercises for mastering Go programming. The repository is organized into six main learning modules:

1. **01-basics** - Language fundamentals (hello world, variables, functions, control flow, collections)
2. **02-structs** - Object-oriented concepts (structs, methods, interfaces, embedding, type assertions)
3. **03-concurrency** - Go's concurrency features (goroutines, channels, select, context, worker pools)
4. **04-stdlib** - Standard library usage (HTTP, JSON, files, database, modules)
5. **05-projects** - Real-world applications (REST API, CLI tool, web scraper, microservice, database app)
6. **06-testing** - Testing practices (basic tests, table tests, benchmarks, coverage, mocking)

## Architecture

### Exercise Structure
Each exercise follows a consistent pattern:
```
exercise-name/
├── overview.md          # Concept explanation with examples
├── tasks.md            # Practical exercises to complete
└── student/            # Student workspace (gitignored)
    ├── main.go         # Student solution code
    └── main_test.go    # Student tests (when applicable)
```

### Go Module Configuration
- Module name: `go-playground`
- Go version: 1.24.5
- No external dependencies - exercises use only the standard library

## Common Commands

### Running Code
```bash
# Run a specific exercise
cd exercises/01-basics/01-hello/student/
go run main.go

# Run from any directory
go run /path/to/exercise/student/main.go
```

### Testing
```bash
# Run tests for an exercise
cd exercises/06-testing/01-basic-tests/student/
go test

# Run tests with verbose output
go test -v

# Run tests with coverage
go test -cover

# Generate coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Building and Formatting
```bash
# Build (check for compilation errors)
go build

# Format code
go fmt

# Vet code for potential issues
go vet
```

## Development Guidelines

### Student Workspace
- All student solutions are in `student/` directories
- These directories are gitignored to keep solutions private
- Each student workspace contains `main.go` and optionally `main_test.go`

### Code Structure
- All student code uses `package main`
- Most exercises include a `main()` function demonstrating the concepts
- Testing exercises include comprehensive test functions following Go conventions

### Testing Patterns
When working with test files:
- Test functions must start with `Test` and take `*testing.T` parameter
- Use table-driven tests for multiple test cases
- Include helper functions with `t.Helper()` for common assertions
- Test both success and error cases
- Use `httptest` package for HTTP handler testing

### Project Structure for Complex Exercises
Larger projects (05-projects) may use multiple files and packages:
- Separate concerns into different files (handlers, models, storage)
- Use proper Go package organization
- Include middleware patterns for HTTP projects
- Implement proper error handling with custom error types

## Key Concepts Covered

### Basic Go Patterns
- Multiple return values for error handling
- Named return values for clarity
- Variadic functions with `...` syntax
- Function types and closures
- Interface-based design

### Concurrency Patterns
- Goroutines for concurrent execution
- Channels for communication
- Select statements for non-blocking operations
- Context for cancellation and timeouts
- Worker pool patterns

### HTTP/REST API Patterns
- Standard library HTTP server with `net/http`
- JSON marshaling/unmarshaling with struct tags
- Middleware pattern with `http.Handler` interface
- Path parameter extraction
- Error handling with proper HTTP status codes

### Testing Best Practices
- Arrange-Act-Assert pattern
- Table-driven tests
- Helper functions for common assertions
- Coverage analysis
- Benchmark testing with `testing.B`