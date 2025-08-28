# Root Makefile for todo-crud workspace

FRONTEND_DIR := todo-app
BACKEND_DIR  := todo-app/go-api-backend
DC := $(shell command -v docker-compose >/dev/null 2>&1 && echo docker-compose || echo docker compose)

.PHONY: help install dev-mock dev-backend services-up services-down \
	 lint type-check build preview clean env-mock env-backend check-node check-docker stop \
	 backend-setup backend-run

help:
	@echo "Usage: make <target>"
	@echo "Targets:"
	@echo "  install       Install frontend dependencies"
	@echo "  dev-mock      Run Next.js dev with built-in mock API"
	@echo "  dev-backend   Run Next.js dev against backend at :8080 and start DB services"
	@echo "  services-up   Start Postgres + Redis via Docker Compose"
	@echo "  services-down Stop Postgres + Redis"
	@echo "  lint          Run ESLint"
	@echo "  type-check    Run TypeScript type checks"
	@echo "  build         Build the frontend"
	@echo "  preview       Build and start the frontend"
	@echo "  clean         Clean frontend build artifacts"
	@echo "  stop          Stop dev server and services (best-effort)"

check-node:
	@node -v && npm -v

check-docker:
	@docker --version && $(DC) version

install: check-node
	@cd $(FRONTEND_DIR) && npm install

env-mock:
	@echo "Configuring .env.local for MOCK API (self-hosted)"
	@printf "NEXT_PUBLIC_API_URL=http://localhost:3000\nNEXT_PUBLIC_APP_NAME=Todo CRUD App\nNEXT_PUBLIC_APP_VERSION=1.0.0\nNEXT_PUBLIC_DEBUG=false\nNEXT_PUBLIC_TOKEN_STORAGE_KEY=todo_auth_token\n" > $(FRONTEND_DIR)/.env.local

env-backend:
	@echo "Configuring .env.local for BACKEND at :8080"
	@printf "NEXT_PUBLIC_API_URL=http://localhost:8080\nNEXT_PUBLIC_APP_NAME=Todo CRUD App\nNEXT_PUBLIC_APP_VERSION=1.0.0\nNEXT_PUBLIC_DEBUG=false\nNEXT_PUBLIC_TOKEN_STORAGE_KEY=todo_auth_token\n" > $(FRONTEND_DIR)/.env.local

dev-mock: env-mock
	@echo "Starting Next.js dev (mock API) on http://localhost:3000"
	@cd $(FRONTEND_DIR) && npm run dev

services-up:
	@echo "Starting Postgres + Redis via Docker Compose"
	@$(DC) -f $(BACKEND_DIR)/docker-compose.yml up -d postgres redis

services-down:
	@echo "Stopping Postgres + Redis"
	@$(DC) -f $(BACKEND_DIR)/docker-compose.yml down

dev-backend: env-backend services-up
	@echo "Starting Next.js dev (backend at :8080) on http://localhost:3000"
	@cd $(FRONTEND_DIR) && npm run dev

backend-setup: check-docker
	@echo "Ensuring DB services are up"
	@$(MAKE) services-up
	@echo "Initializing Go module and dependencies (run locally):"
	@echo "  cd $(BACKEND_DIR) && go mod tidy"

backend-run:
	@echo "Starting Go API backend on :8080"
	@cd $(BACKEND_DIR) && DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=todoapp JWT_SECRET=dev-secret-change-me go run ./cmd/server

lint:
	@cd $(FRONTEND_DIR) && npm run lint

type-check:
	@cd $(FRONTEND_DIR) && npm run type-check

build:
	@cd $(FRONTEND_DIR) && npm run build

preview:
	@cd $(FRONTEND_DIR) && npm run preview

clean:
	@cd $(FRONTEND_DIR) && npm run clean

stop:
	@echo "Stopping dev server and services (best-effort)"
	-@pkill -f "next dev" 2>/dev/null || true
	@$(MAKE) services-down
