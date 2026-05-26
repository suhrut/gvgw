# gvgw — Generic Virtual Gateway
# Root Makefile orchestrates per-subsystem makefiles in makefiles/

.DEFAULT_GOAL := help

# Include shared variables first, then subsystem makefiles
include makefiles/common.mk
include makefiles/build.mk
include makefiles/test.mk
include makefiles/lint.mk

.PHONY: help
help: ## Show this help message
	@echo "gvgw — Generic Virtual Gateway"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Available targets:"
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort -u | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-22s %s\n", $$1, $$2}'

.PHONY: all
all: lint test build ## Run lint, test, and build (default workflow)

.PHONY: clean
clean: ## Remove build artifacts and Go caches
	rm -rf $(BIN_DIR) $(DIST_DIR)
	$(GO) clean -cache -testcache
