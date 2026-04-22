package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"booking-event-system/internal/domain"
	"booking-event-system/pkg/logger"

	kafkago "github.com/segmentio/kafka-go"
)

type BookingUpdater interface {
	UpdateStatus(ctx context.Context, bookingID int64, status string) error
}

type Consumer struct {
	reader     *kafkago.Reader
	producer   *Producer
	mainTopic  string
	dlqTopic   string
	maxRetries int
}

func NewConsumer(brokers []string, topic, dlqTopic, groupID string, maxRetries int, producer *Producer) *Consumer {
	return &Consumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		producer:   producer,
		mainTopic:  topic,
		dlqTopic:   dlqTopic,
		maxRetries: maxRetries,
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

func (c *Consumer) Start(ctx context.Context, handler func(context.Context, domain.BookingEvent) error) error {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("read kafka message: %w", err)
		}
		var event domain.BookingEvent
		if err = json.Unmarshal(msg.Value, &event); err != nil {
			logger.Log.Warn("skip invalid kafka event")
			continue
		}
		if err = handler(ctx, event); err != nil {
			event.RetryCount++
			if event.RetryCount > c.maxRetries {
				payload, _ := json.Marshal(event)
				_ = c.producer.Publish(ctx, c.dlqTopic, payload)
				continue
			}
			time.Sleep(500 * time.Millisecond)
			payload, _ := json.Marshal(event)
			_ = c.producer.Publish(ctx, c.mainTopic, payload)
		}
	}
}
