#!/bin/bash

# Build script for Linux/macOS

set -e

BINARY_NAME="dock-log"
VERSION="${VERSION:-1.0.0}"
BUILD_TIME=$(date +'%Y-%m-%d %H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

LDFLAGS="-ldflags \"-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}\""

echo "Building ${BINARY_NAME}..."
echo "Version: ${VERSION}"
echo "Build Time: ${BUILD_TIME}"
echo "Git Commit: ${GIT_COMMIT}"
echo ""

# Create bin directory if it doesn't exist
mkdir -p bin

# Build for Linux
echo "Building for Linux (amd64)..."
GOOS=linux GOARCH=amd64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-linux-amd64 .

echo "Building for Linux (arm64)..."
GOOS=linux GOARCH=arm64 go build ${LDFLAGS} -o bin/${BINARY_NAME}-linux-arm64 .

# Build for current platform
echo "Building for current platform..."
go build ${LDFLAGS} -o bin/${BINARY_NAME} .

echo ""
echo "Build complete! Binaries are in the bin/ directory:"
ls -lh bin/
