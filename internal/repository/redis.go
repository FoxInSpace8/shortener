package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	client *redis.Client
}

func NewRedisRepo(addr string) *RedisRepo {
	return &RedisRepo{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (r *RedisRepo) SetLink(ctx context.Context, code, url string, ttl time.Duration) error {
	return r.client.Set(ctx, "link:"+code, url, ttl).Err()
}

func (r *RedisRepo) GetLink(ctx context.Context, code string) (string, error) {
	return r.client.Get(ctx, "link:"+code).Result()
}

func (r *RedisRepo) IncrVisit(ctx context.Context, code string) error {
	return r.client.Incr(ctx, "visits:"+code).Err()
}

// DrainVisits - забирает счётчик и обнуляет (атомарно через GETDEL)
func (r *RedisRepo) DrainVisits(ctx context.Context, code string) (int64, error) {
	return r.client.GetDel(ctx, "visits:"+code).Int64()
}

func (r *RedisRepo) Close() error { return r.client.Close() }
