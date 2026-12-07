package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type URL struct {
	ID          uuid.UUID  `json:"id"`
	ShortCode   string     `json:"short_code"`
	OriginalURL string     `json:"original_url"`
	UserID      *uuid.UUID `json:"user_id,omitempty"`
	ClickCount  int        `json:"click_count"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type URLRepository interface {
	Create(ctx context.Context, u *URL) error
	GetByID(ctx context.Context, id uuid.UUID) (*URL, error)
	GetByShortCode(ctx context.Context, code string) (*URL, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*URL, int, error)
	Delete(ctx context.Context, id uuid.UUID) error
	IncrementClickCount(ctx context.Context, id uuid.UUID) error
}
