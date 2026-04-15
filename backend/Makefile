.PHONY: run build dev test migrate db-up db-down clean

# Ensure Go is in PATH (installed to ~/.local/go)
export PATH := $(HOME)/.local/go/bin:$(HOME)/go/bin:$(PATH)

# Load .env if it exists
ifneq (,$(wildcard ./.env))
	include .env
	export
endif

## run: Run the backend server
run:
	go run ./cmd/server

## build: Build the binary
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/setscript ./cmd/server

## dev: Run backend + frontend concurrently
dev:
	@echo "Starting backend and frontend..."
	@$(MAKE) -j2 dev-backend dev-frontend

dev-backend:
	go run ./cmd/server

dev-frontend:
	cd ../frontend && npm run dev

## test: Run all tests
test:
	go test -v -race ./...

## migrate: Run database migrations
migrate:
	go run ./cmd/server -migrate

## db-up: Start PostgreSQL container
db-up:
	docker-compose up -d postgres

## db-down: Stop PostgreSQL container
db-down:
	docker-compose down

## clean: Remove build artifacts
clean:
	rm -rf bin/
	go clean -cache
