package httptransport

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"

	"booking-event-system/internal/domain"
	"booking-event-system/internal/service"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *service.BookingService
}

func NewHandler(svc *service.BookingService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	r.Post("/api/v1/bookings", h.createBooking)
	r.Post("/api/v1/bookings/{id}/cancel", h.cancelBooking)
	r.Get("/api/v1/bookings/{id}", h.getBooking)
	r.Get("/api/v1/listings/popular", h.popularListings)
	return r
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	var req domain.BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid body")
		return
	}
	idem := r.Header.Get("Idempotency-Key")
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip == "" {
		ip = r.RemoteAddr
	}
	out, err := h.svc.CreateBooking(r.Context(), req, idem, ip)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, 400, err.Error())
		case errors.Is(err, service.ErrRateLimited):
			writeError(w, 429, err.Error())
		case errors.Is(err, service.ErrAlreadyBooked):
			writeError(w, 409, err.Error())
		default:
			writeError(w, 500, "internal error")
		}
		return
	}
	writeJSON(w, 201, out)
}

func (h *Handler) cancelBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	if err = h.svc.CancelBooking(r.Context(), id); err != nil {
		writeError(w, 500, "failed to cancel")
		return
	}
	writeJSON(w, 202, map[string]any{"booking_id": id, "status": "cancel_requested"})
}

func (h *Handler) getBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	out, err := h.svc.GetBooking(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			writeError(w, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, 404, err.Error())
			return
		}
		writeError(w, 500, "internal error")
		return
	}
	writeJSON(w, 200, out)
}

func (h *Handler) popularListings(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.PopularListings(r.Context())
	if err != nil {
		writeError(w, 500, "failed to get popular listings")
		return
	}
	writeJSON(w, 200, map[string]any{"listing_ids": out})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
