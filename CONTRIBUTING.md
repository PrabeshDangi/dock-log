# Contributing to Dock-Log

Thank you for your interest in contributing to Dock-Log! This document provides guidelines and instructions for contributing.

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/PrabeshDangi/dock-log.git
   cd dock-log
   ```
3. Create a new branch for your changes:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development Setup

### Prerequisites

- Go 1.24 or higher
- Docker (for testing)
- Make (optional, for using Makefile commands)

### Setup

1. Install dependencies:

   ```bash
   go mod download
   ```

2. For development with hot reload:
   ```bash
   make install-air
   make dev
   ```

### Running Tests

```bash
make test
```

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all
```

## Code Style

- Follow Go conventions and use `gofmt`
- Run `go vet` before committing
- Keep functions small and focused
- Add comments for exported functions and types
- Follow the existing code structure and patterns

## Architecture

This project follows Clean Architecture principles. Please read [ARCHITECTURE.md](ARCHITECTURE.md) to understand the project structure before making changes.

### Key Principles

- **Domain Layer**: Pure business logic, no external dependencies
- **Application Layer**: Business use cases, depends only on domain
- **Infrastructure Layer**: External API implementations
- **Presentation Layer**: UI and user interaction

## Making Changes

1. Make your changes in the appropriate layer
2. Update tests if needed
3. Test your changes thoroughly
4. Update documentation if you're adding new features

## Commit Messages

Use clear, descriptive commit messages:

- Use present tense ("Add feature" not "Added feature")
- First line should be a summary (50 chars or less)
- Add detailed explanation in body if needed

Example:

```
Add image deletion functionality

Implement image deletion in the application layer and add
corresponding repository method. Includes confirmation dialog
in the presentation layer.
```

## Pull Requests

1. Ensure all tests pass
2. Update documentation if needed
3. Write a clear PR description explaining:
   - What changes were made
   - Why they were made
   - How to test them
4. Reference any related issues

## Reporting Bugs

When reporting bugs, please include:

- Description of the issue
- Steps to reproduce
- Expected behavior
- Actual behavior
- System information (OS, Docker version, etc.)
- Error messages (if any)

## Feature Requests

Feature requests are welcome! Please open an issue with:

- Clear description of the feature
- Use case/justification
- Proposed implementation (if you have ideas)

## Questions?

Feel free to open an issue for any questions or discussions.

Thank you for contributing! 🎉
