# Dock-Log - Docker CLI Manager

An interactive command-line tool for managing Docker containers, images, and volumes. Built with Go for cross-platform support (Linux and Windows).

## Features

- **Interactive Menu System**: Easy-to-use terminal UI with keyboard navigation
- **Container Management**:
- List all containers (running and stopped)
- View container logs
- Stop, pause, unpause, and restart containers
- Delete containers (with confirmation warning)
- **Image Management**: View all Docker images with details
- **Volume Management**: List all Docker volumes
- **Beautiful UI**: Modern terminal interface using Bubble Tea
- **Safety First**: Confirmation dialogs for destructive operations
- **Cross-Platform**: Works on both Linux and Windows

## Prerequisites

- **Docker**: Make sure Docker is installed and running on your system
- **Go**: Version 1.21 or higher (for building from source)

### Docker Setup

- **Linux**: Install Docker using your distribution's package manager
- **Windows**: Install [Docker Desktop for Windows](https://www.docker.com/products/docker-desktop)

## Installation

### Option 1: Quick Install (Recommended)

#### Linux / macOS

```bash
curl -fsSL https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash
```

Or using wget:

```bash
wget -qO- https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.sh | bash
```

#### Windows (PowerShell)

```powershell
irm https://raw.githubusercontent.com/PrabeshDangi/dock-log/main/install.ps1 | iex
```

**Note**: Replace `PrabeshDangi` with your GitHub username.

### Option 2: Download Pre-built Binaries

Download the appropriate binary for your platform from the [Releases](https://github.com/PrabeshDangi/dock-log/releases) page:

- `dock-log-linux-amd64` - Linux 64-bit
- `dock-log-linux-arm64` - Linux ARM64
- `dock-log-darwin-amd64` - macOS (Intel)
- `dock-log-darwin-arm64` - macOS (Apple Silicon)
- `dock-log-windows-amd64.exe` - Windows 64-bit

See [INSTALL.md](INSTALL.md) for detailed installation instructions.

### Option 3: Install via Go

```bash
go install github.com/PrabeshDangi/dock-log@latest
```

### Option 4: Build from Source

#### Linux/macOS:

```bash
# Clone the repository
git clone https://github.com/PrabeshDangi/dock-log.git
cd dock-log

# Download dependencies
go mod download

# Build for Linux
make build-linux

# Or build for all platforms
make build-all

# Install to your system (optional)
make install
```

#### Windows (PowerShell):

```powershell
# Clone the repository
git clone https://github.com/PrabeshDangi/dock-log.git
cd dock-log

# Download dependencies
go mod download

# Build for Windows
.\build.ps1

# Or manually build
go build -o bin/dock-log.exe .
```

## Usage

Simply run the binary:

```bash
dock-log
```

### Navigation

- **↑/↓ or k/j**: Navigate up/down in lists
- **Enter or Space**: Select an item
- **q or ESC**: Go back or quit
- **Ctrl+C**: Exit the application

### Main Menu

1. **Containers** - Manage Docker containers
2. **Images** - View Docker images
3. **Volumes** - View Docker volumes
4. **Exit** - Quit the application

### Container Operations

When you select a container, you'll see the following options:

- **View Logs** - Display the last 100 lines of container logs
- **Stop** - Stop a running container
- **Pause** - Pause a running container
- **Unpause** - Resume a paused container
- **Restart** - Restart a container
- **Delete** - Remove a container (requires confirmation)
- **Back** - Return to container list

## Examples

### Viewing Container Logs

1. Run `dock-log`
2. Select "Containers"
3. Choose a container
4. Select "View Logs"
5. Press Enter to return

### Stopping a Container

1. Run `dock-log`
2. Select "Containers"
3. Choose a running container
4. Select "Stop"
5. Container will be stopped and you'll return to the list

### Deleting a Container

1. Run `dock-log`
2. Select "Containers"
3. Choose a container
4. Select "Delete"
5. Confirm the deletion (y/n)
6. Container will be removed

## Project Structure

This project follows **Clean Architecture** principles with clear separation of concerns:

```
dock-log/
├── main.go                    # Application entry point & dependency injection
├── domain/                    # Domain layer (entities & interfaces)
│   ├── entity.go             # Core domain entities
│   └── repository.go         # Repository interfaces
├── application/               # Application layer (business logic)
│   ├── container_service.go  # Container business logic
│   ├── image_service.go      # Image business logic
│   └── volume_service.go     # Volume business logic
├── infrastructure/            # Infrastructure layer (external APIs)
│   └── docker_repository.go  # Docker API implementations
├── presentation/              # Presentation layer (UI)
│   ├── app.go                # Main presentation orchestrator
│   └── models.go             # Terminal UI models (Bubble Tea)
├── go.mod                    # Go module definition
├── Makefile                  # Build automation (Linux/macOS)
├── build.sh                  # Linux build script
├── build.ps1                 # Windows build script
├── ARCHITECTURE.md           # Architecture documentation
└── README.md                 # This file
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed architecture documentation.

## Development

### Hot Reload (Recommended for Development)

For automatic rebuild and restart on code changes:

```bash
# Install Air (if not already installed)
make install-air
# or manually:
go install github.com/air-verse/air@latest

# Start development server with hot reload
make dev
# or directly:
air
```

The application will automatically rebuild and restart whenever you save changes to `.go` files.

### Building

```bash
# Download dependencies
go mod download

# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Clean build artifacts
make clean
```

### Dependencies

- [Docker SDK for Go](https://github.com/docker/docker) - Docker API client
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Terminal styling

### Development Tools

- **Hot Reload**: Uses [Air](https://github.com/air-verse/air) for automatic rebuild on code changes
- **Testing**: Run `make test` to execute unit tests
- **Linting**: Recommended to use `golangci-lint` or `gofmt` before committing

## Troubleshooting

### "Cannot connect to Docker daemon"

**Linux:**

- Make sure Docker daemon is running: `sudo systemctl status docker`
- Start Docker if needed: `sudo systemctl start docker`
- Ensure your user is in the docker group: `sudo usermod -aG docker $USER` (requires logout/login)

**Windows:**

- Make sure Docker Desktop is running
- Check Docker Desktop settings to ensure the daemon is accessible

### Permission Denied (Linux)

If you get permission errors:

```bash
# Add your user to the docker group
sudo usermod -aG docker $USER

# Log out and log back in for changes to take effect
```

### Build Errors

If you encounter build errors:

```bash
# Update dependencies
go mod tidy
go mod download

# Clear Go module cache (if needed)
go clean -modcache
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - feel free to use this project for your needs.

## Acknowledgments

- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the beautiful terminal UI
- Uses the official [Docker SDK for Go](https://github.com/docker/docker)
- Hot reload powered by [Air](https://github.com/air-verse/air)

---

**Note**: This tool requires Docker to be installed and running on your system. It communicates with the Docker daemon using the Docker API.
