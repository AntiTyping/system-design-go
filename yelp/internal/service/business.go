package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"yelp/internal/domain"
)

type BusinessService struct {
	repo  domain.BusinessRepository
	cache Cache
}

func NewBusinessService(repo domain.BusinessRepository, cache Cache) *BusinessService {
	return &BusinessService{repo: repo, cache: cache}
}

func (s *BusinessService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Business, error) {
	key := fmt.Sprintf("business:%s", id.String())

	if data, err := s.cache.Get(ctx, key); err == nil && data != nil {
		var b domain.Business
		if err := json.Unmarshal(data, &b); err == nil {
			return &b, nil
		}
	}

	b, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(b); err == nil {
		_ = s.cache.Set(ctx, key, data, 5*time.Minute)
	}

	return b, nil
}

func (s *BusinessService) List(ctx context.Context, page, size int) ([]*domain.Business, error) {
	offset := (page - 1) * size
	return s.repo.List(ctx, size, offset)
}
