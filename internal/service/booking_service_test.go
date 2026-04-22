package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"booking-event-system/internal/domain"
)

type mockRepo struct{}

func (m *mockRepo) CreateBooking(_ context.Context, req domain.BookingRequest) (domain.Booking, error) {
	return domain.Booking{ID: 1, UserID: req.UserID, ListingID: req.ListingID, Status: "pending", Guests: req.Guests}, nil
}
func (m *mockRepo) UpdateStatus(_ context.Context, _ int64, _ string) error { return nil }
func (m *mockRepo) Delete(_ context.Context, _ int64) error                 { return nil }
func (m *mockRepo) GetByID(_ context.Context, _ int64) (domain.Booking, error) {
	return domain.Booking{}, nil
}
func (m *mockRepo) ListPopularListings(_ context.Context, _ int) ([]int64, error) {
	return []int64{101}, nil
}

type mockLock struct{}

func (m *mockLock) Lock(_ context.Context, _ string, _ time.Duration) (bool, error) { return true, nil }
func (m *mockLock) Unlock(_ context.Context, _ string) error                        { return nil }

type mockIdem struct{}

func (m *mockIdem) Get(_ context.Context, _ string) (string, bool, error)     { return "", false, nil }
func (m *mockIdem) Set(_ context.Context, _, _ string, _ time.Duration) error { return nil }

type mockRate struct{}

func (m *mockRate) Allow(_ context.Context, _ string, _ int, _ time.Duration) (bool, error) {
	return true, nil
}

type mockCache struct{}

func (m *mockCache) Get(_ context.Context, _ string) (string, bool, error)     { return "", false, nil }
func (m *mockCache) Set(_ context.Context, _, _ string, _ time.Duration) error { return nil }

type mockBus struct{}

func (m *mockBus) Publish(_ context.Context, _ string, payload []byte) error {
	var event domain.BookingEvent
	_ = json.Unmarshal(payload, &event)
	return nil
}

func TestCreateBooking(t *testing.T) {
	svc := NewBookingService(&mockRepo{}, &mockLock{}, &mockIdem{}, &mockRate{}, &mockCache{}, &mockBus{}, "booking-events", time.Hour, 10)
	_, err := svc.CreateBooking(context.Background(), domain.BookingRequest{
		UserID: 1, ListingID: 100, StartDate: "2026-05-01", EndDate: "2026-05-03", Guests: 2,
	}, "idem-1", "127.0.0.1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
