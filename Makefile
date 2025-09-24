# MyCLI - Powerful CLI Password Manager
# Makefile for build automation

# Variables / Переменные
BINARY_NAME=mycli
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(shell git rev-parse --short HEAD)
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Directories / Директории
BIN_DIR=bin
DIST_DIR=dist
COVERAGE_DIR=coverage

# Colors for output / Цвета для вывода
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
PURPLE=\033[0;35m
CYAN=\033[0;36m
WHITE=\033[1;37m
NC=\033[0m # No Color

# Default target / Цель по умолчанию
.PHONY: help
help: ## Show this help message / Показать справку
	@echo "$(CYAN)MyCLI - Powerful CLI Password Manager$(NC)"
	@echo "$(YELLOW)Available targets:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build targets / Цели сборки
.PHONY: build
build: clean ## Build for current platform / Собрать для текущей платформы
	@echo "$(BLUE)Building $(BINARY_NAME) for current platform...$(NC)"
	@mkdir -p $(BIN_DIR)
	go build $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) cmd/mycli/main.go
	@echo "$(GREEN)✓ Build completed: $(BIN_DIR)/$(BINARY_NAME)$(NC)"

.PHONY: build-all
build-all: clean ## Build for all platforms / Собрать для всех платформ
	@echo "$(BLUE)Building $(BINARY_NAME) for all platforms...$(NC)"
	@mkdir -p $(DIST_DIR)
	@echo "$(YELLOW)Building for Linux AMD64...$(NC)"
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 cmd/mycli/main.go
	@echo "$(YELLOW)Building for Linux ARM64...$(NC)"
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 cmd/mycli/main.go
	@echo "$(YELLOW)Building for macOS AMD64...$(NC)"
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/mycli/main.go
	@echo "$(YELLOW)Building for macOS ARM64...$(NC)"
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/mycli/main.go
	@echo "$(YELLOW)Building for Windows AMD64...$(NC)"
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/mycli/main.go
	@echo "$(YELLOW)Building for Windows ARM64...$(NC)"
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe cmd/mycli/main.go
	@echo "$(GREEN)✓ All builds completed in $(DIST_DIR)/$(NC)"

.PHONY: build-linux
build-linux: clean ## Build for Linux / Собрать для Linux
	@echo "$(BLUE)Building $(BINARY_NAME) for Linux...$(NC)"
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-linux cmd/mycli/main.go
	@echo "$(GREEN)✓ Linux build completed: $(BIN_DIR)/$(BINARY_NAME)-linux$(NC)"

.PHONY: build-macos
build-macos: clean ## Build for macOS / Собрать для macOS
	@echo "$(BLUE)Building $(BINARY_NAME) for macOS...$(NC)"
	@mkdir -p $(BIN_DIR)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-macos cmd/mycli/main.go
	@echo "$(GREEN)✓ macOS build completed: $(BIN_DIR)/$(BINARY_NAME)-macos$(NC)"

.PHONY: build-windows
build-windows: clean ## Build for Windows / Собрать для Windows
	@echo "$(BLUE)Building $(BINARY_NAME) for Windows...$(NC)"
	@mkdir -p $(BIN_DIR)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME)-windows.exe cmd/mycli/main.go
	@echo "$(GREEN)✓ Windows build completed: $(BIN_DIR)/$(BINARY_NAME)-windows.exe$(NC)"

# Test targets / Цели тестирования
.PHONY: test
test: ## Run all tests / Запустить все тесты
	@echo "$(BLUE)Running all tests...$(NC)"
	go test -v ./...
	@echo "$(GREEN)✓ All tests completed$(NC)"

.PHONY: test-cmd
test-cmd: ## Run command tests / Запустить тесты команд
	@echo "$(BLUE)Running command tests...$(NC)"
	go test -v ./cmd/tests/...
	@echo "$(GREEN)✓ Command tests completed$(NC)"

.PHONY: test-coverage
test-coverage: ## Run tests with coverage / Запустить тесты с покрытием
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	go test -v -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "$(GREEN)✓ Coverage report generated: $(COVERAGE_DIR)/coverage.html$(NC)"

.PHONY: test-race
test-race: ## Run tests with race detection / Запустить тесты с race detection
	@echo "$(BLUE)Running tests with race detection...$(NC)"
	go test -race -v ./...
	@echo "$(GREEN)✓ Race detection tests completed$(NC)"

.PHONY: test-bench
test-bench: ## Run benchmark tests / Запустить бенчмарк тесты
	@echo "$(BLUE)Running benchmark tests...$(NC)"
	go test -bench=. -benchmem ./...
	@echo "$(GREEN)✓ Benchmark tests completed$(NC)"

# Lint targets / Цели линтинга
.PHONY: lint
lint: ## Run linters / Запустить линтеры
	@echo "$(BLUE)Running linters...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint not found, installing...$(NC)"; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi
	@echo "$(GREEN)✓ Linting completed$(NC)"

.PHONY: fmt
fmt: ## Format code / Форматировать код
	@echo "$(BLUE)Formatting code...$(NC)"
	go fmt ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

.PHONY: vet
vet: ## Run go vet / Запустить go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	go vet ./...
	@echo "$(GREEN)✓ Go vet completed$(NC)"

# Development targets / Цели разработки
.PHONY: run
run: ## Run the application / Запустить приложение
	@echo "$(BLUE)Running $(BINARY_NAME)...$(NC)"
	go run cmd/mycli/main.go

.PHONY: run-server
run-server: ## Run gRPC server / Запустить gRPC сервер
	@echo "$(BLUE)Running gRPC server...$(NC)"
	go run cmd/mycli/main.go server

.PHONY: run-client
run-client: ## Run gRPC client / Запустить gRPC клиент
	@echo "$(BLUE)Running gRPC client...$(NC)"
	go run cmd/mycli/main.go client

.PHONY: dev
dev: ## Start development mode / Запустить режим разработки
	@echo "$(BLUE)Starting development mode...$(NC)"
	@echo "$(YELLOW)Watching for changes...$(NC)"
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "$(YELLOW)Air not found, installing...$(NC)"; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Docker targets / Цели Docker
.PHONY: docker-build
docker-build: ## Build Docker image / Собрать Docker образ
	@echo "$(BLUE)Building Docker image...$(NC)"
	docker build -t $(BINARY_NAME):$(VERSION) .
	docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest
	@echo "$(GREEN)✓ Docker image built: $(BINARY_NAME):$(VERSION)$(NC)"

.PHONY: docker-run
docker-run: ## Run Docker container / Запустить Docker контейнер
	@echo "$(BLUE)Running Docker container...$(NC)"
	docker run -it --rm $(BINARY_NAME):latest

.PHONY: docker-push
docker-push: ## Push Docker image / Отправить Docker образ
	@echo "$(BLUE)Pushing Docker image...$(NC)"
	docker push $(BINARY_NAME):$(VERSION)
	docker push $(BINARY_NAME):latest
	@echo "$(GREEN)✓ Docker image pushed$(NC)"

# Clean targets / Цели очистки
.PHONY: clean
clean: ## Clean build artifacts / Очистить артефакты сборки
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -rf $(BIN_DIR)
	rm -rf $(DIST_DIR)
	rm -rf $(COVERAGE_DIR)
	go clean
	@echo "$(GREEN)✓ Clean completed$(NC)"

.PHONY: clean-mod
clean-mod: ## Clean Go modules / Очистить Go модули
	@echo "$(BLUE)Cleaning Go modules...$(NC)"
	go clean -modcache
	@echo "$(GREEN)✓ Go modules cleaned$(NC)"

# Install targets / Цели установки
.PHONY: install
install: build ## Install to system / Установить в систему
	@echo "$(BLUE)Installing $(BINARY_NAME)...$(NC)"
	sudo cp $(BIN_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "$(GREEN)✓ $(BINARY_NAME) installed to /usr/local/bin/$(NC)"

.PHONY: uninstall
uninstall: ## Uninstall from system / Удалить из системы
	@echo "$(BLUE)Uninstalling $(BINARY_NAME)...$(NC)"
	sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "$(GREEN)✓ $(BINARY_NAME) uninstalled$(NC)"

# Release targets / Цели релиза
.PHONY: release
release: test lint build-all ## Create release / Создать релиз
	@echo "$(BLUE)Creating release...$(NC)"
	@echo "$(YELLOW)Version: $(VERSION)$(NC)"
	@echo "$(YELLOW)Build Time: $(BUILD_TIME)$(NC)"
	@echo "$(YELLOW)Git Commit: $(GIT_COMMIT)$(NC)"
	@echo "$(GREEN)✓ Release ready in $(DIST_DIR)/$(NC)"

.PHONY: release-check
release-check: ## Check release artifacts / Проверить артефакты релиза
	@echo "$(BLUE)Checking release artifacts...$(NC)"
	@ls -la $(DIST_DIR)/
	@echo "$(GREEN)✓ Release artifacts checked$(NC)"

# Dependencies / Зависимости
.PHONY: deps
deps: ## Download dependencies / Скачать зависимости
	@echo "$(BLUE)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy
	@echo "$(GREEN)✓ Dependencies downloaded$(NC)"

.PHONY: deps-update
deps-update: ## Update dependencies / Обновить зависимости
	@echo "$(BLUE)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

# Security targets / Цели безопасности
.PHONY: security
security: ## Run security checks / Запустить проверки безопасности
	@echo "$(BLUE)Running security checks...$(NC)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "$(YELLOW)gosec not found, installing...$(NC)"; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi
	@echo "$(GREEN)✓ Security checks completed$(NC)"

# Documentation targets / Цели документации
.PHONY: docs
docs: ## Generate documentation / Сгенерировать документацию
	@echo "$(BLUE)Generating documentation...$(NC)"
	godoc -http=:6060
	@echo "$(GREEN)✓ Documentation available at http://localhost:6060$(NC)"

.PHONY: docs-serve
docs-serve: ## Serve documentation / Запустить документацию
	@echo "$(BLUE)Serving documentation...$(NC)"
	@echo "$(YELLOW)Documentation available at http://localhost:6060$(NC)"
	godoc -http=:6060

# All-in-one targets / Все-в-одном цели
.PHONY: all
all: deps fmt vet lint test build ## Run everything / Запустить все
	@echo "$(GREEN)✓ All tasks completed$(NC)"

.PHONY: ci
ci: deps fmt vet lint test-coverage build ## Run CI pipeline / Запустить CI пайплайн
	@echo "$(GREEN)✓ CI pipeline completed$(NC)"

# Show version / Показать версию
.PHONY: version
version: ## Show version info / Показать информацию о версии
	@echo "$(CYAN)MyCLI Version Information$(NC)"
	@echo "$(YELLOW)Version:$(NC) $(VERSION)"
	@echo "$(YELLOW)Build Time:$(NC) $(BUILD_TIME)"
	@echo "$(YELLOW)Git Commit:$(NC) $(GIT_COMMIT)"
	@echo "$(YELLOW)Go Version:$(NC) $(shell go version)"
