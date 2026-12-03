# go-mcp-gitea Makefile

BINARY_NAME := go-mcp-gitea
GO_MIN_VERSION := 1.25
GO ?= go

# Version is read from the VERSION file and injected at compile time.
VERSION := $(shell cat VERSION 2>/dev/null | tr -d '[:space:]')
ifeq ($(VERSION),)
$(error VERSION file is missing or empty)
endif

# Build flags
LDFLAGS := -s -w -X main.Version=$(VERSION)
BUILD_FLAGS := -trimpath -ldflags "$(LDFLAGS)"

.PHONY: all check build clean run-http help

all: check build

# check: verify that the Go toolchain is installed and meets the minimum version
check:
	@echo "Checking Go toolchain..."
	@command -v $(GO) >/dev/null 2>&1 || { \
	    echo "error: Go is not installed or not in PATH"; \
	    exit 1; \
	}
	@GO_VER=$$($(GO) env GOVERSION 2>/dev/null | sed 's/^go//'); \
	if [ -z "$$GO_VER" ]; then \
	    echo "error: cannot determine Go version"; \
	    exit 1; \
	fi; \
	GO_MAJOR=$$(echo $$GO_VER | cut -d. -f1); \
	GO_MINOR=$$(echo $$GO_VER | cut -d. -f2); \
	REQ_MAJOR=$$(echo $(GO_MIN_VERSION) | cut -d. -f1); \
	REQ_MINOR=$$(echo $(GO_MIN_VERSION) | cut -d. -f2); \
	if [ "$$GO_MAJOR" -lt "$$REQ_MAJOR" ] || { [ "$$GO_MAJOR" -eq "$$REQ_MAJOR" ] && [ "$$GO_MINOR" -lt "$$REQ_MINOR" ]; }; then \
	    echo "error: Go $$GO_VER is installed, but Go $(GO_MIN_VERSION) or newer is required"; \
	    exit 1; \
	fi; \
	echo "Go $$GO_VER detected (minimum $(GO_MIN_VERSION) required)"

# build: synchronize dependencies and compile the release binary
build: check
	@echo "Running go mod tidy..."
	@$(GO) mod tidy
	@echo "Building $(BINARY_NAME) $(VERSION)..."
	@$(GO) build $(BUILD_FLAGS) -o $(BINARY_NAME) .
	@echo "Built ./$(BINARY_NAME) ($(VERSION))"

# run-http: run the server in HTTP mode on port 8000
run-http: build
	@./$(BINARY_NAME) server -p 8000

# clean: remove build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME) $(BINARY_NAME).exe
	@echo "Cleaned"

# help: show available targets
help:
	@echo "Available targets:"
	@echo "  make          - run check and build"
	@echo "  make check    - verify Go toolchain version (>= $(GO_MIN_VERSION))"
	@echo "  make build    - run go mod tidy and build the release binary"
	@echo "  make run-http - build and run the server in HTTP mode on port 8000"
	@echo "  make clean    - remove build artifacts"
	@echo "  make help     - show this help"
