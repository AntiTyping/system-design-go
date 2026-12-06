package domain

import "context"

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategoryRepository interface {
	List(ctx context.Context) ([]*Category, error)
}
