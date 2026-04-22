package store

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/pablo/go-expert/technical-challenges/go-rate-limiter/internal/limiter"
)

type RedisRateLimiterStore struct {
	ctx    context.Context
	client *redis.Client
}

func NewRedisRateLimiterStore(addr, password string, db int) *RedisRateLimiterStore {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisRateLimiterStore{
		ctx:    context.Background(),
		client: client,
	}
}

func (s *RedisRateLimiterStore) Close() error {
	return s.client.Close()
}

func (s *RedisRateLimiterStore) IsBlocked(subject limiter.Subject) (bool, time.Duration, error) {
	blockKey := blockedKey(subject)

	ttl, err := s.client.TTL(s.ctx, blockKey).Result()
	if err != nil {
		return false, 0, err
	}
	if ttl > 0 {
		return true, ttl, nil
	}

	return false, 0, nil
}

func (s *RedisRateLimiterStore) IncrementAndGet(subject limiter.Subject, window time.Duration) (int64, error) {
	counterKey := requestsKey(subject)

	count, err := s.client.Incr(s.ctx, counterKey).Result()
	if err != nil {
		return 0, err
	}

	if count == 1 {
		if err := s.client.Expire(s.ctx, counterKey, window).Err(); err != nil {
			return 0, err
		}
	}

	return count, nil
}

func (s *RedisRateLimiterStore) Block(subject limiter.Subject, duration time.Duration) error {
	blockKey := blockedKey(subject)
	counterKey := requestsKey(subject)

	pipe := s.client.TxPipeline()
	pipe.Set(s.ctx, blockKey, "1", duration)
	pipe.Del(s.ctx, counterKey)

	_, err := pipe.Exec(s.ctx)
	return err
}

func requestsKey(subject limiter.Subject) string {
	return fmt.Sprintf("ratelimit:req:%s:%s", subject.Kind, subject.Value)
}

func blockedKey(subject limiter.Subject) string {
	return fmt.Sprintf("ratelimit:block:%s:%s", subject.Kind, subject.Value)
}
