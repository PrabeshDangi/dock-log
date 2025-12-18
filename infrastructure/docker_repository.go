package infrastructure

import (
	"context"
	"fmt"
	"io"

	"dock-log/domain"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
)

type DockerContainerRepository struct {
	client *client.Client
}

func NewDockerContainerRepository(cli *client.Client) *DockerContainerRepository {
	return &DockerContainerRepository{client: cli}
}

func (r *DockerContainerRepository) List(ctx context.Context, all bool) ([]domain.Container, error) {
	containers, err := r.client.ContainerList(ctx, container.ListOptions{All: all})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	result := make([]domain.Container, len(containers))
	for i, c := range containers {
		name := c.Names[0]
		if len(name) > 0 && name[0] == '/' {
			name = name[1:]
		}

		// Use full container ID for domain entity, presentation layer will format it
		containerID := c.ID
		if len(containerID) > 12 {
			containerID = containerID[:12]
		}

		result[i] = domain.Container{
			ID:      containerID,
			Name:    name,
			Image:   c.Image,
			Status:  c.Status,
			State:   c.State,
			Created: c.Created,
		}
	}

	return result, nil
}

func (r *DockerContainerRepository) GetByID(ctx context.Context, id string) (*domain.Container, error) {
	info, err := r.client.ContainerInspect(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect container: %w", err)
	}

	name := info.Name
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}

	containerID := id
	if len(containerID) > 12 {
		containerID = containerID[:12]
	}

	// Created timestamp - for GetByID we'll use 0 as it's not critical
	// The Created field from ContainerJSON is a string in newer API versions
	// For detailed info, use List() which provides int64 timestamp
	created := int64(0)

	return &domain.Container{
		ID:      containerID,
		Name:    name,
		Image:   info.Config.Image,
		Status:  info.State.Status,
		State:   info.State.Status,
		Created: created,
	}, nil
}

func (r *DockerContainerRepository) Stop(ctx context.Context, id string) error {
	timeout := 30
	return r.client.ContainerStop(ctx, id, container.StopOptions{Timeout: &timeout})
}

func (r *DockerContainerRepository) Start(ctx context.Context, id string) error {
	return r.client.ContainerStart(ctx, id, container.StartOptions{})
}

func (r *DockerContainerRepository) Pause(ctx context.Context, id string) error {
	return r.client.ContainerPause(ctx, id)
}

func (r *DockerContainerRepository) Unpause(ctx context.Context, id string) error {
	return r.client.ContainerUnpause(ctx, id)
}

func (r *DockerContainerRepository) Restart(ctx context.Context, id string) error {
	timeout := 30
	return r.client.ContainerRestart(ctx, id, container.StopOptions{Timeout: &timeout})
}

func (r *DockerContainerRepository) Remove(ctx context.Context, id string, force bool) error {
	return r.client.ContainerRemove(ctx, id, container.RemoveOptions{
		Force:         force,
		RemoveVolumes: false,
	})
}

func (r *DockerContainerRepository) GetLogs(ctx context.Context, id string, tail string) ([]byte, error) {
	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
		Follow:     false,
		Timestamps: true,
	}

	logs, err := r.client.ContainerLogs(ctx, id, options)
	if err != nil {
		return nil, fmt.Errorf("failed to get logs: %w", err)
	}
	defer logs.Close()

	data, err := io.ReadAll(logs)
	if err != nil {
		return nil, fmt.Errorf("failed to read logs: %w", err)
	}

	return data, nil
}

func (r *DockerContainerRepository) GetState(ctx context.Context, id string) (string, error) {
	info, err := r.client.ContainerInspect(ctx, id)
	if err != nil {
		return "", fmt.Errorf("failed to inspect container: %w", err)
	}
	return info.State.Status, nil
}

func (r *DockerContainerRepository) GetUsedVolumes(ctx context.Context) (map[string]bool, error) {
	containers, err := r.client.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	usedVolumes := make(map[string]bool)
	for _, c := range containers {
		info, err := r.client.ContainerInspect(ctx, c.ID)
		if err != nil {
			// Skip containers we can't inspect
			continue
		}

		// Check named volumes in mounts
		for _, mount := range info.Mounts {
			if mount.Type == "volume" && mount.Name != "" {
				usedVolumes[mount.Name] = true
			}
		}
	}

	return usedVolumes, nil
}

type DockerImageRepository struct {
	client *client.Client
}

func NewDockerImageRepository(cli *client.Client) *DockerImageRepository {
	return &DockerImageRepository{client: cli}
}

func (r *DockerImageRepository) List(ctx context.Context) ([]domain.Image, error) {
	images, err := r.client.ImageList(ctx, types.ImageListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list images: %w", err)
	}

	result := make([]domain.Image, len(images))
	for i, img := range images {
		imageID := img.ID
		if len(imageID) > 12 {
			imageID = imageID[:12]
		}

		result[i] = domain.Image{
			ID:       imageID,
			RepoTags: img.RepoTags,
			Size:     img.Size,
			Created:  img.Created,
		}
	}

	return result, nil
}

type DockerVolumeRepository struct {
	client *client.Client
}

func NewDockerVolumeRepository(cli *client.Client) *DockerVolumeRepository {
	return &DockerVolumeRepository{client: cli}
}

func (r *DockerVolumeRepository) List(ctx context.Context) ([]domain.Volume, error) {
	volumeList, err := r.client.VolumeList(ctx, volume.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list volumes: %w", err)
	}

	result := make([]domain.Volume, len(volumeList.Volumes))
	for i, vol := range volumeList.Volumes {
		driver := vol.Driver
		if driver == "" {
			driver = "local"
		}

		result[i] = domain.Volume{
			Name:       vol.Name,
			Driver:     driver,
			Mountpoint: vol.Mountpoint,
			CreatedAt:  vol.CreatedAt,
		}
	}

	return result, nil
}
