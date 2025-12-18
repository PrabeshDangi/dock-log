# Installation Guide

Installation instructions for `dock-log` on different platforms.

## Prerequisites

- Docker must be installed and running on your system
- Go 1.24+ (only if building from source)

## Quick Install

### Linux / macOS

```bash
# Install using the installation script
curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash

# Or using wget
wget -qO- https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash

# Or manually download and install
VERSION="1.0.0"  # Replace with desired version
PLATFORM="linux-amd64"  # or "darwin-amd64", "linux-arm64", "darwin-arm64"
curl -fsSL -o dock-log https://github.com/PrabeshDangi/dock-log/releases/download/v${VERSION}/dock-log-${PLATFORM}
chmod +x dock-log
sudo mv dock-log /usr/local/bin/
```

### Windows (PowerShell)

```powershell
# Install using the installation script
irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex

# Or manually download and install
# 1. Download from: https://github.com/PrabeshDangi/dock-log/releases
# 2. Extract the .exe file
# 3. Add the directory to your PATH environment variable
```

## Manual Installation

### 1. Download Binary

Download the appropriate binary for your platform from the [Releases](https://github.com/PrabeshDangi/dock-log/releases) page:

- `dock-log-linux-amd64` - Linux (64-bit)
- `dock-log-linux-arm64` - Linux (ARM64)
- `dock-log-darwin-amd64` - macOS (Intel)
- `dock-log-darwin-arm64` - macOS (Apple Silicon)
- `dock-log-windows-amd64.exe` - Windows (64-bit)

### 2. Install Binary

#### Linux / macOS

```bash
# Move to a directory in your PATH
sudo mv dock-log-linux-amd64 /usr/local/bin/dock-log
sudo chmod +x /usr/local/bin/dock-log

# Or install to user directory (no sudo required)
mkdir -p ~/.local/bin
mv dock-log-linux-amd64 ~/.local/bin/dock-log
chmod +x ~/.local/bin/dock-log

# Add ~/.local/bin to PATH (add to ~/.bashrc, ~/.zshrc, or ~/.profile)
export PATH="$PATH:$HOME/.local/bin"
```

#### Windows

1. Extract the `.exe` file to a directory (e.g., `C:\Users\YourName\bin`)
2. Add the directory to your PATH:
   - Open "Environment Variables" in System Properties
   - Edit the "Path" variable in User variables
   - Add the directory containing `dock-log.exe`
   - Restart your terminal

### 3. Verify Installation

```bash
# Linux / macOS
dock-log --version

# Windows
dock-log.exe --version
```

## Build from Source

If you prefer to build from source:

```bash
# Clone the repository
git clone https://github.com/PrabeshDangi/dock-log.git
cd dock-log

# Build
make build
# or
go build -o bin/dock-log .

# Install
make install
# or
go install .
```

## Troubleshooting

### Docker Not Found

If you get an error about Docker not being found:

1. Make sure Docker is installed on your system
2. Verify Docker is running: `docker ps`
3. Ensure Docker is in your PATH

### Permission Denied (Linux/macOS)

If you get a "permission denied" error:

```bash
chmod +x dock-log
```

### Binary Not Found (Windows)

If Windows cannot find the binary:

1. Verify the directory is in your PATH: `$env:Path`
2. Restart your terminal/PowerShell
3. Try using the full path: `C:\path\to\dock-log.exe`

### PATH Not Updated

If the command is not found after installation:

**Linux/macOS:**

```bash
# Reload your shell configuration
source ~/.bashrc  # or ~/.zshrc or ~/.profile
```

**Windows:**

- Close and reopen your terminal/PowerShell
- Or run: `refreshenv` (if using Chocolatey)

## Uninstall

### Linux / macOS

```bash
# If installed to /usr/local/bin
sudo rm /usr/local/bin/dock-log

# If installed to ~/.local/bin
rm ~/.local/bin/dock-log

# Remove config directory (optional)
rm -rf ~/.config/dock-log
```

### Windows

1. Delete the binary: Remove `dock-log.exe` from the installation directory
2. Remove from PATH: Edit Environment Variables and remove the directory
3. Remove config (optional): Delete `%APPDATA%\dock-log\` directory
