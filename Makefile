help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ { printf "  %-15s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

check: ## Run linting checks
	golangci-lint run

test: ## Run tests with coverage
	go test ./... -cover

.PHONY: help check test

