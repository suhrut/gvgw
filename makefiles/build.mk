# Build targets — produce binaries in $(BIN_DIR)/

.PHONY: build
build: build-gvgwd build-gvgw-proxyd build-gvgwctl ## Build all binaries

.PHONY: build-gvgwd
build-gvgwd: ## Build gvgwd (server daemon)
	@echo ">> building gvgwd"
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/gvgwd ./cmd/gvgwd

.PHONY: build-gvgw-proxyd
build-gvgw-proxyd: ## Build gvgw-proxyd (proxy daemon)
	@echo ">> building gvgw-proxyd"
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/gvgw-proxyd ./cmd/gvgw-proxyd

.PHONY: build-gvgwctl
build-gvgwctl: ## Build gvgwctl (admin CLI)
	@echo ">> building gvgwctl"
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BIN_DIR)/gvgwctl ./cmd/gvgwctl

.PHONY: install
install: ## Install all binaries to GOBIN
	$(GO) install $(GOFLAGS) $(LDFLAGS) ./cmd/...
