# keybox (WIP)

Lightweight, fast, headless agent to manage secrets for your apps on the same host. Stores secrets in Linux kernel keyrings via [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl). Provides a daemon (`keyboxd`), CLI (`keybox`), and Go client library.

## Install

**Binary** (daemon + CLI): download from [Releases](https://github.com/arkhemlol/keybox/releases).

**Client library**:
```sh
go get github.com/arkhemlol/keybox/client@latest
```

- Formal model: [spec/spec.tla](./spec/spec.tla) (config: [spec/spec.cfg](./spec/spec.cfg))
- Specification: [spec/SPEC.md](./spec/SPEC.md)

## Usage

### Client library

_TODO_

### CLI

_TODO_

## Development

### Prerequisites

```sh
# Go 1.24+
# golangci-lint v2
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
# govulncheck
go install golang.org/x/vuln/cmd/govulncheck@latest
# benchstat
go install golang.org/x/perf/cmd/benchstat@latest
# Java 11+ (for TLA+ model checker)
sudo apt install default-jdk
# upx (binary compression)
wget -qO- https://github.com/upx/upx/releases/download/v5.1.1/upx-5.1.1-amd64_linux.tar.xz | tar xJ
sudo cp upx-5.1.1-amd64_linux/upx /usr/local/bin/
# goreleaser
wget -qO- https://github.com/goreleaser/mcp/releases/download/v0.3.4/goreleaser-mcp_0.3.4_amd64.deb && sudo apt-get install ./goreleaser-mcp_0.3.4_amd64.deb
```

### Make targets

| Target | Description |
|---|---|
| `make lint` | Format, vet, golangci-lint, govulncheck |
| `make test` | Unit tests with coverage |
| `make bench` | Benchmarks with benchstat comparison |
| `make fuzz` | Fuzz tests (`PKG=./path/to/pkg`) |
| `make build` | Static Linux binary + UPX compression |
| `make docker` | Build Docker image |
| `make tlc` | Run TLC model checker (auto-downloads tla2tools.jar) |
| `make clean` | Remove build artifacts |
