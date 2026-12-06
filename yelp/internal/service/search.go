package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"yelp/internal/domain"
)

type SearchService struct {
	repo  domain.SearchRepository
	cache Cache
}

func NewSearchService(repo domain.SearchRepository, cache Cache) *SearchService {
	return &SearchService{repo: repo, cache: cache}
}

func (s *SearchService) Search(ctx context.Context, params *domain.SearchParams) (*domain.SearchResult, error) {
	key := buildSearchCacheKey(params)

	if data, err := s.cache.Get(ctx, key); err == nil && data != nil {
		var result domain.SearchResult
		if err := json.Unmarshal(data, &result); err == nil {
			return &result, nil
		}
	}

	result, err := s.repo.Search(ctx, params)
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(result); err == nil {
		_ = s.cache.Set(ctx, key, data, 2*time.Minute)
	}

	return result, nil
}

func (s *SearchService) Suggest(ctx context.Context, prefix string) (*domain.SuggestResult, error) {
	return s.repo.Suggest(ctx, prefix)
}

func buildSearchCacheKey(p *domain.SearchParams) string {
	raw := fmt.Sprintf("search:%s:%v:%v:%s:%s:%v:%v:%v:%d:%d",
		p.Query, p.Lat, p.Lng, p.Radius, p.Category,
		p.MinRating, p.PriceLow, p.PriceHigh, p.Page, p.Size)
	h := sha256.Sum256([]byte(raw))
	return "search:" + hex.EncodeToString(h[:8])
}
