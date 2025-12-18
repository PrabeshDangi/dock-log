# Installation script for dock-log (Windows PowerShell)
# Usage: irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

# Colors for output
function Write-ColorOutput($ForegroundColor) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    if ($args) {
        Write-Output $args
    }
    $host.UI.RawUI.ForegroundColor = $fc
}

# Configuration
$REPO = "PrabeshDangi/dock-log"  # Update this with your GitHub username
$BINARY_NAME = "dock-log"
$INSTALL_DIR = Join-Path $env:LOCALAPPDATA "dock-log"
$BIN_PATH = Join-Path $INSTALL_DIR "$BINARY_NAME.exe"

# Get latest version from GitHub API
function Get-LatestVersion {
    try {
        $response = Invoke-RestMethod -Uri "https://api.github.com/repos/$REPO/releases/latest"
        return $response.tag_name -replace '^v', ''
    } catch {
        Write-ColorOutput Red "Error: Could not determine latest version"
        exit 1
    }
}

# Detect architecture
function Get-Architecture {
    $arch = (Get-WmiObject Win32_Processor).AddressWidth
    if ($arch -eq 64) {
        return "amd64"
    } else {
        Write-ColorOutput Red "Error: 32-bit architecture is not supported"
        exit 1
    }
}

# Check if Docker is installed
function Test-Docker {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        Write-ColorOutput Yellow "Warning: Docker is not installed or not in PATH."
        Write-ColorOutput Yellow "dock-log requires Docker to be installed and running."
        $response = Read-Host "Continue anyway? (y/N)"
        if ($response -ne "y" -and $response -ne "Y") {
            exit 1
        }
    }
}

# Add to PATH
function Add-ToPath {
    $currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($currentPath -notlike "*$INSTALL_DIR*") {
        Write-ColorOutput Yellow "Warning: $INSTALL_DIR is not in your PATH"
        Write-ColorOutput Yellow "Would you like to add it now? (y/N)"
        $response = Read-Host
        if ($response -eq "y" -or $response -eq "Y") {
            $newPath = "$currentPath;$INSTALL_DIR"
            [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
            Write-ColorOutput Green "Added to PATH. Please restart your terminal."
            $env:Path = "$env:Path;$INSTALL_DIR"
        }
    }
}

# Main installation
function Main {
    Write-ColorOutput Cyan "Installing $BINARY_NAME..."
    Write-Host ""

    # Detect architecture
    $ARCH = Get-Architecture
    $PLATFORM = "windows-$ARCH"
    Write-ColorOutput Green "Detected platform: $PLATFORM"

    # Get version
    $VERSION = if ($env:VERSION) { $env:VERSION } else { Get-LatestVersion }
    Write-ColorOutput Green "Installing version: $VERSION"
    Write-Host ""

    # Check Docker
    Test-Docker

    # Create install directory
    if (-not (Test-Path $INSTALL_DIR)) {
        New-Item -ItemType Directory -Path $INSTALL_DIR | Out-Null
    }

    # Download binary
    $DOWNLOAD_URL = "https://github.com/$REPO/releases/download/v$VERSION/${BINARY_NAME}-${PLATFORM}.exe"
    Write-ColorOutput Cyan "Downloading from: $DOWNLOAD_URL"

    try {
        Invoke-WebRequest -Uri $DOWNLOAD_URL -OutFile $BIN_PATH -UseBasicParsing
    } catch {
        Write-ColorOutput Red "Error: Failed to download binary"
        Write-ColorOutput Red $_.Exception.Message
        exit 1
    }

    # Add to PATH for current session (immediate use)
    $env:Path = "$env:Path;$INSTALL_DIR"
    
    # Add to persistent PATH (for future sessions)
    Add-ToPath

    # Verify installation
    if (Test-Path $BIN_PATH) {
        Write-Host ""
        Write-ColorOutput Green "✓ Installation complete!"
        Write-ColorOutput Green "Binary installed to: $BIN_PATH"
        Write-Host ""
        
        # Test if command is accessible in current session
        $commandExists = Get-Command $BINARY_NAME -ErrorAction SilentlyContinue
        if ($commandExists) {
            Write-ColorOutput Green "✓ Command '$BINARY_NAME' is available in current session"
            
            # Try to get version (may not be supported)
            try {
                $versionOutput = & $BINARY_NAME --version 2>$null
                if ($versionOutput -and $versionOutput -ne "") {
                    Write-ColorOutput Green "Version: $versionOutput"
                }
            } catch {
                # Ignore version check errors - binary may not support --version flag
            }
            
            Write-Host ""
            Write-ColorOutput Cyan "✓ Ready to use! Run '$BINARY_NAME' to start the application"
        } else {
            Write-ColorOutput Cyan "Run '$BINARY_NAME' to start the application"
            Write-Host ""
            Write-ColorOutput Yellow "Note: You may need to restart your terminal for the command to be available"
            Write-ColorOutput Yellow "Or run: `$env:Path = `"`$env:Path;$INSTALL_DIR`""
        }
    } else {
        Write-ColorOutput Red "Error: Installation failed"
        exit 1
    }
}

# Check if running as administrator (optional)
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "Note: Running without administrator privileges. Installation will be for current user only." -ForegroundColor Yellow
}

Main

