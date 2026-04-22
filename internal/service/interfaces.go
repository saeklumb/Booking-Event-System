package service

import (
	"context"
	"time"

	"booking-event-system/internal/domain"
)

type BookingRepository interface {
	CreateBooking(ctx context.Context, req domain.BookingRequest) (domain.Booking, error)
	UpdateStatus(ctx context.Context, bookingID int64, status string) error
	Delete(ctx context.Context, bookingID int64) error
	GetByID(ctx context.Context, bookingID int64) (domain.Booking, error)
	ListPopularListings(ctx context.Context, days int) ([]int64, error)
}

type Locker interface {
	Lock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Unlock(ctx context.Context, key string) error
}

type Idempotency interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}

type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, ttl time.Duration) (bool, error)
}

type Cache interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}

type EventBus interface {
	Publish(ctx context.Context, topic string, payload []byte) error
}
