package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	rdb *redis.Client
}

func New(rdb *redis.Client) *Limiter {
	return &Limiter{rdb: rdb}
}

func (l *Limiter) Allow(ctx context.Context, key string, limit int, ttl time.Duration) (bool, error) {
	counterKey := "rl:" + key
	current, err := l.rdb.Incr(ctx, counterKey).Result()
	if err != nil {
		return false, fmt.Errorf("increment rate limit: %w", err)
	}
	if current == 1 {
		if err = l.rdb.Expire(ctx, counterKey, ttl).Err(); err != nil {
			return false, fmt.Errorf("set rate limit expiry: %w", err)
		}
	}
	return current <= int64(limit), nil
}
