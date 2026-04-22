package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"booking-event-system/internal/domain"
	"booking-event-system/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepo struct {
	db *pgxpool.Pool
}

func NewBookingRepo(db *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{db: db}
}

func (r *BookingRepo) CreateBooking(ctx context.Context, req domain.BookingRequest) (domain.Booking, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.Booking{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("parse start date: %w", err)
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("parse end date: %w", err)
	}

	var conflictID int64
	conflictQuery := `
		SELECT id
		FROM bookings
		WHERE listing_id = $1
		  AND status IN ('pending', 'confirmed')
		  AND NOT (end_date <= $2 OR start_date >= $3)
		FOR UPDATE
		LIMIT 1`
	err = tx.QueryRow(ctx, conflictQuery, req.ListingID, startDate, endDate).Scan(&conflictID)
	if err == nil {
		return domain.Booking{}, repository.ErrAlreadyBooked
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Booking{}, fmt.Errorf("check slot conflicts: %w", err)
	}

	var out domain.Booking
	query := `INSERT INTO bookings (user_id, listing_id, start_date, end_date, guests, status)
			  VALUES ($1, $2, $3, $4, $5, 'pending')
			  RETURNING id, user_id, listing_id, start_date::text, end_date::text, guests, status, created_at`
	if err = tx.QueryRow(ctx, query, req.UserID, req.ListingID, startDate, endDate, req.Guests).Scan(
		&out.ID, &out.UserID, &out.ListingID, &out.StartDate, &out.EndDate, &out.Guests, &out.Status, &out.CreatedAt,
	); err != nil {
		return domain.Booking{}, fmt.Errorf("insert booking: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return domain.Booking{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (r *BookingRepo) UpdateStatus(ctx context.Context, bookingID int64, status string) error {
	if _, err := r.db.Exec(ctx, "UPDATE bookings SET status = $1, updated_at = NOW() WHERE id = $2", status, bookingID); err != nil {
		return fmt.Errorf("update booking status: %w", err)
	}
	return nil
}

func (r *BookingRepo) Delete(ctx context.Context, bookingID int64) error {
	if _, err := r.db.Exec(ctx, "DELETE FROM bookings WHERE id = $1", bookingID); err != nil {
		return fmt.Errorf("delete booking: %w", err)
	}
	return nil
}

func (r *BookingRepo) GetByID(ctx context.Context, bookingID int64) (domain.Booking, error) {
	var out domain.Booking
	q := `SELECT id, user_id, listing_id, start_date::text, end_date::text, guests, status, created_at
		  FROM bookings WHERE id = $1`
	if err := r.db.QueryRow(ctx, q, bookingID).Scan(
		&out.ID, &out.UserID, &out.ListingID, &out.StartDate, &out.EndDate, &out.Guests, &out.Status, &out.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Booking{}, repository.ErrNotFound
		}
		return domain.Booking{}, fmt.Errorf("get booking by id: %w", err)
	}
	return out, nil
}

func (r *BookingRepo) ListPopularListings(ctx context.Context, days int) ([]int64, error) {
	q := `SELECT listing_id
		  FROM bookings
		  WHERE created_at >= NOW() - ($1 * INTERVAL '1 day')
		  GROUP BY listing_id
		  ORDER BY COUNT(*) DESC
		  LIMIT 10`
	rows, err := r.db.Query(ctx, q, days)
	if err != nil {
		return nil, fmt.Errorf("query popular listings: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan popular listing id: %w", err)
		}
		out = append(out, id)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate popular listings: %w", err)
	}
	return out, nil
}
