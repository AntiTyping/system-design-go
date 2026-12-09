package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"

	"bitly/internal/cache"
	"bitly/internal/domain"
)

const (
	base62Chars  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	shortCodeLen = 7
	urlCacheTTL  = 5 * time.Minute
	maxRetries   = 3
	clickBufSize = 1000
)

type URLService struct {
	repo      domain.URLRepository
	clickRepo domain.ClickRepository
	cache     Cache
	counter   *cache.RedisCounter
	clicks    chan *domain.Click
}

func NewURLService(repo domain.URLRepository, clickRepo domain.ClickRepository, c Cache, counter *cache.RedisCounter) *URLService {
	svc := &URLService{
		repo:      repo,
		clickRepo: clickRepo,
		cache:     c,
		counter:   counter,
		clicks:    make(chan *domain.Click, clickBufSize),
	}
	svc.startClickWorker()
	return svc
}

func (s *URLService) Create(ctx context.Context, originalURL string, userID *uuid.UUID, expiresAt *time.Time, customAlias string) (*domain.URL, error) {
	if customAlias != "" {
		u := &domain.URL{
			ID:          uuid.New(),
			ShortCode:   customAlias,
			OriginalURL: originalURL,
			UserID:      userID,
			ExpiresAt:   expiresAt,
		}

		if err := s.repo.Create(ctx, u); err != nil {
			if err.Error() == "short code already exists" {
				return nil, errors.New("alias already taken")
			}
			return nil, err
		}

		if data, err := json.Marshal(u.OriginalURL); err == nil {
			_ = s.cache.Set(ctx, fmt.Sprintf("url:%s", customAlias), data, urlCacheTTL)
		}

		return u, nil
	}

	var lastErr error
	for i := 0; i < maxRetries; i++ {
		code := generateShortCode()
		u := &domain.URL{
			ID:          uuid.New(),
			ShortCode:   code,
			OriginalURL: originalURL,
			UserID:      userID,
			ExpiresAt:   expiresAt,
		}

		if err := s.repo.Create(ctx, u); err != nil {
			if err.Error() == "short code already exists" {
				lastErr = err
				continue
			}
			return nil, err
		}

		if data, err := json.Marshal(u.OriginalURL); err == nil {
			_ = s.cache.Set(ctx, fmt.Sprintf("url:%s", code), data, urlCacheTTL)
		}

		return u, nil
	}
	return nil, fmt.Errorf("failed to generate unique short code after %d retries: %w", maxRetries, lastErr)
}

func (s *URLService) Resolve(ctx context.Context, shortCode string) (*domain.URL, error) {
	cacheKey := fmt.Sprintf("url:%s", shortCode)
	if data, err := s.cache.Get(ctx, cacheKey); err == nil && data != nil {
		var originalURL string
		if err := json.Unmarshal(data, &originalURL); err == nil {
			return &domain.URL{ShortCode: shortCode, OriginalURL: originalURL}, nil
		}
	}

	u, err := s.repo.GetByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, nil
	}

	if data, err := json.Marshal(u.OriginalURL); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data, urlCacheTTL)
	}

	return u, nil
}

func (s *URLService) RecordClick(u *domain.URL, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}

	referrer := r.Referer()
	userAgent := r.UserAgent()

	click := &domain.Click{
		ID:        uuid.New(),
		URLID:     u.ID,
		IPAddress: ip,
	}
	if referrer != "" {
		click.Referrer = &referrer
	}
	if userAgent != "" {
		click.UserAgent = &userAgent
	}

	select {
	case s.clicks <- click:
	default:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.counter.Increment(ctx, fmt.Sprintf("clicks:%s", u.ShortCode))
}

func (s *URLService) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.URL, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, nil
	}
	if u.UserID == nil || *u.UserID != userID {
		return nil, errors.New("not found")
	}
	return u, nil
}

func (s *URLService) ListByUser(ctx context.Context, userID uuid.UUID, page, size int) ([]*domain.URL, int, error) {
	offset := (page - 1) * size
	return s.repo.ListByUser(ctx, userID, size, offset)
}

func (s *URLService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if u == nil || u.UserID == nil || *u.UserID != userID {
		return errors.New("not found")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, fmt.Sprintf("url:%s", u.ShortCode))
	return nil
}

func (s *URLService) GetClickCount(ctx context.Context, shortCode string) (int64, error) {
	return s.counter.Get(ctx, fmt.Sprintf("clicks:%s", shortCode))
}

func (s *URLService) startClickWorker() {
	go func() {
		for click := range s.clicks {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = s.clickRepo.Create(ctx, click)
			if click.URLID != uuid.Nil {
				_ = s.repo.IncrementClickCount(ctx, click.URLID)
			}
			cancel()
		}
	}()
}

func generateShortCode() string {
	b := make([]byte, shortCodeLen)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(base62Chars))))
		b[i] = base62Chars[n.Int64()]
	}
	return string(b)
}
