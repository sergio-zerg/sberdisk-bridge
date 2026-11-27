GO       ?= go
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -ldflags "-s -w -X main.Version=$(VERSION)"

.PHONY: all build test cover lint fmt audit tidy clean help

all: lint test build ## lint, test and build

build: ## build all binaries into bin/
	$(GO) build $(LDFLAGS) -o bin/ ./cmd/...

test: ## run tests with the race detector
	$(GO) test -race -shuffle=on ./...

cover: ## run tests and open the coverage report
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

lint: ## run golangci-lint
	golangci-lint run ./...

fmt: ## format code
	golangci-lint fmt ./...

audit: ## check dependencies for known vulnerabilities
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

tidy: ## tidy go.mod
	$(GO) mod tidy

clean: ## remove build artifacts
	rm -rf bin/ coverage.out coverage.html

help: ## show this help
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  %-8s %s\n", $$1, $$2}'
