package provider

import (
	"context"
	"errors"
	"fmt"
	"mother-service/config"
	"mother-service/pkg/logger"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"go.uber.org/zap"
)

const (
	readMessageTimeout             = 15 * time.Second
	resetMessageTimeout            = 5 * time.Second
	consecutiveTimeoutsToReconnect = 3
)

type EventProducer interface {
	SendEvent(ctx context.Context, payload []byte, topic string) error
	Close() error
}

type kafkaEventProducer struct {
	writer *kafka.Writer
	cfg    *config.Config
}

func NewKafkaEventProducer(ctx context.Context, cfg *config.Config) (EventProducer, error) {
	logger.WithContext(ctx).Info("initializing Kafka event producer",
		zap.String("host", cfg.Kafka.Host),
		zap.Int("port", cfg.Kafka.Port),
		zap.String(logger.FieldOperation, "initialize_kafka_producer"),
	)
	var dialer *kafka.Dialer
	var transport *kafka.Transport
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		logger.WithContext(ctx).Info("configuring SASL authentication for Kafka producer")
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

		// create automatically topic if it doesn't exist
		_, err := dialer.DialLeader(ctx, "tcp", brokerAddr, cfg.Kafka.DatabaseTopic, 0)
		if err != nil {
			logger.WithContext(ctx).Error("failed to connect to Kafka broker with dialer",
				zap.Error(err),
				zap.String("broker", brokerAddr),
				zap.Int("port", cfg.Kafka.Port))

			return nil, fmt.Errorf("failed to connect to Kafka broker with dialer: %w", err)
		}

		_, err = dialer.DialContext(ctx, "tcp", brokerAddr)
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
		dialer = &kafka.Dialer{
			Timeout:   cfg.Kafka.DialerTimeout,
			DualStack: true,
		}
		logger.WithContext(ctx).Info("no authentication configured for Kafka producer")
	}

	kafkaWriter := &kafka.Writer{
		Addr:                   kafka.TCP(fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)),
		Balancer:               &kafka.Hash{},
		BatchTimeout:           cfg.Kafka.BatchTimeout,
		BatchSize:              cfg.Kafka.BatchSize,
		BatchBytes:             int64(cfg.Kafka.BatchBytes),
		AllowAutoTopicCreation: true,
		// MaxAttempts:            cfg.Kafka.MaxAttempts,
		// WriteTimeout:           cfg.Kafka.WriteTimeout,
	}

	if transport != nil {
		kafkaWriter.Transport = transport
	}

	logger.WithContext(ctx).Info("Kafka event producer initialized successfully",
		zap.String(logger.FieldOperation, "initialize_kafka_producer"),
	)

	// ******** check if kafka topic exist ********
	_, err := checkKafkaTopicExist(ctx, cfg.Kafka.DatabaseTopic, dialer, cfg)
	if err != nil {
		logger.WithContext(ctx).Error("failed to check kafka topic exist",
			zap.Error(err),
			zap.String("topic", cfg.Kafka.DatabaseTopic),
		)

		return nil, fmt.Errorf("could not check kafka topics: %w", err)
	}

	return &kafkaEventProducer{
		writer: kafkaWriter,
		cfg:    cfg,
	}, nil
}

func (eventProducer *kafkaEventProducer) SendEvent(ctx context.Context, payload []byte, topic string) error {
	logger.WithContext(ctx).Debug("sending event",
		zap.String(logger.FieldTopic, topic),
		zap.Int("payload_size", len(payload)),
		zap.String(logger.FieldOperation, "send_event"),
	)

	var err error
	for range eventProducer.cfg.Kafka.MaxAttempts {
		err = eventProducer.writer.WriteMessages(ctx,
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

			time.Sleep(eventProducer.cfg.Kafka.AttemptsSleepTime)

			continue
		}

		break
	}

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
	cfg    *config.Config
}

// newKafkaReader creates a new Kafka Reader for the consumer. Used at startup and when reconnecting after consecutive timeouts.
func newKafkaReader(ctx context.Context, cfg *config.Config) (*kafka.Reader, error) {
	var dialer *kafka.Dialer
	if cfg.Kafka.Username != "" && cfg.Kafka.Password != "" {
		mechanism := plain.Mechanism{
			Username: cfg.Kafka.Username,
			Password: cfg.Kafka.Password,
		}
		//nolint
		dialer = &kafka.Dialer{
			Timeout:       cfg.Kafka.DialerTimeout,
			DualStack:     true,
			SASLMechanism: mechanism,
		}
		brokerAddr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
		if _, err := dialer.DialContext(ctx, "tcp", brokerAddr); err != nil {
			return nil, fmt.Errorf("could not connect to kafka: %w", err)
		}
	} else {
		//nolint
		dialer = &kafka.Dialer{
			Timeout:   cfg.Kafka.DialerTimeout,
			DualStack: true,
		}
	}
	brokerAddr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	readerCfg := kafka.ReaderConfig{
		Brokers:  []string{brokerAddr},
		Topic:    cfg.Kafka.DatabaseTopic,
		MaxBytes: cfg.Kafka.MaxBytes,
		GroupID:  cfg.Kafka.ConsumerGroup,
	}
	//nolint
	if dialer != nil {
		readerCfg.Dialer = dialer
	}

	return kafka.NewReader(readerCfg), nil
}

