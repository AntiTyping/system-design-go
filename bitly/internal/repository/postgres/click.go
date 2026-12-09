package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"bitly/internal/domain"
)

type ClickRepo struct {
	pool *pgxpool.Pool
}

func NewClickRepo(pool *pgxpool.Pool) *ClickRepo {
	return &ClickRepo{pool: pool}
}

func (r *ClickRepo) Create(ctx context.Context, c *domain.Click) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO clicks (id, url_id, referrer, user_agent, ip_address, country)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING created_at`,
		c.ID, c.URLID, c.Referrer, c.UserAgent, c.IPAddress, c.Country,
	).Scan(&c.CreatedAt)
}

func (r *ClickRepo) ListByURL(ctx context.Context, urlID uuid.UUID, limit, offset int) ([]*domain.Click, int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM clicks WHERE url_id = $1`, urlID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, url_id, referrer, user_agent, ip_address, country, created_at
		 FROM clicks WHERE url_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		urlID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var clicks []*domain.Click
	for rows.Next() {
		c := &domain.Click{}
		if err := rows.Scan(&c.ID, &c.URLID, &c.Referrer, &c.UserAgent, &c.IPAddress, &c.Country, &c.CreatedAt); err != nil {
			return nil, 0, err
		}
		clicks = append(clicks, c)
	}
	return clicks, total, nil
}
