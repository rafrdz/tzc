# Variables
BINARY_NAME=tzc
VERSION=$(shell git describe --tags --always --dirty)
COMMIT=$(shell git rev-parse --short HEAD)
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%S%z)

# Go build flags
LDFLAGS=-ldflags "-X github.com/rafrdz/tzc/internal/cmd.Version=$(COMMIT)"

.PHONY: run build build-release clean version

# Run the application in development mode
run:
	go run ./cmd/tzc/main.go

# Build the binary with version info
build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/tzc

# Build for multiple platforms
build-release:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/tzc
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/tzc
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/tzc
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd/tzc

# Clean build artifacts
clean:
	rm -rf bin/

# Show current version that would be used
version:
	@echo "Commit: $(COMMIT)"
	@echo "Version: $(VERSION)"
