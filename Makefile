# Makefile for Prompt Generation API

.PHONY: help build run test clean docker-build docker-up docker-down migrate

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/api cmd/api/main.go
	go build -o bin/migrate cmd/migrate/main.go

run: ## Run the application
	go run cmd/api/main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build files
	rm -rf bin/
	rm -f *.db

tidy: ## Tidy go modules
	go mod tidy

# Docker commands
docker-build: ## Build Docker image
	docker build -t prompt-api:latest .

docker-up: ## Start with docker-compose (PostgreSQL)
	docker-compose up -d

docker-up-mysql: ## Start with MySQL
	docker-compose -f docker-compose.mysql.yml up -d

docker-up-sqlite: ## Start with SQLite
	docker-compose -f docker-compose.sqlite.yml up -d

docker-down: ## Stop docker-compose
	docker-compose down

docker-logs: ## View docker logs
	docker-compose logs -f app

docker-rebuild: ## Rebuild and restart
	docker-compose up -d --build

# Database migrations
migrate: ## Run migrations
	go run cmd/migrate/main.go -action=migrate

migrate-fresh: ## Fresh migration
	go run cmd/migrate/main.go -action=fresh

migrate-drop: ## Drop all tables
	go run cmd/migrate/main.go -action=drop

migrate-seed: ## Seed database
	go run cmd/migrate/main.go -action=seed

# Development
dev: ## Run with hot reload (requires air)
	air

install-tools: ## Install development tools
	go install github.com/cosmtrek/air@latest

# Default target
.DEFAULT_GOAL := help
