package kafka

import (
	"context"
	"fmt"

	kafkago "github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafkago.Writer
}

func NewProducer(brokers []string) *Producer {
	return &Producer{
		writer: &kafkago.Writer{
			Addr:     kafkago.TCP(brokers...),
			Balancer: &kafkago.LeastBytes{},
		},
	}
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

func (p *Producer) Publish(ctx context.Context, topic string, msg []byte) error {
	message := kafkago.Message{Topic: topic, Value: msg}
	if err := p.writer.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("publish kafka message: %w", err)
	}
	return nil
}
