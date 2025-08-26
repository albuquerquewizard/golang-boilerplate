# Go Boilerplate Makefile
# Common development commands to make your life easier

.PHONY: help build run test clean deps docker-build docker-run docker-stop setup

# Default target
help:
	@echo "🚀 Go Boilerplate - Available Commands"
	@echo "======================================"
	@echo "make help        - Show this help message"
	@echo "make setup       - Setup the project (install deps, create .env)"
	@echo "make deps        - Install Go dependencies"
	@echo "make build       - Build the application"
	@echo "make run         - Run the application"
	@echo "make test        - Run tests"
	@echo "make clean       - Clean build artifacts"
	@echo "make docker-build- Build Docker image"
	@echo "make docker-run  - Run with Docker Compose"
	@echo "make docker-stop - Stop Docker services"
	@echo ""

# Setup the project
setup:
	@echo "🔧 Setting up Go Boilerplate..."
	@if [ ! -f .env ]; then \
		if [ -f env.example ]; then \
			cp env.example .env; \
			echo "✅ Created .env from env.example"; \
			echo "⚠️  Please edit .env with your database credentials"; \
		else \
			echo "⚠️  env.example not found. Please create .env manually"; \
		fi; \
	else \
		echo "✅ .env file already exists"; \
	fi
	@echo "📦 Installing dependencies..."
	@go mod tidy
	@echo "🎉 Setup complete! Edit .env and run 'make run'"

# Install dependencies
deps:
	@echo "📦 Installing Go dependencies..."
	@go mod tidy
	@go mod download
	@echo "✅ Dependencies installed"

# Build the application
build:
	@echo "🔨 Building Go Boilerplate..."
	@mkdir -p bin
	@go build -o bin/app cmd/go-boilerplate/main.go
	@echo "✅ Build complete: bin/app"

# Run the application
run:
	@echo "🚀 Starting Go Boilerplate..."
	@go run cmd/go-boilerplate/main.go

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test ./...
	@echo "✅ Tests complete"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf bin/
	@go clean
	@echo "✅ Clean complete"

# Build Docker image
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t go-boilerplate .
	@echo "✅ Docker image built"

# Run with Docker Compose
docker-run:
	@echo "🐳 Starting services with Docker Compose..."
	@docker-compose up -d
	@echo "✅ Services started"
	@echo "📡 Application available at http://localhost:8080"
	@echo "🔍 View logs: docker-compose logs -f"

# Stop Docker services
docker-stop:
	@echo "🛑 Stopping Docker services..."
	@docker-compose down
	@echo "✅ Services stopped"

# Development with hot reload (requires air)
dev:
	@echo "🔥 Starting development server with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "❌ Air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "💡 Or run 'make run' for regular development"; \
	fi

# Check code quality
lint:
	@echo "🔍 Running linters..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "⚠️  golangci-lint not installed. Skipping linting."; \
	fi

# Format code
fmt:
	@echo "✨ Formatting Go code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Generate API documentation (if you add swagger)
docs:
	@echo "📚 Generating API documentation..."
	@if command -v swag > /dev/null; then \
		swag init -g cmd/go-boilerplate/main.go; \
		echo "✅ API docs generated"; \
	else \
		echo "⚠️  swag not installed. Install with: go install github.com/swaggo/swag/cmd/swag@latest"; \
	fi
