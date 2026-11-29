package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"time"

	"github.com/FoxInSpace8/shortener/internal/model"
	"github.com/FoxInSpace8/shortener/internal/repository"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type LinkService struct {
	pg    *repository.PostgresRepo
	cache *repository.RedisRepo
}

func NewLinkService(pg *repository.PostgresRepo, cache *repository.RedisRepo) *LinkService {
	return &LinkService{pg: pg, cache: cache}
}

func (s *LinkService) Create(ctx context.Context, originalURL string) (*model.Link, error) {
	code, err := generateCode(6)
	if err != nil {
		return nil, err
	}
	link, err := s.pg.CreateLink(ctx, code, originalURL)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetLink(ctx, code, originalURL, time.Hour)
	return link, nil
}

func (s *LinkService) Resolve(ctx context.Context, code string) (string, error) {
	if url, err := s.cache.GetLink(ctx, code); err == nil {
		_ = s.cache.IncrVisit(ctx, code)
		return url, nil
	}
	link, err := s.pg.GetByCode(ctx, code)
	if errors.Is(err, repository.ErrNotFound) {
		return "", err
	}
	if err != nil {
		return "", err
	}
	_ = s.cache.SetLink(ctx, code, link.OriginalURL, time.Hour)
	_ = s.cache.IncrVisit(ctx, code)
	return link.OriginalURL, nil
}

func (s *LinkService) Stats(ctx context.Context, code string) (*model.Stats, error) {
	return s.pg.Stats(ctx, code)
}

// generateCode - пример алгоритма: base62 random
func generateCode(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[idx.Int64()]
	}
	return string(b), nil
}
