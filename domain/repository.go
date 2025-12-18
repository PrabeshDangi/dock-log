package domain

import "context"

type ContainerRepository interface {
	List(ctx context.Context, all bool) ([]Container, error)
	GetByID(ctx context.Context, id string) (*Container, error)
	Stop(ctx context.Context, id string) error
	Start(ctx context.Context, id string) error
	Pause(ctx context.Context, id string) error
	Unpause(ctx context.Context, id string) error
	Restart(ctx context.Context, id string) error
	Remove(ctx context.Context, id string, force bool) error
	GetLogs(ctx context.Context, id string, tail string) ([]byte, error)
	GetState(ctx context.Context, id string) (string, error)
	GetUsedVolumes(ctx context.Context) (map[string]bool, error)
}

type ImageRepository interface {
	List(ctx context.Context) ([]Image, error)
}

type VolumeRepository interface {
	List(ctx context.Context) ([]Volume, error)
}
