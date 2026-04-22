package domain

import "time"

var (
	BookingCreated   = "booking_created"
	PaymentRequested = "payment_requested"
	PaymentProcessed = "payment_processed"
	PaymentFailed    = "payment_failed"
	BookingCancelled = "booking_cancelled"
)

type BookingRequest struct {
	UserID    int64  `json:"user_id"`
	ListingID int64  `json:"listing_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Guests    int    `json:"guests"`
}

type Booking struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ListingID int64     `json:"listing_id"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	Guests    int       `json:"guests"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type BookingEvent struct {
	EventType  string    `json:"event_type"`
	BookingID  int64     `json:"booking_id"`
	UserID     int64     `json:"user_id"`
	ListingID  int64     `json:"listing_id"`
	Status     string    `json:"status"`
	RetryCount int       `json:"retry_count"`
	ShouldFail bool      `json:"should_fail_payment"`
	CreatedAt  time.Time `json:"created_at"`
}
