.PHONY: help build run test clean install dev format lint

# Variables
BINARY_NAME=sora2api
GO=go
GOFLAGS=-v
MAIN_PATH=cmd/server/main.go

# Default target
help:
	@echo "Available commands:"
	@echo "  make install  - Install dependencies"
	@echo "  make build    - Build the binary"
	@echo "  make run      - Run the application"
	@echo "  make dev      - Run in development mode with live reload"
	@echo "  make test     - Run tests"
	@echo "  make clean    - Clean build artifacts"
	@echo "  make format   - Format code"
	@echo "  make lint     - Run linter"

# Install dependencies
install:
	@echo "Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: ./$(BINARY_NAME)"

# Run the application
run:
	@echo "Starting application..."
	$(GO) run $(MAIN_PATH)

# Development mode (requires air for live reload)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	@echo "Starting in development mode..."
	air

# Run tests
test:
	@echo "Running tests..."
	$(GO) test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -cover ./...
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@rm -rf ./data/*.json
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Format code
format:
	@echo "Formatting code..."
	$(GO) fmt ./...
	@echo "Code formatted"

# Run linter (requires golangci-lint)
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@echo "Running linter..."
	golangci-lint run

# Build for different platforms
build-all:
	@echo "Building for multiple platforms..."
	# Linux
	GOOS=linux GOARCH=amd64 $(GO) build -o $(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	# macOS
	GOOS=darwin GOARCH=amd64 $(GO) build -o $(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	GOOS=darwin GOARCH=arm64 $(GO) build -o $(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	# Windows
	GOOS=windows GOARCH=amd64 $(GO) build -o $(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "Multi-platform build complete"

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t sora2api:latest .

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8090:8090 --env-file .env sora2api:latest
