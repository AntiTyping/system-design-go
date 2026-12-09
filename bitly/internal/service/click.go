package service

import (
	"context"

	"github.com/google/uuid"

	"bitly/internal/domain"
)

type ClickService struct {
	repo domain.ClickRepository
}

func NewClickService(repo domain.ClickRepository) *ClickService {
	return &ClickService{repo: repo}
}

func (s *ClickService) ListByURL(ctx context.Context, urlID uuid.UUID, page, size int) ([]*domain.Click, int, error) {
	offset := (page - 1) * size
	return s.repo.ListByURL(ctx, urlID, size, offset)
}
