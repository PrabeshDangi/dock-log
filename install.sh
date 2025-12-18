#!/bin/bash

# Installation script for dock-log (Linux/macOS)
# Usage: curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash
# Or: wget -qO- https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REPO="PrabeshDangi/dock-log"  # Update this with your GitHub username
BINARY_NAME="dock-log"
INSTALL_DIR="${HOME}/.local/bin"
BIN_PATH="${INSTALL_DIR}/${BINARY_NAME}"

# Get latest version from GitHub API
get_latest_version() {
    curl -s "https://api.github.com/repos/${REPO}/releases/latest" | \
    grep '"tag_name":' | \
    sed -E 's/.*"([^"]+)".*/\1/' | \
    sed 's/^v//'
}

# Detect OS and architecture
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)
    
    case "$ARCH" in
        x86_64)
            ARCH="amd64"
            ;;
        aarch64|arm64)
            ARCH="arm64"
            ;;
        *)
            echo -e "${RED}Error: Unsupported architecture: $ARCH${NC}"
            exit 1
            ;;
    esac
    
    case "$OS" in
        linux)
            PLATFORM="linux"
            EXT=""
            ;;
        darwin)
            PLATFORM="darwin"
            EXT=""
            ;;
        *)
            echo -e "${RED}Error: Unsupported OS: $OS${NC}"
            exit 1
            ;;
    esac
    
    echo "${PLATFORM}-${ARCH}"
}

# Check if Docker is installed
check_docker() {
    if ! command -v docker &> /dev/null; then
        echo -e "${YELLOW}Warning: Docker is not installed or not in PATH.${NC}"
        echo -e "${YELLOW}dock-log requires Docker to be installed and running.${NC}"
        read -p "Continue anyway? (y/N) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    fi
}

# Main installation
main() {
    echo -e "${BLUE}Installing ${BINARY_NAME}...${NC}"
    echo ""
    
    # Detect platform
    PLATFORM=$(detect_platform)
    echo -e "${GREEN}Detected platform: ${PLATFORM}${NC}"
    
    # Get version
    VERSION=${VERSION:-$(get_latest_version)}
    if [ -z "$VERSION" ]; then
        echo -e "${RED}Error: Could not determine latest version${NC}"
        exit 1
    fi
    echo -e "${GREEN}Installing version: ${VERSION}${NC}"
    echo ""
    
    # Check Docker
    check_docker
    
    # Create install directory
    mkdir -p "$INSTALL_DIR"
    
    # Download binary
    DOWNLOAD_URL="https://github.com/${REPO}/releases/download/v${VERSION}/${BINARY_NAME}-${PLATFORM}${EXT}"
    echo -e "${BLUE}Downloading from: ${DOWNLOAD_URL}${NC}"
    
    if command -v curl &> /dev/null; then
        curl -fsSL -o "$BIN_PATH" "$DOWNLOAD_URL"
    elif command -v wget &> /dev/null; then
        wget -qO "$BIN_PATH" "$DOWNLOAD_URL"
    else
        echo -e "${RED}Error: curl or wget is required${NC}"
        exit 1
    fi
    
    # Make executable
    chmod +x "$BIN_PATH"
    
    # Add INSTALL_DIR to current session PATH for immediate use
    export PATH="${PATH}:${INSTALL_DIR}"
    
    # Check if INSTALL_DIR is in persistent PATH (shell config files)
    NEEDS_PATH_UPDATE=true
    if [[ ":$PATH:" == *":${INSTALL_DIR}:"* ]]; then
        # Check if it's already in shell config files
        for config_file in "${HOME}/.zshrc" "${HOME}/.bashrc" "${HOME}/.profile" "${HOME}/.bash_profile"; do
            if [ -f "$config_file" ] && grep -q "${INSTALL_DIR}" "$config_file" 2>/dev/null; then
                NEEDS_PATH_UPDATE=false
                break
            fi
        done
    fi
    
    if [ "$NEEDS_PATH_UPDATE" = true ]; then
        echo ""
        echo -e "${YELLOW}Note: Adding ${INSTALL_DIR} to PATH for current session...${NC}"
        SHELL_RC=""
        if [ -f "${HOME}/.zshrc" ]; then
            SHELL_RC="${HOME}/.zshrc"
        elif [ -f "${HOME}/.bashrc" ]; then
            SHELL_RC="${HOME}/.bashrc"
        elif [ -f "${HOME}/.profile" ]; then
            SHELL_RC="${HOME}/.profile"
        elif [ -f "${HOME}/.bash_profile" ]; then
            SHELL_RC="${HOME}/.bash_profile"
        fi
        
        if [ -n "$SHELL_RC" ]; then
            if ! grep -q "${INSTALL_DIR}" "$SHELL_RC" 2>/dev/null; then
                echo "" >> "$SHELL_RC"
                echo "# Added by dock-log installer" >> "$SHELL_RC"
                echo "export PATH=\"\${PATH}:${INSTALL_DIR}\"" >> "$SHELL_RC"
                echo -e "${GREEN}✓ Added to ${SHELL_RC} for future sessions${NC}"
            fi
        else
            echo -e "${YELLOW}Warning: Could not detect shell config file.${NC}"
            echo -e "${YELLOW}Please manually add the following to your shell config:${NC}"
            echo -e "${BLUE}export PATH=\"\${PATH}:${INSTALL_DIR}\"${NC}"
        fi
    fi
    
    # Verify installation and test command
    if [ -f "$BIN_PATH" ]; then
        # Test if command is accessible
        if command -v "$BINARY_NAME" &> /dev/null; then
            echo ""
            echo -e "${GREEN}✓ Installation complete!${NC}"
            echo -e "${GREEN}Binary installed to: ${BIN_PATH}${NC}"
            
            # Try to get version (may not be supported, so we don't fail on this)
            INSTALLED_VERSION=$("$BINARY_NAME" --version 2>/dev/null || echo "")
            if [ -n "$INSTALLED_VERSION" ] && [ "$INSTALLED_VERSION" != "" ]; then
                echo -e "${GREEN}Version: ${INSTALLED_VERSION}${NC}"
            fi
            
            echo ""
            echo -e "${BLUE}✓ Command '${BINARY_NAME}' is ready to use${NC}"
            echo -e "${BLUE}Run '${BINARY_NAME}' to start the application${NC}"
        else
            echo ""
            echo -e "${GREEN}✓ Binary installed to: ${BIN_PATH}${NC}"
            echo -e "${YELLOW}Note: Command may not be available until you restart your terminal${NC}"
            echo -e "${YELLOW}Or run: export PATH=\"\${PATH}:${INSTALL_DIR}\"${NC}"
        fi
    else
        echo -e "${RED}Error: Installation failed${NC}"
        exit 1
    fi
}

main "$@"

