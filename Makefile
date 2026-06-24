BINARY     := keybox
BUILD_DIR  := build
CMD_PKG    := ./cmd/keybox
TLA2TOOLS  ?= tools/tla2tools.jar
TLA_SPEC   := spec/spec.tla
TLA_CFG    := spec/spec.cfg

VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS    := -s -w \
              -X main.version=$(VERSION) \
              -X main.commit=$(COMMIT) \
              -X main.buildTime=$(BUILD_TIME)

# Override for fuzz (go test -fuzz only accepts a single package).
PKG ?= ./...

.DEFAULT_GOAL := help

.PHONY: help lint test bench fuzz build docker clean tlc tlc-download

help: ## Print this help
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  lint          Run formatters, vet, and linters"
	@echo "  test          Run all unit tests with coverage"
	@echo "  bench         Run benchmarks and compare with previous run (benchstat)"
	@echo "  fuzz          Run fuzz tests (PKG=./path/to/pkg to target a package)"
	@echo "  build         Build optimized, UPX-compressed, static Linux binary"
	@echo "  tlc           Run TLC model checker on spec/spec.tla (requires java 11+)"
	@echo "  tlc-download  Download tla2tools.jar to tools/"
	@echo "  docker        Build Docker image"
	@echo "  clean         Remove build artifacts"

lint:
	go fmt ./...
	go vet ./...
	go fix ./...
	golangci-lint run
	govulncheck -show verbose ./...

test:
	go test -cover -run ^Test -v ./...

bench:
	@mkdir -p benchmarks
	@[ -f benchmarks/new.txt ] && mv benchmarks/new.txt benchmarks/old.txt || true
	go test -bench=. -benchmem -count=10 ./... > benchmarks/new.txt
	@[ -f benchmarks/old.txt ] && benchstat benchmarks/old.txt benchmarks/new.txt || echo "First run recorded. Run again to compare."

fuzz:
	go test -fuzz=Fuzz -fuzztime=10s -v $(PKG)

build:
	CGO_ENABLED=0 GOOS=linux go build \
		-trimpath \
		-ldflags="$(LDFLAGS)" \
		-o $(BUILD_DIR)/$(BINARY) \
		$(CMD_PKG)
	upx --best --lzma $(BUILD_DIR)/$(BINARY)

docker: ## Build Docker image
	docker build \
		--build-arg VERSION="$(VERSION)" \
		--build-arg COMMIT="$(COMMIT)" \
		--build-arg BUILD_TIME="$(BUILD_TIME)" \
		-t keybox:$(VERSION) \
		-t keybox:latest \
		.

clean:
	rm -rf $(BUILD_DIR)

tlc-download: ## Download tla2tools.jar if missing
	@if [ ! -f "$(TLA2TOOLS)" ]; then \
		mkdir -p "$$(dirname "$(TLA2TOOLS)")"; \
		echo "Downloading tla2tools.jar ..."; \
		curl -sSfL -o "$(TLA2TOOLS)" \
			"https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar"; \
		echo "Saved to $(TLA2TOOLS)"; \
	else \
		echo "$(TLA2TOOLS) already exists"; \
	fi

tlc: tlc-download ## Run TLC model checker on spec/spec.tla
	java -XX:+UseParallelGC -cp "$(TLA2TOOLS)" tlc2.TLC \
		-config "$(TLA_CFG)" -workers auto -noGenerateSpecTE "$(TLA_SPEC)"
