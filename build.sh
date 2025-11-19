#!/bin/bash

BINARY_NAME="task"
VERSION="1.0.0"

echo "Building $BINARY_NAME v$VERSION..."

echo "Building for macOS (amd64)..."
GOOS=darwin GOARCH=amd64 go build -o dist/${BINARY_NAME}-darwin-amd64 ./cmd/task

echo "Build complete! Binary is in ./dist/"
