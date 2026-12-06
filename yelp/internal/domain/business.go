package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Business struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Address     string     `json:"address"`
	City        string     `json:"city"`
	State       string     `json:"state"`
	ZipCode     string     `json:"zip_code"`
	Latitude    float64    `json:"latitude"`
	Longitude   float64    `json:"longitude"`
	Phone       *string    `json:"phone,omitempty"`
	Website     *string    `json:"website,omitempty"`
	PriceRange  *int       `json:"price_range,omitempty"`
	AvgRating   float64    `json:"avg_rating"`
	ReviewCount int        `json:"review_count"`
	OwnerID     *uuid.UUID `json:"owner_id,omitempty"`
	Categories  []string   `json:"categories,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type BusinessRepository interface {
	Create(ctx context.Context, b *Business) error
	GetByID(ctx context.Context, id uuid.UUID) (*Business, error)
	List(ctx context.Context, limit, offset int) ([]*Business, error)
}
