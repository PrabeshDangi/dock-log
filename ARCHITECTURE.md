# Clean Architecture Overview

This project follows Clean Architecture principles, separating concerns into distinct layers with clear boundaries and dependency rules.

## Architecture Layers

### 1. Domain Layer (`domain/`)

The innermost layer containing business entities and repository interfaces.

**Files:**

- `entity.go` - Core domain entities (Container, Image, Volume)
- `repository.go` - Repository interfaces defining contracts for data access

**Characteristics:**

- No external dependencies (except standard library)
- Pure business logic and entities
- Interfaces define contracts that outer layers must implement

### 2. Application Layer (`application/`)

Contains use cases and business logic that orchestrate domain entities.

**Files:**

- `container_service.go` - Container business logic (stop, pause, restart, etc.)
- `image_service.go` - Image business logic
- `volume_service.go` - Volume business logic

**Characteristics:**

- Depends only on domain layer
- Implements business rules and validations
- Uses repository interfaces, not concrete implementations

### 3. Infrastructure Layer (`infrastructure/`)

Implements repository interfaces using external systems (Docker API).

**Files:**

- `docker_repository.go` - Docker API implementations:
  - `DockerContainerRepository` - Implements `domain.ContainerRepository`
  - `DockerImageRepository` - Implements `domain.ImageRepository`
  - `DockerVolumeRepository` - Implements `domain.VolumeRepository`

**Characteristics:**

- Depends on domain and application layers
- Handles external API communication
- Contains all Docker SDK-specific code

### 4. Presentation Layer (`presentation/`)

User interface and interaction logic.

**Files:**

- `app.go` - Main presentation orchestrator
- `models.go` - UI models (Bubble Tea models for terminal UI)

**Characteristics:**

- Depends on application layer
- Handles user input/output
- Formats data for display

### 5. Main Entry Point (`main.go`)

Wires all layers together using dependency injection.

**Responsibilities:**

- Initialize external dependencies (Docker client)
- Create repository implementations
- Create service instances
- Create and run the presentation layer

## Dependency Flow

```
main.go
  ↓
presentation/ (depends on)
  ↓
application/ (depends on)
  ↓
domain/ (no dependencies)
  ↑
infrastructure/ (implements domain interfaces)
```

## Benefits of This Architecture

1. **Testability**: Each layer can be tested independently with mocks
2. **Maintainability**: Clear separation of concerns makes code easier to understand and modify
3. **Flexibility**: Easy to swap implementations (e.g., use a different Docker client or add a REST API)
4. **Scalability**: Easy to add new features without affecting existing code
5. **Independence**: Business logic is independent of frameworks and external libraries

## Dependency Rule

**Dependencies point inward**: Outer layers can depend on inner layers, but inner layers never depend on outer layers.

- Domain layer: No dependencies
- Application layer: Depends only on domain
- Infrastructure layer: Depends on domain (implements interfaces)
- Presentation layer: Depends on application and domain

## Example Flow

When stopping a container:

1. **Presentation** (`presentation/app.go`): User selects "Stop" action
2. **Application** (`application/container_service.go`):
   - Validates container state
   - Calls repository to stop container
3. **Infrastructure** (`infrastructure/docker_repository.go`):
   - Makes Docker API call to stop container
4. **Response flows back**: Infrastructure → Application → Presentation

## Testing Strategy

With this architecture, you can easily:

- **Unit test services**: Mock the repository interfaces
- **Unit test repositories**: Use Docker API mocks or test containers
- **Integration test**: Test entire flow from presentation to Docker

Example service test:

```go
// Mock repository
mockRepo := &MockContainerRepository{}
service := application.NewContainerService(mockRepo)
// Test service logic without Docker
```

## Adding New Features

To add a new feature (e.g., container stats):

1. **Domain**: Add `GetStats()` to `ContainerRepository` interface
2. **Application**: Add `GetContainerStats()` to `ContainerService`
3. **Infrastructure**: Implement `GetStats()` in `DockerContainerRepository`
4. **Presentation**: Add UI to display stats in `app.go`

This keeps changes isolated and maintainable.
