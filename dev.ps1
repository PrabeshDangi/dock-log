# Development script with hot reload for Windows PowerShell

$ErrorActionPreference = "Stop"

Write-Host "Starting development server with hot reload..." -ForegroundColor Cyan
Write-Host ""

# Check if air is installed
$airPath = Get-Command air -ErrorAction SilentlyContinue

if (-not $airPath) {
    Write-Host "Air not found. Installing air..." -ForegroundColor Yellow
    go install github.com/air-verse/air@latest
    
    # Check if GOPATH/bin is in PATH
    $goBinPath = Join-Path $env:GOPATH "bin"
    if ($env:PATH -notlike "*$goBinPath*") {
        Write-Host "Warning: Go bin directory not in PATH. Adding temporarily..." -ForegroundColor Yellow
        $env:PATH += ";$goBinPath"
    }
}

# Start air
Write-Host "Starting Air..." -ForegroundColor Green
air
