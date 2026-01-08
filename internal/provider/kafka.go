package provider

import (
	"context"
	"fmt"
	"mother-service/config"
	"mother-service/pkg/logger"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"go.uber.org/zap"
)

type EventProducer interface {
	SendEvent(ctx context.Context, payload []byte, topic string) error
	Close() error
}

type kafkaEventProducer struct {
	writer *kafka.Writer
}

func NewKafkaEventProducer(ctx context.Context, cfg *config.Config) (EventProducer, error) {
	logger.WithContext(ctx).Info("initializing Kafka event producer",
		zap.String("host", cfg.Kafka.Host),
		zap.Int("port", cfg.Kafka.Port),
		zap.String(logger.FieldOperation, "initialize_kafka_producer"),
	)

	var transport *kafka.Transport
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		logger.WithContext(ctx).Info("configuring SASL authentication for Kafka producer")
		mechanism := plain.Mechanism{
			Username: cfg.Kafka.Username,
			Password: cfg.Kafka.Password,
		}

		dialer := &kafka.Dialer{
			Timeout:       cfg.Kafka.DialerTimeout,
			DualStack:     true,
			SASLMechanism: mechanism,
		}

		brokerAddr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
		logger.WithContext(ctx).Info("connecting to Kafka broker",
			zap.String("broker", brokerAddr),
		)
		_, err := dialer.DialContext(ctx, "tcp", brokerAddr)
		if err != nil {
			logger.WithContext(ctx).Error("failed to connect to Kafka broker",
				zap.Error(err),
				zap.String("broker", brokerAddr),
			)

			return nil, fmt.Errorf("could not connect to kafka: %w", err)
		}
		logger.WithContext(ctx).Info("successfully connected to Kafka broker",
			zap.String("broker", brokerAddr),
		)

		transport = &kafka.Transport{
			SASL: mechanism,
		}
	} else {
		logger.WithContext(ctx).Info("no authentication configured for Kafka producer")
	}

	kafkaWriter := &kafka.Writer{
		Addr:         kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
		Balancer:     &kafka.Hash{},
		BatchTimeout: cfg.Kafka.BatchTimeout,
		BatchSize:    cfg.Kafka.BatchSize,
		BatchBytes:   int64(cfg.Kafka.BatchBytes),
	}

	if transport != nil {
		kafkaWriter.Transport = transport
	}

	logger.WithContext(ctx).Info("Kafka event producer initialized successfully",
		zap.String(logger.FieldOperation, "initialize_kafka_producer"),
	)

	return &kafkaEventProducer{
		writer: kafkaWriter,
	}, nil
}

func (eventProducer *kafkaEventProducer) SendEvent(ctx context.Context, payload []byte, topic string) error {
	logger.WithContext(ctx).Debug("sending event",
		zap.String(logger.FieldTopic, topic),
		zap.Int("payload_size", len(payload)),
		zap.String(logger.FieldOperation, "send_event"),
	)

	err := eventProducer.writer.WriteMessages(ctx,
		kafka.Message{
			Topic: topic,
			Value: payload,
		},
	)

	if err != nil {
		logger.WithContext(ctx).Error("failed to send event",
			zap.Error(err),
			zap.String(logger.FieldTopic, topic),
			zap.String(logger.FieldOperation, "send_event"),
		)

		return fmt.Errorf("failed to write messages: %w", err)
	}

	logger.WithContext(ctx).Debug("successfully sent event",
		zap.String(logger.FieldTopic, topic),
		zap.String(logger.FieldOperation, "send_event"),
	)

	return nil
}

func (eventProducer *kafkaEventProducer) Close() error {
	zap.L().Info("closing Kafka producer",
		zap.String(logger.FieldOperation, "close_kafka_producer"),
	)
	err := eventProducer.writer.Close()
	if err != nil {
		zap.L().Error("error closing Kafka producer",
			zap.Error(err),
			zap.String(logger.FieldOperation, "close_kafka_producer"),
		)

		return fmt.Errorf("%w", err)
	}
	zap.L().Info("Kafka producer closed successfully",
		zap.String(logger.FieldOperation, "close_kafka_producer"),
	)

	return nil
}

// -------- EventConsumer ---------.
type EventConsumer interface {
	Consume(ctx context.Context, topic string, ch chan []byte) error
	Close() error
}

