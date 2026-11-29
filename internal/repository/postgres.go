package repository

import (
	"context"
	"errors"

	"github.com/FoxInSpace8/shortener/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(ctx context.Context, dsn string) (*PostgresRepo, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &PostgresRepo{pool: pool}, nil
}

func (r *PostgresRepo) CreateLink(ctx context.Context, code, originalURL string) (*model.Link, error) {
	var l model.Link
	err := r.pool.QueryRow(ctx,
		`INSERT INTO links (code, original_url) VALUES ($1, $2)
		 RETURNING id, code, original_url, created_at`,
		code, originalURL,
	).Scan(&l.ID, &l.Code, &l.OriginalURL, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *PostgresRepo) GetByCode(ctx context.Context, code string) (*model.Link, error) {
	var l model.Link
	err := r.pool.QueryRow(ctx,
		`SELECT id, code, original_url, created_at FROM links WHERE code = $1`,
		code,
	).Scan(&l.ID, &l.Code, &l.OriginalURL, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

// AddVisitsBatch - один INSERT на весь батч
// codes и counts - параллельные срезы одинаковой длины
// Посетители без совпадения по code просто игнорируются (LEFT JOIN / INNER JOIN)
func (r *PostgresRepo) AddVisitsBatch(ctx context.Context, codes []string, counts []int64) error {
	if len(codes) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO visits (link_id, visited_at)
		 SELECT l.id, now()
		 FROM unnest($1::text[], $2::bigint[]) AS t(code, cnt)
		 JOIN links l ON l.code = t.code
		 CROSS JOIN generate_series(1, t.cnt)`,
		codes, counts,
	)
	return err
}

func (r *PostgresRepo) Stats(ctx context.Context, code string) (*model.Stats, error) {
	var s model.Stats
	err := r.pool.QueryRow(ctx,
		`SELECT l.code, COUNT(v.id)
		 FROM links l
		 LEFT JOIN visits v ON v.link_id = l.id
		 WHERE l.code = $1
		 GROUP BY l.code`,
		code,
	).Scan(&s.Code, &s.TotalHits)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &s, err
}
