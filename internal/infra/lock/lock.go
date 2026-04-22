package lock

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Locker interface {
	Lock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Unlock(ctx context.Context, key string) error
}

type Service struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Service {
	return &Service{rdb: rdb}
}

func (s *Service) Lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	ok, err := s.rdb.SetNX(ctx, "lock:"+key, "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("lock slot: %w", err)
	}
	return ok, nil
}

func (s *Service) Unlock(ctx context.Context, key string) error {
	if err := s.rdb.Del(ctx, "lock:"+key).Err(); err != nil {
		return fmt.Errorf("unlock slot: %w", err)
	}
	return nil
}
