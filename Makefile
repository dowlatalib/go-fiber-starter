.PHONY: help build run dev test clean migrate-up migrate-down migrate-create sqlc docker-up docker-down

# Variables
APP_NAME=go-fiber-starter
MAIN_PATH=./cmd/main.go
BUILD_DIR=./build
MIGRATION_DIR=./internal/database/migrations
DATABASE_URL?=postgres://postgres:postgres@localhost:5432/go_fiber_starter?sslmode=disable

# Help
help:
	@echo "Available commands:"
	@echo "  make build          - Build the application"
	@echo "  make run            - Run the application"
	@echo "  make dev            - Run with hot reload (requires air)"
	@echo "  make test           - Run tests"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make migrate-up     - Run database migrations"
	@echo "  make migrate-down   - Rollback last migration"
	@echo "  make migrate-create - Create new migration (NAME=migration_name)"
	@echo "  make sqlc           - Generate SQLC code"
	@echo "  make docker-up      - Start Docker containers"
	@echo "  make docker-down    - Stop Docker containers"

# Build
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run
run:
	@go run $(MAIN_PATH)

# Development with hot reload
dev:
	@air -c .air.toml

# Test
test:
	@go test -v -cover ./...

# Test with coverage report
test-coverage:
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Clean
clean:
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Database Migrations
migrate-up:
	@migrate -database "$(DATABASE_URL)" -path $(MIGRATION_DIR) up

migrate-down:
	@migrate -database "$(DATABASE_URL)" -path $(MIGRATION_DIR) down 1

migrate-force:
	@migrate -database "$(DATABASE_URL)" -path $(MIGRATION_DIR) force $(VERSION)

migrate-create:
ifndef NAME
	$(error NAME is required. Usage: make migrate-create NAME=create_users_table)
endif
	@migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(NAME)

migrate-version:
	@migrate -database "$(DATABASE_URL)" -path $(MIGRATION_DIR) version

# SQLC
sqlc:
	@sqlc generate

sqlc-verify:
	@sqlc verify

# Docker
docker-up:
	@docker-compose up -d

docker-down:
	@docker-compose down

docker-logs:
	@docker-compose logs -f

# Install development tools
install-tools:
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@go install github.com/air-verse/air@latest

# Format code
fmt:
	@go fmt ./...

# Lint
lint:
	@golangci-lint run

# Tidy dependencies
tidy:
	@go mod tidy

# Generate all
generate: sqlc
	@echo "Code generation complete"
