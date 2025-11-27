# MQTT Ingestion Service Makefile

# Variables
APP_NAME := mqtt-ingest
VERSION := 1.0.0
BUILD_DIR := build
BIN_DIR := bin
CMD_DIR := cmd/api
MAIN_FILE := main.go

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod
GOFMT := gofmt
GOVET := $(GOCMD) vet

# Build flags
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.buildTime=$(shell date -u '+%Y-%m-%d_%H:%M:%S') -X main.gitCommit=$(shell git rev-parse --short HEAD 2>/dev/null || echo 'unknown')"

# Docker variables
DOCKER_IMAGE := $(APP_NAME):$(VERSION)
DOCKER_REGISTRY := your-registry.com

.PHONY: help build run test clean deps fmt vet docker-build docker-run install dev

# Default target
help:
	@echo "Available commands:"
	@echo "  make build      - Build the application"
	@echo "  make run        - Run the application"
	@echo "  make test       - Run tests"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make deps       - Download dependencies"
	@echo "  make fmt        - Format code"
	@echo "  make vet        - Run go vet"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run  - Run Docker container"
	@echo "  make install    - Install binary to system"
	@echo "  make dev        - Development mode with hot reload"

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Build completed: $(BUILD_DIR)/$(APP_NAME)"

# Build for production
build-prod:
	@echo "Building $(APP_NAME) for production..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o $(BIN_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Production build completed: $(BIN_DIR)/$(APP_NAME)"

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(APP_NAME) start

# Run in development mode
dev:
	@echo "Running $(APP_NAME) in development mode..."
	$(GOCMD) run $(MAIN_FILE) start --verbose

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html
	@echo "Clean completed"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .
	@echo "Code formatted"

# Run go vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...
	@echo "Vet completed"

# Run static analysis
lint:
	@echo "Running static analysis..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

# Security scan
security:
	@echo "Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not installed. Install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest"; \
	fi

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker run --rm -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

# Push Docker image
docker-push:
	@echo "Pushing Docker image..."
	docker tag $(DOCKER_IMAGE) $(DOCKER_REGISTRY)/$(DOCKER_IMAGE)
	docker push $(DOCKER_REGISTRY)/$(DOCKER_IMAGE)

# Install binary to system
install: build
	@echo "Installing $(APP_NAME)..."
	sudo cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/
	@echo "Installed to /usr/local/bin/$(APP_NAME)"

# Uninstall from system
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	sudo rm -f /usr/local/bin/$(APP_NAME)
	@echo "Uninstalled"

# Generate mocks for testing
mocks:
	@echo "Generating mocks..."
	@if command -v mockgen >/dev/null 2>&1; then \
		mockgen -source=internal/domain/repositories/sensor_data_repository.go -destination=internal/mocks/sensor_data_repository_mock.go; \
		mockgen -source=internal/domain/repositories/device_repository.go -destination=internal/mocks/device_repository_mock.go; \
		mockgen -source=internal/domain/repositories/mqtt_repository.go -destination=internal/mocks/mqtt_repository_mock.go; \
	else \
		echo "mockgen not installed. Install with: go install github.com/golang/mock/mockgen@latest"; \
	fi

# Database migrations
migrate-up:
	@echo "Running database migrations..."
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "postgres://user:password@localhost:5432/mqtt_ingest?sslmode=disable" up; \
	else \
		echo "migrate tool not installed. Install with: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"; \
	fi

migrate-down:
	@echo "Rolling back database migrations..."
	@if command -v migrate >/dev/null 2>&1; then \
		migrate -path migrations -database "postgres://user:password@localhost:5432/mqtt_ingest?sslmode=disable" down; \
	else \
		echo "migrate tool not installed"; \
	fi

# Create new migration
migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# Development setup
setup-dev:
	@echo "Setting up development environment..."
	$(GOMOD) download
	$(GOMOD) tidy
	go install github.com/golang/mock/mockgen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Development environment setup completed"

# CI/CD helper
ci: fmt vet test security
	@echo "CI pipeline completed successfully"

# Release preparation
release-prep: clean fmt vet test build-prod
	@echo "Release preparation completed"

# Show version
version:
	@echo "$(APP_NAME) version $(VERSION)"

# Show help for environment variables
env-help:
	@echo "Environment variables:"
	@echo "  SERVER_PORT         - Server port (default: 8080)"
	@echo "  DATABASE_HOST       - Database host (default: localhost)"
	@echo "  DATABASE_PORT       - Database port (default: 5432)"
	@echo "  DATABASE_USER       - Database user (default: postgres)"
	@echo "  DATABASE_PASSWORD   - Database password"
	@echo "  DATABASE_DBNAME     - Database name (default: mqtt_ingest)"
	@echo "  MQTT_BROKER         - MQTT broker URL (default: tcp://localhost:1883)"
	@echo "  MQTT_CLIENT_ID      - MQTT client ID (default: mqtt_ingest_service)"
	@echo "  LOGGING_LEVEL       - Log level (debug, info, warn, error)"
	@echo "  TRACING_ENABLED     - Enable tracing (true/false)"
	@echo "  TRACING_JAEGER_URL  - Jaeger collector URL"
