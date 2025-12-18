package application

import (
	"context"

	"dock-log/domain"
)

type ImageService struct {
	repo domain.ImageRepository
}

func NewImageService(repo domain.ImageRepository) *ImageService {
	return &ImageService{repo: repo}
}

func (s *ImageService) ListImages(ctx context.Context) ([]domain.Image, error) {
	return s.repo.List(ctx)
}
