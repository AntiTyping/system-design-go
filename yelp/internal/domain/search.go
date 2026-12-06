package domain

import "context"

type SearchParams struct {
	Query     string   `json:"query"`
	Lat       *float64 `json:"lat,omitempty"`
	Lng       *float64 `json:"lng,omitempty"`
	Radius    string   `json:"radius,omitempty"`
	Category  string   `json:"category,omitempty"`
	MinRating *float64 `json:"min_rating,omitempty"`
	PriceLow  *int     `json:"price_low,omitempty"`
	PriceHigh *int     `json:"price_high,omitempty"`
	Page      int      `json:"page"`
	Size      int      `json:"size"`
}

type SearchResult struct {
	Businesses []*Business `json:"businesses"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
}

type SuggestResult struct {
	Suggestions []Suggestion `json:"suggestions"`
}

type Suggestion struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SearchRepository interface {
	Search(ctx context.Context, params *SearchParams) (*SearchResult, error)
	Suggest(ctx context.Context, prefix string) (*SuggestResult, error)
	IndexBusiness(ctx context.Context, b *Business) error
	DeleteBusiness(ctx context.Context, id string) error
}
