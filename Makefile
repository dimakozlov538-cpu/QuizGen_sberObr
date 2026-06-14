.PHONY: help build run dev test lint migrate-up migrate-down migrate-create \
        docker-build docker-up docker-down docker-logs clean fmt vet

# ─── Variables ────────────────────────────────────────────────────────────────
APP_NAME     := quizgen
CMD_DIR      := ./cmd/server
BIN_DIR      := ./bin
BIN          := $(BIN_DIR)/$(APP_NAME)
MIGRATIONS   := ./migrations
DB_URL       ?= $(shell grep -E '^DB_' .env | xargs | sed 's/ /\&/g')


ifneq (,$(wildcard .env))
    include .env
    export
endif

DB_DSN := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# ─── Help ─────────────────────────────────────────────────────────────────────
help: 
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ─── Build ────────────────────────────────────────────────────────────────────
build: 
	@echo "→ Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -ldflags="-w -s" -o $(BIN) $(CMD_DIR)
	@echo "✓ Binary: $(BIN)"

run: build 
	$(BIN)

dev: 
	air -c .air.toml

# ─── Code quality ─────────────────────────────────────────────────────────────
fmt: 
	gofmt -w .
	goimports -w . 2>/dev/null || true

vet: 
	go vet ./...

lint: 
	golangci-lint run ./...

test: 
	go test -v -race -coverprofile=coverage.out ./...

test-cover: test 
	go tool cover -html=coverage.out

# ─── Database migrations ──────────────────────────────────────────────────────
migrate-up: 
	@echo "→ Running migrations UP..."
	go run ./scripts/migrate/main.go up

migrate-down: 
	@echo "→ Running migrations DOWN..."
	go run ./scripts/migrate/main.go down

migrate-create: 
	@if [ -z "$(NAME)" ]; then echo "Usage: make migrate-create NAME=description"; exit 1; fi
	@TIMESTAMP=$$(date +%Y%m%d%H%M%S); \
	 touch $(MIGRATIONS)/$${TIMESTAMP}_$(NAME).up.sql; \
	 touch $(MIGRATIONS)/$${TIMESTAMP}_$(NAME).down.sql; \
	 echo "✓ Created: $(MIGRATIONS)/$${TIMESTAMP}_$(NAME).{up,down}.sql"

migrate-status: 
	go run ./scripts/migrate/main.go status

# ─── Docker ───────────────────────────────────────────────────────────────────
docker-build: 
	docker compose build

docker-up: 
	docker compose up -d
	@echo "✓ Services started. App: http://localhost:$(APP_PORT)"

docker-up-dev: 
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up

docker-down:
	docker compose down

docker-down-v: 
	docker compose down -v

docker-logs: 
	docker compose logs -f app

docker-ps: 
	docker compose ps

# ─── Utilities ────────────────────────────────────────────────────────────────
clean: 
	rm -rf $(BIN_DIR) coverage.out tmp/

deps: 
	go mod download
	go mod tidy

setup: deps 
	@if [ ! -f .env ]; then cp .env.example .env; echo "✓ Created .env from .env.example"; fi
	@mkdir -p $(BIN_DIR)

seed: 
	go run ./scripts/seed/main.go
