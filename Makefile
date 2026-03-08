# Makefile for URL Shortener

.PHONY: help run build test clean dev docker

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

run: ## Run the application
	go run cmd/server/main.go

build: ## Build the application
	go build -o bin/server cmd/server/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

dev: ## Run with hot reload (requires air)
	air

docker-up: ## Start Docker containers
	docker-compose -f docker/docker-compose.yml up -d

docker-down: ## Stop Docker containers
	docker-compose -f docker/docker-compose.yml down

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	# We'll implement this later

install-deps: ## Install Go dependencies
	go mod download
	go mod tidy

format: ## Format Go code
	go fmt ./...

lint: ## Run linter
	golangci-lint run