func NewKafkaEventConsumer(ctx context.Context, cfg *config.Config) (EventConsumer, error) {
	logger.WithContext(ctx).Info("initializing Kafka event consumer",
		zap.String("host", cfg.Kafka.Host),
		zap.Int("port", cfg.Kafka.Port),
		zap.String(logger.FieldTopic, cfg.Kafka.DatabaseTopic),
		zap.String(logger.FieldOperation, "initialize_kafka_consumer"),
	)
	kafkaReader, err := newKafkaReader(ctx, cfg)
	if err != nil {
		return nil, err
	}
	logger.WithContext(ctx).Info("Kafka event consumer initialized successfully",
		zap.String(logger.FieldTopic, cfg.Kafka.DatabaseTopic),
		zap.String(logger.FieldOperation, "initialize_kafka_consumer"),
	)

	return &kafkaConsumer{
		reader: kafkaReader,
		cfg:    cfg,
	}, nil
}

//nolint:unused // Consume method is kept for future use
func (eventConsumer *kafkaConsumer) Consume(ctx context.Context, topic string, ch chan []byte) error {
	logger.WithContext(ctx).Info("starting to consume messages",
		zap.String(logger.FieldTopic, topic),
		zap.String(logger.FieldOperation, "consume_messages"),
	)
	consecutiveTimeouts := 0
	for {
		if ctx.Err() != nil {
			logger.WithContext(ctx).Info("consumption context cancelled",
				zap.String(logger.FieldTopic, topic),
			)
			//nolint
			return nil
		}
		readCtx, readCancel := context.WithTimeout(ctx, readMessageTimeout)
		m, err := eventConsumer.reader.ReadMessage(readCtx)
		readCancel()
		//nolint
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				consecutiveTimeouts++
				logger.WithContext(ctx).Debug("no message within timeout, retrying read",
					zap.String(logger.FieldTopic, topic),
					zap.Int("consecutive_timeouts", consecutiveTimeouts),
				)
				if consecutiveTimeouts >= consecutiveTimeoutsToReconnect {
					logger.WithContext(ctx).Info("recreating Kafka reader after consecutive timeouts (simulating restart)",
						zap.String(logger.FieldTopic, topic),
						zap.Int("consecutive_timeouts", consecutiveTimeouts),
					)
					_ = eventConsumer.reader.Close()
					for {
						newReader, newErr := newKafkaReader(ctx, eventConsumer.cfg)
						if newErr == nil {
							eventConsumer.reader = newReader
							consecutiveTimeouts = 0
							break
						}
						logger.WithContext(ctx).Error("failed to recreate Kafka reader, retrying",
							zap.Error(newErr),
							zap.String(logger.FieldTopic, topic),
						)
						if ctx.Err() != nil {
							//nolint
							return nil
						}
						select {
						case <-ctx.Done():
							return nil
						case <-time.After(resetMessageTimeout):
						}
					}
				}
			} else {
				consecutiveTimeouts = 0
				logger.WithContext(ctx).Error("error reading message from kafka",
					zap.Error(err),
					zap.String(logger.FieldTopic, topic),
				)
			}
			continue
		}
		consecutiveTimeouts = 0
		logger.WithContext(ctx).Debug("received message from kafka",
			zap.String(logger.FieldTopic, m.Topic),
			zap.Int(logger.FieldPartition, m.Partition),
			zap.Int64(logger.FieldOffset, m.Offset),
			zap.Int("message_size", len(m.Value)),
		)
		ch <- m.Value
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

func checkKafkaTopicExist(ctx context.Context, topic string, dialer *kafka.Dialer, cfg *config.Config) (bool, error) {
	addr := fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return false, fmt.Errorf("could not connect to kafka: %w", err)
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions()
	if err != nil {
		return false, fmt.Errorf("could not read partitions: %w", err)
	}

	topics := map[string]struct{}{}

	for _, p := range partitions {
		topics[p.Topic] = struct{}{}
	}

	for t := range topics {
		zap.L().Info("topic lists", zap.String("topic", t))
	}

	if _, ok := topics[topic]; ok {
		return true, nil
	}

	return false, nil
}
