package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yelp/internal/domain"
)

type ReviewRepo struct {
	pool *pgxpool.Pool
}

func NewReviewRepo(pool *pgxpool.Pool) *ReviewRepo {
	return &ReviewRepo{pool: pool}
}

func (r *ReviewRepo) Create(ctx context.Context, rv *domain.Review) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO reviews (id, business_id, user_id, rating, body)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING created_at, updated_at`,
		rv.ID, rv.BusinessID, rv.UserID, rv.Rating, rv.Body,
	).Scan(&rv.CreatedAt, &rv.UpdatedAt)
}

func (r *ReviewRepo) Update(ctx context.Context, rv *domain.Review) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE reviews SET rating = $1, body = $2, updated_at = NOW()
		 WHERE id = $3`,
		rv.Rating, rv.Body, rv.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("review not found")
	}
	return nil
}

func (r *ReviewRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("review not found")
	}
	return nil
}

func (r *ReviewRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Review, error) {
	rv := &domain.Review{}
	err := r.pool.QueryRow(ctx,
		`SELECT r.id, r.business_id, r.user_id, u.name, r.rating, r.body, r.created_at, r.updated_at
		 FROM reviews r JOIN users u ON u.id = r.user_id
		 WHERE r.id = $1`, id,
	).Scan(&rv.ID, &rv.BusinessID, &rv.UserID, &rv.UserName, &rv.Rating, &rv.Body, &rv.CreatedAt, &rv.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return rv, err
}

func (r *ReviewRepo) ListByBusiness(ctx context.Context, businessID uuid.UUID, limit, offset int) ([]*domain.Review, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM reviews WHERE business_id = $1`, businessID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT r.id, r.business_id, r.user_id, u.name, r.rating, r.body, r.created_at, r.updated_at
		 FROM reviews r JOIN users u ON u.id = r.user_id
		 WHERE r.business_id = $1
		 ORDER BY r.created_at DESC
		 LIMIT $2 OFFSET $3`, businessID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*domain.Review
	for rows.Next() {
		rv := &domain.Review{}
		err := rows.Scan(&rv.ID, &rv.BusinessID, &rv.UserID, &rv.UserName, &rv.Rating, &rv.Body, &rv.CreatedAt, &rv.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, rv)
	}

	return reviews, total, rows.Err()
}
