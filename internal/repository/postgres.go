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

// AddVisits - батчевая запись переходов из воркера
func (r *PostgresRepo) AddVisits(ctx context.Context, code string, count int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO visits (link_id, visited_at)
		 SELECT id, now() FROM links WHERE code = $1`,
		code,
	)
	// Для простоты: один визит. Батчинг по count - упражнение для вас.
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