//nolint:unused // kafkaConsumer is kept for future use
type kafkaConsumer struct {
	reader *kafka.Reader
}

func NewKafkaEventConsumer(ctx context.Context, cfg *config.Config) (EventConsumer, error) {
	logger.WithContext(ctx).Info("initializing Kafka event consumer",
		zap.String("host", cfg.Kafka.Host),
		zap.Int("port", cfg.Kafka.Port),
		zap.String(logger.FieldTopic, cfg.Kafka.DatabaseTopic),
		zap.String(logger.FieldOperation, "initialize_kafka_consumer"),
	)

	var dialer *kafka.Dialer
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		logger.WithContext(ctx).Info("configuring SASL authentication for Kafka consumer")
		mechanism := plain.Mechanism{
			Username: cfg.Kafka.Username,
			Password: cfg.Kafka.Password,
		}

		dialer = &kafka.Dialer{
			Timeout:       cfg.Kafka.DialerTimeout,
			DualStack:     true,
			SASLMechanism: mechanism,
		}

		brokerAddr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
		logger.WithContext(ctx).Info("connecting to Kafka broker",
			zap.String("broker", brokerAddr),
		)
		_, err := dialer.DialContext(ctx, "tcp", brokerAddr)
		if err != nil {
			logger.WithContext(ctx).Error("failed to connect to Kafka broker",
				zap.Error(err),
				zap.String("broker", brokerAddr),
			)

			return nil, fmt.Errorf("could not connect to kafka: %w", err)
		}
		logger.WithContext(ctx).Info("successfully connected to Kafka broker",
			zap.String("broker", brokerAddr),
		)
	} else {
		logger.WithContext(ctx).Info("no authentication configured for Kafka consumer")
	}

	brokerAddr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	readerCfg := kafka.ReaderConfig{
		Brokers:  []string{brokerAddr},
		Topic:    cfg.Kafka.DatabaseTopic,
		MaxBytes: cfg.Kafka.MaxBytes,
		GroupID:  cfg.Kafka.ConsumerGroup,
	}
	if dialer != nil {
		readerCfg.Dialer = dialer
	}
	kafkaReader := kafka.NewReader(readerCfg)
	logger.WithContext(ctx).Info("Kafka event consumer initialized successfully",
		zap.String(logger.FieldTopic, cfg.Kafka.DatabaseTopic),
		zap.String(logger.FieldOperation, "initialize_kafka_consumer"),
	)

	return &kafkaConsumer{
		reader: kafkaReader,
	}, nil
}

//nolint:unused // Consume method is kept for future use
func (eventConsumer *kafkaConsumer) Consume(ctx context.Context, topic string, ch chan []byte) error {
	logger.WithContext(ctx).Info("starting to consume messages",
		zap.String(logger.FieldTopic, topic),
		zap.String(logger.FieldOperation, "consume_messages"),
	)
	for {
		select {
		case <-ctx.Done():
			logger.WithContext(ctx).Info("consumption context cancelled",
				zap.String(logger.FieldTopic, topic),
			)

			return nil
		default:
			m, err := eventConsumer.reader.ReadMessage(ctx)
			if err != nil {
				logger.WithContext(ctx).Error("error reading message from kafka",
					zap.Error(err),
					zap.String(logger.FieldTopic, topic),
				)

				continue
			}
			logger.WithContext(ctx).Debug("received message from kafka",
				zap.String(logger.FieldTopic, m.Topic),
				zap.Int(logger.FieldPartition, m.Partition),
				zap.Int64(logger.FieldOffset, m.Offset),
				zap.Int("message_size", len(m.Value)),
			)
			ch <- m.Value
		}
	}
}

func (eventConsumer *kafkaConsumer) Close() error {
	zap.L().Info("closing Kafka consumer",
		zap.String(logger.FieldOperation, "close_kafka_consumer"),
	)
	err := eventConsumer.reader.Close()
	if err != nil {
		zap.L().Error("error closing Kafka consumer",
			zap.Error(err),
			zap.String(logger.FieldOperation, "close_kafka_consumer"),
		)

		return fmt.Errorf("%w", err)
	}
	zap.L().Info("Kafka consumer closed successfully",
		zap.String(logger.FieldOperation, "close_kafka_consumer"),
	)

	return nil
}
