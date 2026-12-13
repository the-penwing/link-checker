# List recipes
default:
  just --list

# Run the program
run:
  go run .

# Run tests
test:
  go test ./...

# Strict lint, fails on any issue
lint:
  golangci-lint run ./...

# Auto-fix what this linter can
lint-fix:
  -golangci-lint run --fix ./...

# Format all files
fmt:
  goimports -w .
  gofumpt -l -w .
  alejandra .

# Format, auto-fix, lint, test
check: fmt lint-fix lint test

# Build release binary
build:
  go build -o link-checker .
