.PHONY: build run test docker-build docker-run clean deps help

APP_NAME=document-server
BUILD_DIR=bin
MAIN_PATH=cmd/main.go

help: ## Показать доступные команды
	@echo "Доступные команды:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Собрать приложение
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "Build completed: $(BUILD_DIR)/$(APP_NAME)"

run: ## Запустить приложение локально
	@echo "Starting $(APP_NAME) in development mode..."
	@set APP_ENV=development&& set DATABASE_URL=postgres://user:password@localhost/document_db?sslmode=disable&& set ADMIN_TOKEN=admin_secret_token_123&& set PORT=8080&& set FILES_DIR=./files&& go run $(MAIN_PATH)

run-prod: ## Запустить в продакшн режиме
	@echo "Starting in production mode..."
	@set APP_ENV=production&& set DATABASE_URL=postgres://user:password@localhost/document_db?sslmode=disable&& set ADMIN_TOKEN=admin_secret_token_123&& set PORT=8080&& set FILES_DIR=./files&& go run $(MAIN_PATH)

run-minimal: ## Запустить минимальный режим
	@echo "Starting in minimal mode..."
	@set APP_ENV=minimal&& set ADMIN_TOKEN=admin_secret_token_123&& set PORT=8080&& set FILES_DIR=./files&& go run $(MAIN_PATH)


docker-build: ## Собрать Docker образ
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME) .

docker-run: ## Запустить с Docker Compose
	@echo "Starting with Docker Compose..."
	@docker-compose up --build

docker-stop: ## Остановить Docker Compose
	@echo "Stopping Docker services..."
	@docker-compose down

clean: ## Очистить сборочные файлы
	@echo "Cleaning build artifacts..."
	@if exist $(BUILD_DIR) rmdir /s /q $(BUILD_DIR)
	@if exist files rmdir /s /q files
	@if exist test_files rmdir /s /q test_files

deps: ## Установить зависимости
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

fmt: ## Форматировать код
	@echo "Formatting code..."
	@go fmt ./...

lint: ## Запустить линтер (если установлен)
	@echo "Running linter..."
	@golangci-lint run || echo "golangci-lint not installed"

dev-setup: deps ## Настроить окружение для разработки
	@echo "Setting up development environment..."
	@if not exist files mkdir files
	@echo "Development environment ready!"

logs: ## Показать логи Docker Compose
	@docker-compose logs -f

status: ## Показать статус сервисов
	@docker-compose ps

# Дополнительные команды для удобства
run-custom: ## Запустить с кастомными настройками
	@echo "Starting with custom settings..."
	@echo "Usage: make run-custom DATABASE_URL=your_url ADMIN_TOKEN=your_token"
	@set APP_ENV=development&& go run $(MAIN_PATH)

show-config: ## Показать текущую конфигурацию
	@echo "Current configuration:"
	@echo "APP_ENV: %APP_ENV%"
	@echo "DATABASE_URL: %DATABASE_URL%"
	@echo "ADMIN_TOKEN: %ADMIN_TOKEN%"
	@echo "PORT: %PORT%"
	@echo "FILES_DIR: %FILES_DIR%"