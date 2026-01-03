.PHONY: help install dev build clean docker-up docker-down docker-clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install all dependencies
	@echo "Installing frontend dependencies..."
	cd frontend && npm install
	@echo "Installing backend dependencies..."
	cd backend && go mod download
	@echo "Done!"

dev: ## Run development servers locally
	@echo "Starting development servers..."
	@echo "Make sure PostgreSQL is running!"
	@make -j 2 dev-backend dev-frontend

dev-backend: ## Run backend in development mode with Air
	cd backend && air

dev-frontend: ## Run frontend in development mode
	cd frontend && npm run dev

build-backend: ## Build backend binary
	cd backend && go build -o bin/server main.go

build-frontend: ## Build frontend for production
	cd frontend && npm run build

docker-up: ## Start all Docker services
	docker-compose up

docker-up-d: ## Start all Docker services in detached mode
	docker-compose up -d

docker-down: ## Stop all Docker services
	docker-compose down

docker-clean: ## Stop and remove all containers, volumes, and images
	docker-compose down -v --rmi all

docker-logs: ## View Docker logs
	docker-compose logs -f

docker-backend-logs: ## View backend logs
	docker-compose logs -f backend

docker-frontend-logs: ## View frontend logs
	docker-compose logs -f frontend

clean: ## Clean build artifacts
	rm -rf backend/bin
	rm -rf frontend/.next
	rm -rf frontend/node_modules

