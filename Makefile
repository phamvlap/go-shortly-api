.DEFAULT_GOAL := help

BIN_DIR       := bin
API_CMD       := ./cmd/api
WORKER_CMD    := ./cmd/worker
COVERAGE_FILE := coverage.out

.PHONY: help run worker dev build build-api build-worker \
        test test-cover test-cover-html test-integration fmt \
        vet tidy check swagger clean

##@ General

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make <target>\n"} \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  %-18s %s\n", $$1, $$2 } \
		/^##@/ { printf "\n%s\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Run & Build

run: ## Run the HTTP API server
	go run $(API_CMD)

worker: ## Run the Asynq background worker
	go run $(WORKER_CMD)

dev: ## Run the API with live reload (air)
	air

build: build-api build-worker ## Build both API and worker binaries

build-api: ## Build the API binary to bin/api
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/api $(API_CMD)

build-worker: ## Build the worker binary to bin/worker
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/worker $(WORKER_CMD)

##@ Test & Quality

test: ## Run unit tests with race detector
	go test -race -count=1 ./...

test-cover: ## Run unit tests and print coverage summary
	go test -race -coverprofile=$(COVERAGE_FILE) ./...
	go tool cover -func=$(COVERAGE_FILE)

test-cover-html: test-cover ## Generate and open HTML coverage report
	go tool cover -html=$(COVERAGE_FILE)

test-integration: ## Run integration tests
	go test -race -tags=integration -count=1 ./...

fmt: ## Format Go source files
	gofmt -s -w .

vet: ## Run go vet
	go vet ./...

check: vet test ## Run vet and unit tests

##@ Utilities

tidy: ## Tidy and verify Go module dependencies
	go mod tidy
	go mod verify

swagger: ## Format and regenerate Swagger/OpenAPI docs
	swag fmt -g cmd/api/main.go
	swag init -g cmd/api/main.go -o cmd/api/docs --parseInternal

clean: ## Remove build artifacts and coverage files
	rm -rf $(BIN_DIR) tmp $(COVERAGE_FILE) coverage.html
