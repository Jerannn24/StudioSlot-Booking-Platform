package studio

import (
	"context"
	"errors"
)

var (
	ErrStudioNotFound = errors.New("studio not found")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetStudioByID(
	ctx context.Context,
	studioID string,
) (*Studio, error) {
	studio, err := s.repo.FindStudioByID(ctx, studioID)

	if err != nil {
		return nil, ErrStudioNotFound
	}

	return studio, nil
}

func (s *Service) GetAllStudios(ctx context.Context) ([]*Studio, error) {
	studios, err := s.repo.GetAllStudios(ctx)

	if err != nil {
		return nil, err
	}

	return studios, nil
}
