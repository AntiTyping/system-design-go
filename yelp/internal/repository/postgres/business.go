package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yelp/internal/domain"
)

type BusinessRepo struct {
	pool *pgxpool.Pool
}

func NewBusinessRepo(pool *pgxpool.Pool) *BusinessRepo {
	return &BusinessRepo{pool: pool}
}

func (r *BusinessRepo) Create(ctx context.Context, b *domain.Business) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO businesses (id, name, description, address, city, state, zip_code, latitude, longitude, phone, website, price_range, owner_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		 RETURNING avg_rating, review_count, created_at, updated_at`,
		b.ID, b.Name, b.Description, b.Address, b.City, b.State, b.ZipCode,
		b.Latitude, b.Longitude, b.Phone, b.Website, b.PriceRange, b.OwnerID,
	).Scan(&b.AvgRating, &b.ReviewCount, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return err
	}

	for _, cat := range b.Categories {
		_, err = tx.Exec(ctx,
			`INSERT INTO business_categories (business_id, category_id)
			 SELECT $1, id FROM categories WHERE slug = $2`,
			b.ID, cat,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *BusinessRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Business, error) {
	b := &domain.Business{}
	err := r.pool.QueryRow(ctx,
		`SELECT b.id, b.name, b.description, b.address, b.city, b.state, b.zip_code,
		        b.latitude, b.longitude, b.phone, b.website, b.price_range,
		        b.avg_rating, b.review_count, b.owner_id, b.created_at, b.updated_at
		 FROM businesses b WHERE b.id = $1`, id,
	).Scan(
		&b.ID, &b.Name, &b.Description, &b.Address, &b.City, &b.State, &b.ZipCode,
		&b.Latitude, &b.Longitude, &b.Phone, &b.Website, &b.PriceRange,
		&b.AvgRating, &b.ReviewCount, &b.OwnerID, &b.CreatedAt, &b.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT c.name FROM categories c
		 JOIN business_categories bc ON bc.category_id = c.id
		 WHERE bc.business_id = $1 ORDER BY c.name`, id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		b.Categories = append(b.Categories, name)
	}

	return b, rows.Err()
}

func (r *BusinessRepo) List(ctx context.Context, limit, offset int) ([]*domain.Business, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT b.id, b.name, b.description, b.address, b.city, b.state, b.zip_code,
		        b.latitude, b.longitude, b.phone, b.website, b.price_range,
		        b.avg_rating, b.review_count, b.owner_id, b.created_at, b.updated_at,
		        COALESCE(
		            (SELECT array_agg(c.name ORDER BY c.name)
		             FROM categories c JOIN business_categories bc ON bc.category_id = c.id
		             WHERE bc.business_id = b.id), '{}'
		        ) AS categories
		 FROM businesses b
		 ORDER BY b.avg_rating DESC, b.review_count DESC
		 LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var businesses []*domain.Business
	for rows.Next() {
		b := &domain.Business{}
		err := rows.Scan(
			&b.ID, &b.Name, &b.Description, &b.Address, &b.City, &b.State, &b.ZipCode,
			&b.Latitude, &b.Longitude, &b.Phone, &b.Website, &b.PriceRange,
			&b.AvgRating, &b.ReviewCount, &b.OwnerID, &b.CreatedAt, &b.UpdatedAt,
			&b.Categories,
		)
		if err != nil {
			return nil, err
		}
		businesses = append(businesses, b)
	}

	return businesses, rows.Err()
}
