# ====================================================================================
# Configuration
# ====================================================================================

SHELL := bash

GO := go
GOBIN := $(shell $(GO) env GOBIN)
ifeq (,$(GOBIN))
GOBIN := $(shell $(GO) env GOPATH)/bin
endif
export PATH := $(GOBIN):$(PATH)

PROTOC := protoc
PROTO_ROOT := proto
THIRD_PARTY := third_party
X_ROOT := x

BIN_DIR := bin
SERVER_BIN := $(BIN_DIR)/server
SERVER_PKG := ./cmd/server

# protoc plugin versions (pin where helpful; cosmos-style tooling)
PG_GO := google.golang.org/protobuf/cmd/protoc-gen-go@latest
PG_GRPC := google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
PG_GW := github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
PG_OPENAPI := github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# Generator options
GO_OUT_OPTS := --go_out=paths=source_relative:
GO_GRPC_OUT_OPTS := --go-grpc_out=paths=source_relative:
GW_OUT_OPTS := --grpc-gateway_out=paths=source_relative:

# Collected proto files (for debugging and some utilities)
PROTO_FILES := $(shell find $(PROTO_ROOT) -type f -name "*.proto" | sort)

# ====================================================================================
# Helpers
# ====================================================================================

.PHONY: help
help:
	@echo "Available commands:"
	@echo "  install-tools    - Install required protoc plugins"
	@echo "  check-tools      - Check if required tools are installed"
	@echo "  print-versions   - Print versions of Go and key tools"
	@echo ""
	@echo "  proto-lint       - Lint proto files (requires buf)"
	@echo "  list-protos      - List all found proto files (for debugging)"
	@echo "  proto-gen        - Generate protobufs for all modules"
	@echo "  proto-verify     - Ensure 'proto-gen' produces no git diffs"
	@echo "  proto-clean      - Remove generated .pb.go and gateway files"
	@echo ""
	@echo "  build            - Build the server binary"
	@echo "  run              - Run the server"
	@echo "  test             - Run unit tests with race + coverage"
	@echo "  fmt              - go fmt ./..."
	@echo "  vet              - go vet ./..."
	@echo "  lint             - golangci-lint (if installed) else 'go vet'"
	@echo "  tidy             - go mod tidy && go mod download"
	@echo "  clean            - Clean binaries and generated artifacts"
	@echo ""
	@echo "  ci               - Run checks used in CI (lint, test, proto-verify)"
	@echo "  help             - Show this help"

# ====================================================================================
# Tooling
# ====================================================================================

.PHONY: install-tools check-tools print-versions

install-tools:
	@echo "🔧 Installing protoc plugins to $(GOBIN) ..."
	@$(GO) install $(PG_GO)
	@$(GO) install $(PG_GRPC)
	@$(GO) install $(PG_GW)
	@$(GO) install $(PG_OPENAPI)
	@command -v buf >/dev/null 2>&1 || echo "ℹ️  Optional: install buf from https://buf.build (for proto-lint)"
	@command -v golangci-lint >/dev/null 2>&1 || echo "ℹ️  Optional: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
	@echo "✅ Tools installation step completed"

check-tools:
	@echo "🔎 Checking required tools..."
	@command -v $(PROTOC) >/dev/null || { echo "❌ missing: protoc (macOS: 'brew install protobuf' | Ubuntu/Debian: 'sudo apt install protobuf-compiler')"; exit 1; }
	@command -v protoc-gen-go >/dev/null || { echo "❌ missing: protoc-gen-go (run 'make install-tools')"; exit 1; }
	@command -v protoc-gen-go-grpc >/dev/null || { echo "❌ missing: protoc-gen-go-grpc (run 'make install-tools')"; exit 1; }
	@command -v protoc-gen-grpc-gateway >/dev/null || { echo "❌ missing: protoc-gen-grpc-gateway (run 'make install-tools')"; exit 1; }
	@command -v protoc-gen-openapiv2 >/dev/null || { echo "❌ missing: protoc-gen-openapiv2 (run 'make install-tools')"; exit 1; }
	@echo "✅ All required tools found"

print-versions:
	@echo "Go:        $$($(GO) version)"
	@echo "protoc:    $$($(PROTOC) --version 2>/dev/null || echo not found)"
	@echo "buf:       $$(buf --version 2>/dev/null || echo not found)"
	@echo "golangci:  $$(golangci-lint version 2>/dev/null | head -n1 || echo not found)"

# ====================================================================================
# Proto tasks
# ====================================================================================

