package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const activeCodesKey = "active_codes"

type RedisRepo struct {
	client *redis.Client
}

func NewRedisRepo(addr string) *RedisRepo {
	return &RedisRepo{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

// --- кэш ссылок ---

func (r *RedisRepo) SetLink(ctx context.Context, code, url string, ttl time.Duration) error {
	return r.client.Set(ctx, "link:"+code, url, ttl).Err()
}

func (r *RedisRepo) GetLink(ctx context.Context, code string) (string, error) {
	return r.client.Get(ctx, "link:"+code).Result()
}

// --- счётчики ---

// IncrVisit атомарно увеличивает счётчик и помечает код как активный
// Pipeline: два запроса за один round-trip
func (r *RedisRepo) IncrVisit(ctx context.Context, code string) error {
	pipe := r.client.Pipeline()
	pipe.Incr(ctx, "visits:"+code)
	pipe.SAdd(ctx, activeCodesKey, code)
	_, err := pipe.Exec(ctx)
	return err
}

// GetAndResetVisits атомарно читает и обнуляет счётчик (GETDEL)
// Возвращает 0, если ключа нет
func (r *RedisRepo) GetAndResetVisits(ctx context.Context, code string) (int64, error) {
	n, err := r.client.GetDel(ctx, "visits:"+code).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return n, err
}

// ActiveCodes возвращает список «грязных» кодов
func (r *RedisRepo) ActiveCodes(ctx context.Context) ([]string, error) {
	return r.client.SMembers(ctx, activeCodesKey).Result()
}

// RemoveActiveCode убирает код из active_codes (когда счётчик пуст)
func (r *RedisRepo) RemoveActiveCode(ctx context.Context, code string) error {
	return r.client.SRem(ctx, activeCodesKey, code).Err()
}

func (r *RedisRepo) Close() error { return r.client.Close() }

func (r *RedisRepo) IncrVisitBy(ctx context.Context, code string, n int64) error {
	pipe := r.client.Pipeline()
	pipe.IncrBy(ctx, "visits:"+code, n)
	pipe.SAdd(ctx, activeCodesKey, code)
	_, err := pipe.Exec(ctx)
	return err
}
