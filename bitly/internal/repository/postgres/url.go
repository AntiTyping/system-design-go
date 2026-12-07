package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"bitly/internal/domain"
)

type URLRepo struct {
	pool *pgxpool.Pool
}

func NewURLRepo(pool *pgxpool.Pool) *URLRepo {
	return &URLRepo{pool: pool}
}

func (r *URLRepo) Create(ctx context.Context, u *domain.URL) error {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO urls (id, short_code, original_url, user_id, expires_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING created_at, updated_at`,
		u.ID, u.ShortCode, u.OriginalURL, u.UserID, u.ExpiresAt,
	).Scan(&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return errors.New("short code already exists")
		}
		return err
	}
	return nil
}

func (r *URLRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.URL, error) {
	u := &domain.URL{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, short_code, original_url, user_id, click_count, expires_at, created_at, updated_at
		 FROM urls WHERE id = $1`, id,
	).Scan(&u.ID, &u.ShortCode, &u.OriginalURL, &u.UserID, &u.ClickCount, &u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *URLRepo) GetByShortCode(ctx context.Context, code string) (*domain.URL, error) {
	u := &domain.URL{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, short_code, original_url, user_id, click_count, expires_at, created_at, updated_at
		 FROM urls WHERE short_code = $1 AND (expires_at IS NULL OR expires_at > NOW())`, code,
	).Scan(&u.ID, &u.ShortCode, &u.OriginalURL, &u.UserID, &u.ClickCount, &u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *URLRepo) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.URL, int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM urls WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, short_code, original_url, user_id, click_count, expires_at, created_at, updated_at
		 FROM urls WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var urls []*domain.URL
	for rows.Next() {
		u := &domain.URL{}
		if err := rows.Scan(&u.ID, &u.ShortCode, &u.OriginalURL, &u.UserID, &u.ClickCount, &u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		urls = append(urls, u)
	}
	return urls, total, nil
}

func (r *URLRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM urls WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *URLRepo) IncrementClickCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE urls SET click_count = click_count + 1, updated_at = NOW() WHERE id = $1`, id)
	return err
}
