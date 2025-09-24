# OrgFlow Backend Makefile

.PHONY: build run test clean deps docker-build docker-run

# Variables
BINARY_NAME=orgflow-backend
MAIN_PATH=./cmd/server
BUILD_DIR=./bin

# Build the application
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Run the application
run:
	@echo "🚀 Starting $(BINARY_NAME)..."
	@go run $(MAIN_PATH)

# Run with hot reload (requires air)
dev:
	@echo "🔥 Starting development server with hot reload..."
	@air

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	@go mod download
	@go mod tidy

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "🧪 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "📊 Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Format code
fmt:
	@echo "🎨 Formatting code..."
	@go fmt ./...

# Lint code
lint:
	@echo "🔍 Linting code..."
	@golangci-lint run

# Generate API documentation
docs:
	@echo "📚 Generating API documentation..."
	@swag init -g $(MAIN_PATH)/main.go -o ./docs

# Database migrations
migrate-up:
	@echo "⬆️  Running database migrations..."
	@go run $(MAIN_PATH) -migrate

migrate-down:
	@echo "⬇️  Rolling back database migrations..."
	@go run $(MAIN_PATH) -migrate-down

# Docker commands
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t orgflow-backend .

docker-run:
	@echo "🐳 Running Docker container..."
	@docker run -p 8080:8080 --env-file .env orgflow-backend

# Development environment
dev-env:
	@echo "🛠️  Setting up development environment..."
	@docker-compose up -d postgres redis
	@echo "✅ Development environment ready"

dev-env-down:
	@echo "🛑 Stopping development environment..."
	@docker-compose down

# Install development tools
install-tools:
	@echo "🔧 Installing development tools..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "✅ Development tools installed"

# Help
help:
	@echo "🚀 OrgFlow Backend Development Commands:"
	@echo ""
	@echo "Build & Run:"
	@echo "  build          Build the application"
	@echo "  run            Run the application"
	@echo "  dev            Run with hot reload (requires air)"
	@echo ""
	@echo "Dependencies:"
	@echo "  deps           Install/update dependencies"
	@echo ""
	@echo "Testing:"
	@echo "  test           Run tests"
	@echo "  test-coverage  Run tests with coverage report"
	@echo ""
	@echo "Code Quality:"
	@echo "  fmt            Format code"
	@echo "  lint           Lint code"
	@echo "  clean          Clean build artifacts"
	@echo ""
	@echo "Documentation:"
	@echo "  docs           Generate API documentation"
	@echo ""
	@echo "Database:"
	@echo "  migrate-up     Run database migrations"
	@echo "  migrate-down   Rollback database migrations"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build   Build Docker image"
	@echo "  docker-run     Run Docker container"
	@echo ""
	@echo "Development:"
	@echo "  dev-env        Start development environment (PostgreSQL, Redis)"
	@echo "  dev-env-down   Stop development environment"
	@echo "  install-tools  Install development tools"
	@echo ""
	@echo "Help:"
	@echo "  help           Show this help message"
