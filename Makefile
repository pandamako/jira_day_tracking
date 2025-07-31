.PHONY: help build test test-unit test-integration test-e2e test-coverage test-bench test-retry test-timezone test-errors clean lint format deps install run

# Variables
BINARY_NAME=jira-tracker
BUILD_DIR=bin
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Dependencies
deps: ## Download and tidy dependencies
	go mod download
	go mod tidy

# Build commands
build: ## Build the application
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/

build-all: ## Build for all platforms
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/

install: ## Install the application
	go install ./cmd/

# Test commands
test: test-unit test-integration ## Run all tests

test-unit: ## Run unit tests
	go test -v -race ./internal/... ./pkg/... ./cmd/...

test-integration: ## Run integration tests
	go test -v -tags=integration ./tests/integration/...

test-e2e: build ## Run end-to-end tests
	go test -v -tags=e2e ./tests/e2e/...

test-coverage: ## Run tests with coverage
	go test -v -race -coverprofile=$(COVERAGE_FILE) ./...
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	go tool cover -func=$(COVERAGE_FILE)
	@echo "Coverage report generated: $(COVERAGE_HTML)"

test-bench: ## Run benchmark tests
	go test -v -bench=. -benchmem ./...

test-retry: ## Run retry logic tests
	go test -v -run="TestRetry" ./...

test-timezone: ## Run timezone handling tests
	go test -v -run="TestTimezone" ./...

test-errors: ## Run error handling tests
	go test -v -run="TestError" ./...

# Code quality
lint: ## Run linters
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

format: ## Format code
	go fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports not installed. Install with: go install golang.org/x/tools/cmd/goimports@latest"; \
	fi

# Development
run: build ## Build and run the application
	./$(BUILD_DIR)/$(BINARY_NAME) --help

dev: ## Development mode (install deps, format, test, build)
	$(MAKE) deps
	$(MAKE) format
	$(MAKE) test-unit
	$(MAKE) build

# CI/CD
ci: ## Run CI pipeline (format, lint, test, build)
	$(MAKE) format
	$(MAKE) lint
	$(MAKE) test
	$(MAKE) build

# Cleanup
clean: ## Clean build artifacts and test cache
	rm -rf $(BUILD_DIR)
	rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)
	go clean -testcache
	go clean -modcache

# Docs
docs: ## Generate documentation
	@echo "Generating documentation..."
	@if command -v godoc >/dev/null 2>&1; then \
		echo "Starting godoc server at http://localhost:6060"; \
		godoc -http=:6060; \
	else \
		echo "godoc not installed. Install with: go install golang.org/x/tools/cmd/godoc@latest"; \
	fi

# Docker (future)
docker-build: ## Build Docker image
	@echo "Docker support coming soon..."

docker-run: ## Run in Docker container
	@echo "Docker support coming soon..."

# Release (future)
release: ## Create a release
	@echo "Release pipeline coming soon..."
