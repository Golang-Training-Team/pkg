.PHONY: lint test build help lint-local test-local build-local

CI_IMAGE ?= fincard-ci-runner:1.25

# Shared Docker execution wrapper with SSH, Git config, and host-level Go caches
DOCKER_RUN = docker run --rm \
	--user $(shell id -u):$(shell id -g) \
	-e HOME=$(HOME) \
	-v "$(PWD):/app" \
	-v "$(HOME)/.ssh:$(HOME)/.ssh:ro" \
	-v "$(HOME)/.gitconfig:$(HOME)/.gitconfig:ro" \
	-v "$(HOME)/go/pkg/mod:/go/pkg/mod" \
	-v "$(HOME)/.cache/go-build:$(HOME)/.cache/go-build" \
	-v "$(HOME)/.cache/golangci-lint:$(HOME)/.cache/golangci-lint" \
	-w /app

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ==================== CI / APP ====================
lint: ## Run Linter in container
	@echo "=== Running Linter ==="
	@$(DOCKER_RUN) $(CI_IMAGE) golangci-lint run -c .golangci.yaml ./...

test: ## Run Unit Tests in container
	@echo "=== Running Unit Tests ==="
	@mkdir -p dist
	@$(DOCKER_RUN) $(CI_IMAGE) go test -v ./... -coverprofile=dist/coverage.out

build: ## Verify Build in container
	@echo "=== Verifying Build ==="
	@$(DOCKER_RUN) $(CI_IMAGE) go build ./...

# ==================== LOCAL DEV ====================
lint-local: ## Run Linter locally
	@echo "=== Running Linter locally ==="
	@golangci-lint run -c .golangci.yaml ./...

test-local: ## Run Unit Tests locally
	@echo "=== Running Unit Tests locally ==="
	@mkdir -p dist
	@go test -v ./... -coverprofile=dist/coverage.out

build-local: ## Verify Build locally
	@echo "=== Verifying Build locally ==="
	@go build ./...
