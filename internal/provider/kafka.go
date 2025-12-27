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

// -------- EventConsumer ---------.
type EventConsumer interface {
	Consume(ctx context.Context, topic string, ch chan []byte) error
}

//nolint:unused // kafkaConsumer is kept for future use
type kafkaConsumer struct {
	reader *kafka.Reader
}

func NewKafkaEventConsumer(reader *kafka.Reader) EventConsumer {
	return &kafkaConsumer{
		reader: reader,
	}
}

//nolint:unused // Consume method is kept for future use
func (eventConsumer *kafkaConsumer) Consume(ctx context.Context, topic string, ch chan []byte) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			m, err := eventConsumer.reader.ReadMessage(ctx)
			if err != nil {
				return fmt.Errorf("failed to read message: %w", err)
			}
			// fmt.Printf("message at offset %d: %s = %s\n", m.Offset, string(m.Key), string(m.Value))
			ch <- m.Value
		}
	}
}
