# Test targets

.PHONY: test
test: ## Run all unit tests
	$(GO) test $(GOFLAGS) -race -cover ./...

.PHONY: test-short
test-short: ## Run only short tests
	$(GO) test $(GOFLAGS) -short -race ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage report
	$(GO) test $(GOFLAGS) -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

.PHONY: test-integration
test-integration: ## Run integration tests (build tag: integration)
	$(GO) test $(GOFLAGS) -race -tags=integration ./test/integration/...
