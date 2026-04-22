# Booking Event System

Event-driven booking service for reserving time slots (rooms, properties, shared resources).

## Features

- REST API for creating, retrieving and cancelling bookings
- Conflict-safe booking flow (prevents double booking for the same slot)
- Idempotent booking requests via `Idempotency-Key`
- Rate limiting by client IP
- Cached popular listings endpoint
- Kafka-based event processing with retry and DLQ
- Saga-style compensation for failed payment events
- Structured logging with `zap`

## Tech Stack

- Go (`chi`, `pgx`, `kafka-go`, `go-redis`)
- PostgreSQL
- Redis
- Kafka + ZooKeeper
- Docker Compose

## Architecture

```text
Client -> HTTP API -> Service Layer
                    |-> PostgreSQL (bookings)
                    |-> Redis (lock/idempotency/ratelimit/cache)
                    |-> Kafka Producer (domain events)

Kafka Consumer -> event handling/saga -> PostgreSQL status updates
                                  \-> retry -> DLQ
```

## Event Model

Supported events:

- `booking_created`
- `payment_requested`
- `payment_processed`
- `payment_failed`
- `booking_cancelled`

Processing flow:

1. API receives `POST /api/v1/bookings`.
2. Service acquires a Redis lock for the slot.
3. Service checks slot conflicts in PostgreSQL and creates booking (`pending`).
4. Service publishes booking and payment events to Kafka.
5. Consumer handles payment result:
   - `payment_processed` -> booking `confirmed`
   - `payment_failed` -> booking `cancelled`

## API

- `GET /health`
- `POST /api/v1/bookings`
- `GET /api/v1/bookings/{id}`
- `POST /api/v1/bookings/{id}/cancel`
- `GET /api/v1/listings/popular`

### Example: Create Booking

```bash
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: c2adf8c5-1f2e-4f4f-9f12-21e89f100001" \
  -d '{"user_id":1,"listing_id":101,"start_date":"2026-05-01","end_date":"2026-05-05","guests":2}'
```

## Quick Start

```bash
docker compose up -d --build
```

Health check:

```bash
curl http://localhost:8080/health
```

## Postman

Import:

- `postman_collection.json`

Recommended checks:

- create booking -> `201`
- create booking for occupied slot -> `409`
- get booking by id -> `200` or `404`
- cancel booking -> `202`
- popular listings -> `200`

## Project Structure

```text
cmd/
  app/
    main.go

internal/
  app/
    app.go
  domain/
    booking.go
  service/
    booking_service.go
    interfaces.go
  repository/
    booking_repo.go
  infra/
    postgres/
    redis/
    kafka/
    lock/
    ratelimit/
    idempotency/
  transport/
    http/
      handler.go

pkg/
  logger/
```

## Development Notes

Potential next improvements:

- split payment processing into separate service
- add outbox pattern
- add OpenAPI/Swagger docs
- add integration tests with testcontainers
- add metrics and tracing

