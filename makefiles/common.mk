# Common variables shared across all subsystem makefiles

# Build directories
BIN_DIR  := bin
DIST_DIR := dist

# Module path
MODULE := github.com/suhrut/gvgw

# Version info (override on command line or from CI)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# LDFLAGS for version embedding (internal/version package — to be created)
LDFLAGS := -ldflags "\
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)"

# Go toolchain
GO      ?= go
GOFLAGS ?= -trimpath