.PHONY: proto-lint list-protos proto-gen proto-verify proto-clean

proto-lint:
	@command -v buf >/dev/null || { echo "❌ buf not installed. See https://buf.build/docs/installation"; exit 1; }
	@echo "🔍 Linting protobufs with buf..."
	@cd $(PROTO_ROOT) && buf lint
	@echo "✅ Proto lint passed"

list-protos:
	@echo "Found proto files:" && echo "$(PROTO_FILES)" | tr ' ' '\n'

proto-gen: check-tools
	@echo "🔄 Generating protos per-module..."
	@for mod in $$(ls $(PROTO_ROOT)); do \
		if [ -d "$(PROTO_ROOT)/$$mod" ]; then \
			echo " -> module: $$mod"; \
			mkdir -p $(X_ROOT)/$$mod/types; \
			mkdir -p docs/swagger; \
			( \
				cd $(PROTO_ROOT)/$$mod >/dev/null || exit 1; \
				FILES=$$(find . -maxdepth 1 -name "*.proto" -print); \
				if [ -n "$$FILES" ]; then \
					$(PROTOC) -I. -I$(abspath $(THIRD_PARTY)) -I$(abspath $(PROTO_ROOT)) \
						$(GO_OUT_OPTS)$(abspath $(X_ROOT)/$$mod/types) \
						$(GO_GRPC_OUT_OPTS)$(abspath $(X_ROOT)/$$mod/types) \
						$(GW_OUT_OPTS)$(abspath $(X_ROOT)/$$mod/types) \
						--openapiv2_out=logtostderr=true:$(abspath docs/swagger) \
						$$FILES || exit 1; \
				fi; \
			); \
		fi \
	done
	@echo "✅ Protos + Swagger generated."

proto-verify: proto-gen
	@echo "🔐 Verifying generated files are reproducible (double-generation diff)..."
	@dir1=$$(mktemp -d); dir2=$$(mktemp -d); \
	set -e; \
	$(MAKE) -s proto-gen >/dev/null; \
	cp -f x/hello/types/*.pb.go $$dir1 2>/dev/null || true; \
	cp -f x/hello/types/*.pb.gw.go $$dir1 2>/dev/null || true; \
	cp -f x/hello/types/*grpc.pb.go $$dir1 2>/dev/null || true; \
	$(MAKE) -s proto-gen >/dev/null; \
	cp -f x/hello/types/*.pb.go $$dir2 2>/dev/null || true; \
	cp -f x/hello/types/*.pb.gw.go $$dir2 2>/dev/null || true; \
	cp -f x/hello/types/*grpc.pb.go $$dir2 2>/dev/null || true; \
	if diff -ru $$dir1 $$dir2 >/dev/null; then \
		echo "✅ Generated files reproducible"; \
	else \
		echo "❌ Non-reproducible generated files:"; diff -ru $$dir1 $$dir2 | sed -n '1,200p'; exit 1; \
	fi; \
	rm -rf $$dir1 $$dir2

proto-clean:
	@echo "🧹 Cleaning generated proto files..."
	@find $(X_ROOT) -type f \( -name "*.pb.go" -o -name "*.pb.gw.go" -o -name "*swagger.json" \) -delete || true
	@echo "✅ Proto artifacts cleaned"

# ====================================================================================
# Go build/test/lint
# ====================================================================================

.PHONY: build run test fmt vet lint tidy clean ci

build: proto-gen
	@echo "⚙️  Building..."
	@mkdir -p $(BIN_DIR)
	@$(GO) build -o $(SERVER_BIN) $(SERVER_PKG)
	@echo "✅ Build complete: $(SERVER_BIN)"

run: build
	@echo "🚀 Starting server..."
	@$(SERVER_BIN)

test:
	@echo "🧪 Running tests..."
	@$(GO) test ./... -race -coverprofile=coverage.out -covermode=atomic
	@echo "✅ Tests passed"

fmt:
	@$(GO) fmt ./...

vet:
	@$(GO) vet ./...

lint:
	@command -v golangci-lint >/dev/null && golangci-lint run ./... || (echo "golangci-lint not found; running 'go vet' instead" && $(GO) vet ./...)

tidy:
	@$(GO) mod tidy
	@$(GO) mod download

clean: proto-clean
	@echo "🧹 Cleaning binaries..."
	@rm -rf $(BIN_DIR)
	@echo "✅ Clean done."

ci: fmt lint test proto-verify
	@echo "✅ CI checks completed"
