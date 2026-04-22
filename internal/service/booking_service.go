package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"booking-event-system/internal/domain"
	"booking-event-system/internal/repository"
)

var (
	ErrInvalidInput  = errors.New("invalid input")
	ErrRateLimited   = errors.New("rate limited")
	ErrAlreadyBooked = errors.New("already booked")
	ErrNotFound      = errors.New("not found")
)

type BookingService struct {
	repo            BookingRepository
	locker          Locker
	idempotency     Idempotency
	rateLimiter     RateLimiter
	cache           Cache
	bus             EventBus
	idemTTL         time.Duration
	rateLimitPerMin int
	topic           string
}

func NewBookingService(repo BookingRepository, locker Locker, idempotency Idempotency, rateLimiter RateLimiter, cache Cache, bus EventBus, topic string, idemTTL time.Duration, rateLimitPerMin int) *BookingService {
	return &BookingService{
		repo:            repo,
		locker:          locker,
		idempotency:     idempotency,
		rateLimiter:     rateLimiter,
		cache:           cache,
		bus:             bus,
		topic:           topic,
		idemTTL:         idemTTL,
		rateLimitPerMin: rateLimitPerMin,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, req domain.BookingRequest, idemKey, ip string) (domain.Booking, error) {
	if req.UserID <= 0 || req.ListingID <= 0 || req.Guests <= 0 || req.StartDate == "" || req.EndDate == "" || idemKey == "" {
		return domain.Booking{}, ErrInvalidInput
	}

	rateCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	allowed, err := s.rateLimiter.Allow(rateCtx, ip, s.rateLimitPerMin, time.Minute)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("rate limit check: %w", err)
	}
	if !allowed {
		return domain.Booking{}, ErrRateLimited
	}

	idemCtx, idemCancel := context.WithTimeout(ctx, 3*time.Second)
	defer idemCancel()
	if cached, found, err := s.idempotency.Get(idemCtx, idemKey); err != nil {
		return domain.Booking{}, fmt.Errorf("idempotency get: %w", err)
	} else if found {
		var out domain.Booking
		if err = json.Unmarshal([]byte(cached), &out); err != nil {
			return domain.Booking{}, fmt.Errorf("idempotency decode: %w", err)
		}
		return out, nil
	}

	lockKey := fmt.Sprintf("listing:%d:%s:%s", req.ListingID, req.StartDate, req.EndDate)
	lockCtx, lockCancel := context.WithTimeout(ctx, 3*time.Second)
	defer lockCancel()
	locked, err := s.locker.Lock(lockCtx, lockKey, 15*time.Second)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("acquire lock: %w", err)
	}
	if !locked {
		return domain.Booking{}, ErrAlreadyBooked
	}
	defer s.locker.Unlock(ctx, lockKey)

	dbCtx, dbCancel := context.WithTimeout(ctx, 3*time.Second)
	defer dbCancel()
	booking, err := s.repo.CreateBooking(dbCtx, req)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyBooked) {
			return domain.Booking{}, ErrAlreadyBooked
		}
		return domain.Booking{}, fmt.Errorf("create booking: %w", err)
	}

	payload, _ := json.Marshal(booking)
	_ = s.idempotency.Set(ctx, idemKey, string(payload), s.idemTTL)

	event := domain.BookingEvent{
		EventType:  domain.BookingCreated,
		BookingID:  booking.ID,
		UserID:     booking.UserID,
		ListingID:  booking.ListingID,
		Status:     booking.Status,
		ShouldFail: booking.Guests >= 5,
		CreatedAt:  time.Now().UTC(),
	}
	eventPayload, _ := json.Marshal(event)
	if err = s.bus.Publish(ctx, s.topic, eventPayload); err != nil {
		return domain.Booking{}, fmt.Errorf("publish booking_created: %w", err)
	}

	payment := event
	payment.EventType = domain.PaymentRequested
	paymentPayload, _ := json.Marshal(payment)
	if err = s.bus.Publish(ctx, s.topic, paymentPayload); err != nil {
		_ = s.repo.Delete(dbCtx, booking.ID)
		return domain.Booking{}, fmt.Errorf("publish payment_requested: %w", err)
	}
	return booking, nil
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingID int64) error {
	if bookingID <= 0 {
		return ErrInvalidInput
	}
	event := domain.BookingEvent{
		EventType: domain.BookingCancelled,
		BookingID: bookingID,
		CreatedAt: time.Now().UTC(),
	}
	payload, _ := json.Marshal(event)
	if err := s.bus.Publish(ctx, s.topic, payload); err != nil {
		return fmt.Errorf("publish cancel event: %w", err)
	}
	return nil
}

func (s *BookingService) UpdateStatus(ctx context.Context, bookingID int64, status string) error {
	return s.repo.UpdateStatus(ctx, bookingID, status)
}

func (s *BookingService) GetBooking(ctx context.Context, bookingID int64) (domain.Booking, error) {
	if bookingID <= 0 {
		return domain.Booking{}, ErrInvalidInput
	}
	out, err := s.repo.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return domain.Booking{}, ErrNotFound
		}
		return domain.Booking{}, fmt.Errorf("get booking: %w", err)
	}
	return out, nil
}

func (s *BookingService) PopularListings(ctx context.Context) ([]int64, error) {
	if cached, ok, err := s.cache.Get(ctx, "popular"); err == nil && ok {
		var out []int64
		if json.Unmarshal([]byte(cached), &out) == nil {
			return out, nil
		}
	}
	out, err := s.repo.ListPopularListings(ctx, 7)
	if err != nil {
		return nil, fmt.Errorf("list popular listings: %w", err)
	}
	payload, _ := json.Marshal(out)
	_ = s.cache.Set(ctx, "popular", string(payload), 60*time.Second)
	return out, nil
}
