package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"yelp/internal/domain"
)

type ReviewService struct {
	repo  domain.ReviewRepository
	cache Cache
}

func NewReviewService(repo domain.ReviewRepository, cache Cache) *ReviewService {
	return &ReviewService{repo: repo, cache: cache}
}

func (s *ReviewService) Create(ctx context.Context, r *domain.Review) error {
	r.ID = uuid.New()
	if err := s.repo.Create(ctx, r); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, fmt.Sprintf("business:%s", r.BusinessID.String()))
	return nil
}

func (s *ReviewService) Update(ctx context.Context, r *domain.Review) error {
	if err := s.repo.Update(ctx, r); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, fmt.Sprintf("business:%s", r.BusinessID.String()))
	return nil
}

func (s *ReviewService) Delete(ctx context.Context, id, businessID uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, fmt.Sprintf("business:%s", businessID.String()))
	return nil
}

func (s *ReviewService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Review, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ReviewService) ListByBusiness(ctx context.Context, businessID uuid.UUID, page, size int) ([]*domain.Review, int, error) {
	offset := (page - 1) * size
	return s.repo.ListByBusiness(ctx, businessID, size, offset)
}
