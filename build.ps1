# Build script for Windows PowerShell

param(
    [string]$Version = "1.0.0"
)

$ErrorActionPreference = "Stop"

$BINARY_NAME = "dock-log"
$BUILD_TIME = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
$GIT_COMMIT = try {
    git rev-parse --short HEAD 2>$null
} catch {
    "unknown"
}

$LDFLAGS = "-ldflags `"-X main.Version=$Version -X main.BuildTime=$BUILD_TIME -X main.GitCommit=$GIT_COMMIT`""

Write-Host "Building $BINARY_NAME..." -ForegroundColor Cyan
Write-Host "Version: $Version"
Write-Host "Build Time: $BUILD_TIME"
Write-Host "Git Commit: $GIT_COMMIT"
Write-Host ""

# Create bin directory if it doesn't exist
if (-not (Test-Path "bin")) {
    New-Item -ItemType Directory -Path "bin" | Out-Null
}

# Build for Windows
Write-Host "Building for Windows (amd64)..." -ForegroundColor Green
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build $LDFLAGS -o "bin/$BINARY_NAME-windows-amd64.exe" .

# Build for Linux (amd64)
Write-Host "Building for Linux (amd64)..." -ForegroundColor Green
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build $LDFLAGS -o "bin/$BINARY_NAME-linux-amd64" .

# Build for current platform (Windows)
Write-Host "Building for current platform (Windows)..." -ForegroundColor Green
Remove-Item Env:\GOOS -ErrorAction SilentlyContinue
Remove-Item Env:\GOARCH -ErrorAction SilentlyContinue
go build $LDFLAGS -o "bin/$BINARY_NAME.exe" .

Write-Host ""
Write-Host "Build complete! Binaries are in the bin/ directory:" -ForegroundColor Green
Get-ChildItem bin/ | Format-Table Name, Length, LastWriteTime
