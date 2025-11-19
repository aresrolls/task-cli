#!/bin/bash
set -e

BINARY_NAME="task"
INSTALL_DIR="/usr/local/bin"

echo "Installing $BINARY_NAME CLI..."

ARCH=$(uname -m)
PWD=$(pwd)
if [ "$ARCH" = "arm64" ]; then
BINARY="${PWD}/dist/${BINARY_NAME}-darwin-amd64"
else
echo "Unsupported architecture: $ARCH"
exit 1
fi

if [ ! -f "$BINARY" ]; then
echo "Error: Binary not found at $BINARY"
echo "Please run ./build.sh first"
exit 1
fi

if [ ! -w "$INSTALL_DIR" ]; then
echo "Installing to $INSTALL_DIR requires sudo privileges..."
sudo cp "$BINARY" "$INSTALL_DIR/$BINARY_NAME"
sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"
else
cp "$BINARY" "$INSTALL_DIR/$BINARY_NAME"
chmod +x "$INSTALL_DIR/$BINARY_NAME"
fi

echo "✓ Successfully installed $BINARY_NAME to $INSTALL_DIR"
echo ""
echo "You can now run: task --help"
echo ""
echo "Quick start:"
echo " task add "Your first task""
echo " task list"
echo " task do 1"
echo " task interactive"