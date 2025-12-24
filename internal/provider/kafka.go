package provider

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
)

type EventProducer interface {
	SendEvent(ctx context.Context, payload []byte, topic string) error
}

type kafkaEventProducer struct {
	writer *kafka.Writer
}

func (eventProducer *kafkaEventProducer) SendEvent(ctx context.Context, payload []byte, topic string) error {
	err := eventProducer.writer.WriteMessages(ctx,
		kafka.Message{
			Topic: topic,
			Value: payload,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to write messages: %w", err)
	}

	return nil
}

func NewKafkaEventProducer(writer *kafka.Writer) EventProducer {
	return &kafkaEventProducer{
		writer: writer,
	}
}
