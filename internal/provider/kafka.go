package provider

import (
	"context"
	"fmt"
	"mother-service/config"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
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

func NewKafkaEventProducer(ctx context.Context, cfg *config.Config) (EventProducer, error) {
	var transport *kafka.Transport
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		mechanism := plain.Mechanism{
			Username: cfg.Kafka.Username,
			Password: cfg.Kafka.Password,
		}

		dialer := &kafka.Dialer{
			Timeout:       cfg.Kafka.DialerTimeout,
			DualStack:     true,
			SASLMechanism: mechanism,
		}
		_, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port))
		if err != nil {
			return nil, fmt.Errorf("could not connect to kafka: %w", err)
		}

		transport = &kafka.Transport{
			SASL: mechanism,
		}
	}

	kafkaWriter := &kafka.Writer{
		Addr:      kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
		Balancer:  &kafka.Hash{},
		Transport: transport,
	}

	// TODO: close it in gracefully shutdown
	// defer func() {
	//	err := kafkaWriter.Close()
	//	log.Println("kafka writer close error:", err)
	// }()

	return &kafkaEventProducer{
		writer: kafkaWriter,
	}, nil
}

// -------- EventConsumer ---------.
type EventConsumer interface {
	Consume(ctx context.Context, topic string, ch chan []byte) error
}

//nolint:unused // kafkaConsumer is kept for future use
type kafkaConsumer struct {
	reader *kafka.Reader
}

func NewKafkaEventConsumer(ctx context.Context, cfg *config.Config) (EventConsumer, error) {
	var dialer *kafka.Dialer
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		mechanism := plain.Mechanism{
			Username: cfg.Kafka.Username,
			Password: cfg.Kafka.Password,
		}

		dialer = &kafka.Dialer{
			Timeout:       cfg.Kafka.DialerTimeout,
			DualStack:     true,
			SASLMechanism: mechanism,
		}
		_, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port))
		if err != nil {
			return nil, fmt.Errorf("could not connect to kafka: %w", err)
		}
	}

	kafkaReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)},
		Topic:     cfg.Kafka.DatabaseTopic,
		Partition: 0,
		MaxBytes:  cfg.Kafka.MaxBytes,
		Dialer:    dialer,
	})

	// TODO: close it in gracefully shutdown
	// defer func() {
	//	err := kafkaReader.Close()
	//	log.Println("kafka writer close error:", err)
	// }()

	return &kafkaConsumer{
		reader: kafkaReader,
	}, nil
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
