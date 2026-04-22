package idempotency

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Service {
	return &Service{rdb: rdb}
}

func (s *Service) Get(ctx context.Context, key string) (string, bool, error) {
	val, err := s.rdb.Get(ctx, "idem:"+key).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("get idempotent value: %w", err)
	}
	return val, true, nil
}

func (s *Service) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if err := s.rdb.Set(ctx, "idem:"+key, value, ttl).Err(); err != nil {
		return fmt.Errorf("set idempotent value: %w", err)
	}
	return nil
}
