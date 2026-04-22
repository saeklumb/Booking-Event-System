package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"booking-event-system/internal/config"
	"booking-event-system/internal/domain"
	"booking-event-system/internal/infra/idempotency"
	infraKafka "booking-event-system/internal/infra/kafka"
	"booking-event-system/internal/infra/lock"
	infraPostgres "booking-event-system/internal/infra/postgres"
	"booking-event-system/internal/infra/ratelimit"
	redisinfra "booking-event-system/internal/infra/redis"
	"booking-event-system/internal/migrations"
	"booking-event-system/internal/service"
	httptransport "booking-event-system/internal/transport/http"
	"booking-event-system/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	cfg      config.Config
	server   *http.Server
	pool     *pgxpool.Pool
	redis    interface{ Close() error }
	producer *infraKafka.Producer
	consumer *infraKafka.Consumer
	svc      *service.BookingService
}

func New() (*App, error) {
	cfg := config.Load()
	logger.Init()

	if err := migrations.Run(cfg.PostgresDSN); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	rdb := redisinfra.NewClient(cfg)
	if err = rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	repo := infraPostgres.NewBookingRepo(pool)
	locker := lock.New(rdb)
	idem := idempotency.New(rdb)
	limiter := ratelimit.New(rdb)
	cache := redisinfra.NewCache(rdb)

	producer := infraKafka.NewProducer(cfg.KafkaBrokers)
	svc := service.NewBookingService(repo, locker, idem, limiter, cache, producer, cfg.KafkaTopic, cfg.IdempotencyTTL, cfg.RateLimitPerMin)
	consumer := infraKafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaDLQTopic, cfg.KafkaGroup, cfg.MaxKafkaRetries, producer)

	handler := httptransport.NewHandler(svc)
	server := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: handler.Router(),
	}

	return &App{
		cfg:      cfg,
		server:   server,
		pool:     pool,
		redis:    rdb,
		producer: producer,
		consumer: consumer,
		svc:      svc,
	}, nil
}

func (a *App) Run() error {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	go func() {
		if err := a.consumer.Start(ctx, a.handleEvent); err != nil {
			logger.Log.Error("consumer stopped")
		}
	}()

	logger.Log.Info("booking api started")
	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("start http server: %w", err)
	}
	return nil
}

func (a *App) handleEvent(ctx context.Context, event domain.BookingEvent) error {
	stepCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	switch event.EventType {
	case domain.BookingCreated:
		return a.svc.UpdateStatus(stepCtx, event.BookingID, "pending")
	case domain.PaymentRequested:
		next := domain.PaymentProcessed
		if event.ShouldFail {
			next = domain.PaymentFailed
		}
		event.EventType = next
		payload, _ := json.Marshal(event)
		return a.producer.Publish(stepCtx, a.cfg.KafkaTopic, payload)
	case domain.PaymentProcessed:
		return a.svc.UpdateStatus(stepCtx, event.BookingID, "confirmed")
	case domain.PaymentFailed:
		return a.svc.UpdateStatus(stepCtx, event.BookingID, "cancelled")
	case domain.BookingCancelled:
		return a.svc.UpdateStatus(stepCtx, event.BookingID, "cancelled")
	default:
		return nil
	}
}
