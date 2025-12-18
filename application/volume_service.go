package application

import (
	"context"

	"dock-log/domain"
)

type VolumeService struct {
	repo domain.VolumeRepository
}

func NewVolumeService(repo domain.VolumeRepository) *VolumeService {
	return &VolumeService{repo: repo}
}

func (s *VolumeService) ListVolumes(ctx context.Context) ([]domain.Volume, error) {
	return s.repo.List(ctx)
}
