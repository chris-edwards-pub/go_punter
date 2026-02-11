.PHONY: all build test clean install release help

# Binary name
BINARY=punter
VERSION=$(shell grep 'const version' main.go | cut -d'"' -f2)

# Build variables
GOBASE=$(shell pwd)
GOBIN=$(GOBASE)/bin
LDFLAGS=-ldflags="-s -w"

# Default target
all: test build

## help: Display this help message
help:
	@echo "Punter - Commodore Punter Protocol File Transfer"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^##' Makefile | sed 's/## /  /'

## build: Build the binary
build:
	@echo "Building $(BINARY) v$(VERSION)..."
	@go build $(LDFLAGS) -o $(BINARY) .
	@echo "Build complete: ./$(BINARY)"

## test: Run all tests
test:
	@echo "Running tests..."
	@TMPDIR=/tmp go test ./... -v

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@TMPDIR=/tmp go test ./... -cover -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## test-race: Run tests with race detector
test-race:
	@echo "Running tests with race detector..."
	@TMPDIR=/tmp go test ./... -race

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY)
	@rm -f $(BINARY)-*
	@rm -f coverage.out coverage.html
	@rm -f *.log
	@echo "Clean complete"

## fmt: Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

## vet: Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

## lint: Run staticcheck (requires staticcheck to be installed)
lint:
	@if command -v staticcheck >/dev/null 2>&1; then \
		echo "Running staticcheck..."; \
		staticcheck ./...; \
	else \
		echo "staticcheck not installed. Install with: go install honnef.co/go/tools/cmd/staticcheck@latest"; \
	fi

## install: Install binary to GOPATH/bin
install: build
	@echo "Installing to $(GOPATH)/bin/$(BINARY)..."
	@cp $(BINARY) $(GOPATH)/bin/
	@echo "Install complete"

## release: Build release binaries for all platforms
release: clean test
	@echo "Building release binaries for v$(VERSION)..."
	@mkdir -p release

	@echo "Building for Linux amd64..."
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o release/$(BINARY)-linux-amd64-v$(VERSION) .

	@echo "Building for Linux arm64..."
	@GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o release/$(BINARY)-linux-arm64-v$(VERSION) .

	@echo "Building for Linux 386..."
	@GOOS=linux GOARCH=386 go build $(LDFLAGS) -o release/$(BINARY)-linux-386-v$(VERSION) .

	@echo "Building for Linux armv7..."
	@GOOS=linux GOARCH=arm GOARM=7 go build $(LDFLAGS) -o release/$(BINARY)-linux-armv7-v$(VERSION) .

	@echo ""
	@echo "Release binaries created in ./release/"
	@ls -lh release/

## release-checksums: Generate SHA256 checksums for release binaries
release-checksums:
	@echo "Generating checksums..."
	@cd release && sha256sum * > SHA256SUMS
	@echo "Checksums saved to release/SHA256SUMS"

## check: Run all checks (fmt, vet, test)
check: fmt vet test
	@echo "All checks passed"

## docker-build: Build in Docker container (for clean environment)
docker-build:
	@echo "Building in Docker..."
	@docker run --rm -v "$(GOBASE)":/usr/src/punter -w /usr/src/punter golang:1.21 make build

## run-upload: Run upload example
run-upload: build
	@echo "Running upload example (requires C64 to send file)..."
	@./$(BINARY) upload /tmp -verbose

## run-download: Run download example (requires test file)
run-download: build
	@if [ ! -f test.prg ]; then \
		echo "Creating test file..."; \
		echo "TEST DATA" > test.prg; \
	fi
	@echo "Running download example (requires C64 to receive)..."
	@./$(BINARY) download test.prg -verbose

## version: Show version
version:
	@echo "$(BINARY) version $(VERSION)"

# Development targets
.PHONY: dev
dev: fmt vet test build

.PHONY: watch
## watch: Watch for changes and rebuild (requires entr: apt-get install entr)
watch:
	@if command -v entr >/dev/null 2>&1; then \
		find . -name '*.go' | entr -c make dev; \
	else \
		echo "entr not installed. Install with: apt-get install entr"; \
	fi
