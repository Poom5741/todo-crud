.PHONY: help build run test clean docker-up docker-down docker-logs migrate dev

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  dev          - Start development environment (docker + app)"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-up    - Start Docker services (PostgreSQL & Redis)"
	@echo "  docker-down  - Stop Docker services"
	@echo "  docker-logs  - Show Docker services logs"
	@echo "  migrate      - Run database migrations"
	@echo "  tools        - Start development tools (pgAdmin & Redis Commander)"

# Build the application
build:
	@echo "Building application..."
	go build -o bin/server ./cmd/server

# Run the application
run: build
	@echo "Starting application..."
	./bin/server

# Start development environment
dev: docker-up
	@echo "Waiting for services to be ready..."
	@sleep 5
	@echo "Starting application..."
	go run ./cmd/server/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Start Docker services
docker-up:
	@echo "Starting Docker services..."
	docker-compose up -d postgres redis
	@echo "Waiting for services to be healthy..."
	docker-compose ps

# Stop Docker services
docker-down:
	@echo "Stopping Docker services..."
	docker-compose down

# Show Docker services logs
docker-logs:
	docker-compose logs -f

# Start development tools
tools:
	@echo "Starting development tools..."
	docker-compose --profile tools up -d
	@echo "pgAdmin available at: http://localhost:8080 (admin@todoapp.com / admin)"
	@echo "Redis Commander available at: http://localhost:8081"

# Run database migrations (application handles this automatically)
migrate: docker-up
	@echo "Database migrations are handled automatically by the application"
	@echo "Starting application to run migrations..."
	go run ./cmd/server/main.go &
	@sleep 3
	@pkill -f "go run ./cmd/server/main.go" || true
	@echo "Migrations completed"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	@echo "API documentation will be available at /docs endpoint when server is running"