.PHONY: build build-linux build-windows build-all clean install test

BINARY_NAME=dock-log
VERSION?=1.0.0
BUILD_TIME=$(shell date +%Y-%m-%d\ %H:%M:%S)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}"

build:
	@echo "Building for current platform..."
	@go build ${LDFLAGS} -o bin/$(BINARY_NAME) .

build-linux:
	@echo "Building for Linux..."
	@GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -o bin/$(BINARY_NAME)-linux-amd64 .
	@GOOS=linux GOARCH=arm64 go build ${LDFLAGS} -o bin/$(BINARY_NAME)-linux-arm64 .

build-windows:
	@echo "Building for Windows..."
	@GOOS=windows GOARCH=amd64 go build ${LDFLAGS} -o bin/$(BINARY_NAME)-windows-amd64.exe .

build-all: build-linux build-windows
	@echo "Building for all platforms..."
	@$(MAKE) build-linux
	@$(MAKE) build-windows

install:
	@echo "Installing $(BINARY_NAME)..."
	@go install ${LDFLAGS} .
	@echo "Installed to $(GOPATH)/bin/$(BINARY_NAME)"

clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete"

test:
	@echo "Running tests..."
	@go test -v ./...

deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies updated"

dev:
	@echo "Starting development server with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Installing air..."; \
		go install github.com/air-verse/air@latest; \
		air; \
	fi

install-air:
	@echo "Installing Air for hot reload..."
	@go install github.com/air-verse/air@latest
	@echo "Air installed successfully! Run 'make dev' to start development server."
