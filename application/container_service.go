package application

import (
	"context"
	"fmt"

	"dock-log/domain"
)

// ContainerService handles container-related business logic
type ContainerService struct {
	repo domain.ContainerRepository
}

// NewContainerService creates a new container service
func NewContainerService(repo domain.ContainerRepository) *ContainerService {
	return &ContainerService{repo: repo}
}

func (s *ContainerService) ListContainers(ctx context.Context, all bool) ([]domain.Container, error) {
	return s.repo.List(ctx, all)
}

func (s *ContainerService) StopContainer(ctx context.Context, id string) error {
	state, err := s.repo.GetState(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get container state: %w", err)
	}
	if state != "running" {
		return fmt.Errorf("container is not running (current state: %s)", state)
	}
	return s.repo.Stop(ctx, id)
}

func (s *ContainerService) PauseContainer(ctx context.Context, id string) error {
	state, err := s.repo.GetState(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get container state: %w", err)
	}
	if state != "running" {
		return fmt.Errorf("container is not running (current state: %s)", state)
	}
	return s.repo.Pause(ctx, id)
}

func (s *ContainerService) UnpauseContainer(ctx context.Context, id string) error {
	state, err := s.repo.GetState(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get container state: %w", err)
	}
	if state != "paused" {
		return fmt.Errorf("container is not paused (current state: %s)", state)
	}
	return s.repo.Unpause(ctx, id)
}

func (s *ContainerService) RestartContainer(ctx context.Context, id string) error {
	return s.repo.Restart(ctx, id)
}

func (s *ContainerService) RemoveContainer(ctx context.Context, id string, force bool) error {
	state, err := s.repo.GetState(ctx, id)
	if err != nil {
		// If we can't get state, try to remove anyway if force is true
		if !force {
			return fmt.Errorf("failed to get container state: %w", err)
		}
	}
	// Force removal if container is running
	if state == "running" {
		force = true
	}
	return s.repo.Remove(ctx, id, force)
}

func (s *ContainerService) GetContainerLogs(ctx context.Context, id string, tail string) ([]byte, error) {
	return s.repo.GetLogs(ctx, id, tail)
}

func (s *ContainerService) GetContainerState(ctx context.Context, id string) (string, error) {
	return s.repo.GetState(ctx, id)
}

func (s *ContainerService) GetUsedVolumes(ctx context.Context) (map[string]bool, error) {
	return s.repo.GetUsedVolumes(ctx)
}