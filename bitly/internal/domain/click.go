package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Click struct {
	ID        uuid.UUID `json:"id"`
	URLID     uuid.UUID `json:"url_id"`
	Referrer  *string   `json:"referrer,omitempty"`
	UserAgent *string   `json:"user_agent,omitempty"`
	IPAddress string    `json:"ip_address"`
	Country   *string   `json:"country,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ClickRepository interface {
	Create(ctx context.Context, c *Click) error
	ListByURL(ctx context.Context, urlID uuid.UUID, limit, offset int) ([]*Click, int, error)
}
