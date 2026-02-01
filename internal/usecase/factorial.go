package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"mother-service/internal/provider"
	"mother-service/internal/repository"
	"mother-service/pkg"
	"mother-service/pkg/logger"
	"time"

	"go.uber.org/zap"
)

type FactorialService interface {
	Calculate(ctx context.Context, number *big.Int) (*big.Int, error)
	SendLiveFeedEvent(ctx context.Context, inputNumber, outputNumber string, httpStatusCode int, startTime time.Time, testServiceId string) error
	StoreFactorialResult(ctx context.Context, msg []byte) error
	Consume(ctx context.Context, topic string, ch chan []byte) error
}

type factorialService struct {
	factorialRepo repository.FactorialRepository
	eventProducer provider.EventProducer
	eventConsumer provider.EventConsumer
	config        *config.Config
}

func NewFactorialService(
	factorialRepo repository.FactorialRepository,
	eventProducer provider.EventProducer,
	eventConsumer provider.EventConsumer,
	cfg *config.Config,
) FactorialService {
	zap.L().Info("initializing factorial service",
		zap.String(logger.FieldOperation, "initialize_service"),
	)

	return &factorialService{
		factorialRepo: factorialRepo,
		eventProducer: eventProducer,
		eventConsumer: eventConsumer,
		config:        cfg,
	}
}

func (service *factorialService) Calculate(ctx context.Context, number *big.Int) (*big.Int, error) {
	logger.WithContext(ctx).Info("calculating factorial",
		zap.String(logger.FieldOperation, "calculate_factorial"),
		zap.String("input", number.String()),
	)

	// Delay injection: check if delay injection rate is configured
	if service.config != nil && service.config.Server.DelayInjectionRate > 0 {
		if pkg.RateDecision(service.config.Server.DelayInjectionRate) {
			minDelay := service.config.Server.DelayInjectionDurationMin
			maxDelay := service.config.Server.DelayInjectionDurationMax

			// If both are zero, ignore delay injection
			if minDelay == 0 && maxDelay == 0 {
				logger.WithContext(ctx).Warn("delay injection triggered but both min and max are zero, skipping delay",
					zap.String("input", number.String()),
				)
			} else {
				// If min == max ==> fixed delay
				// If min != max, sleep for a random duration between min and max
				minMs := minDelay.Milliseconds()
				maxMs := maxDelay.Milliseconds()
				randomMs := pkg.RandomNumberBetween(minMs, maxMs)
				delay := time.Duration(randomMs) * time.Millisecond
				logger.WithContext(ctx).Info("delay injection triggered",
					zap.String("input", number.String()),
					zap.Int64("delay_ms", delay.Milliseconds()),
					zap.Int64("min_delay_ms", minDelay.Milliseconds()),
					zap.Int64("max_delay_ms", maxDelay.Milliseconds()),
					zap.String(logger.FieldOperation, "delay_injection"),
				)
				time.Sleep(delay)
			}
		}
	}

	// Error injection: check if error injection rate is configured
	if service.config != nil && service.config.Server.ErrorInjectionRate > 0 {
		if pkg.RateDecision(service.config.Server.ErrorInjectionRate) {
			logger.WithContext(ctx).Warn("error injection triggered",
				zap.String("input", number.String()),
			)

			return nil, pkg.ErrInternalServerError
		}
	}

	// Calculate factorial
	output, err := pkg.FactorialCalculatorWithBigInt(number)
	if err != nil {
		logger.WithContext(ctx).Error("failed to calculate factorial",
			zap.Error(err),
			zap.String("input", number.String()),
			zap.String(logger.FieldOperation, "calculate_factorial"),
		)

		return nil, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, err)
	}

	logger.WithContext(ctx).Info("factorial calculated successfully",
		zap.String("input", number.String()),
		zap.Int("output_length", len(output.String())),
		zap.String(logger.FieldOperation, "calculate_factorial"),
	)

	event := &entity.FactorialEvent{
		Input:  number,
		Output: output,
	}

	topic := service.config.Kafka.DatabaseTopic
	logger.WithContext(ctx).Debug("marshaling factorial event",
		zap.String(logger.FieldTopic, topic),
		zap.String("input", number.String()),
	)
	bts, err := json.Marshal(event)
	if err != nil {
		logger.WithContext(ctx).Error("failed to marshal factorial event",
			zap.Error(err),
			zap.String("input", number.String()),
			zap.String(logger.FieldTopic, topic),
		)

		return nil, fmt.Errorf("failed to marshal event data: %w", err)
	}

	logger.WithContext(ctx).Debug("sending factorial event",
		zap.String(logger.FieldTopic, topic),
		zap.Int("payload_size", len(bts)),
	)
	err = service.eventProducer.SendEvent(ctx, bts, topic)
	if err != nil {
		logger.WithContext(ctx).Error("failed to send factorial event",
			zap.Error(err),
			zap.String(logger.FieldTopic, topic),
			zap.String("input", number.String()),
		)

		return nil, fmt.Errorf("%w: %w", pkg.ErrFailedToSendEventData, err)
	}
	logger.WithContext(ctx).Info("successfully calculated and sent factorial event",
		zap.String("input", number.String()),
		zap.String(logger.FieldTopic, topic),
	)

	return output, nil
}

func (service *factorialService) SendLiveFeedEvent(ctx context.Context, inputNumber, outputNumber string, httpStatusCode int, startTime time.Time, testServiceId string) error {
	// Send live feed event if live feed topic is configured
	if service.config != nil && service.config.Kafka.LiveFeedTopic != "" {
		transactionDuration := time.Since(startTime).Milliseconds()
		liveFeedEvent := &entity.LiveFeedEvent{
			ServiceId:            service.config.Server.ServiceId,
			TestServiceId:        testServiceId,
			StartTransactionTime: startTime.UnixMilli(),
			Input:                inputNumber,
			Message:              outputNumber,
			HttpStatusCode:       httpStatusCode,
			TransactionDuration:  transactionDuration,
		}

		logger.WithContext(ctx).Debug("marshaling live feed event",
			zap.String(logger.FieldTopic, service.config.Kafka.LiveFeedTopic),
			zap.String("input", inputNumber),
		)
		liveFeedBts, err := json.Marshal(liveFeedEvent)
		if err != nil {
			logger.WithContext(ctx).Error("failed to marshal live feed event",
				zap.Error(err),
				zap.String("input", inputNumber),
				zap.String(logger.FieldTopic, service.config.Kafka.LiveFeedTopic),
			)

			return fmt.Errorf("failed to marshal live feed event data: %w", err)
		}

		logger.WithContext(ctx).Debug("sending live feed event",
			zap.String(logger.FieldTopic, service.config.Kafka.LiveFeedTopic),
			zap.Int("payload_size", len(liveFeedBts)),
		)
		err = service.eventProducer.SendEvent(ctx, liveFeedBts, service.config.Kafka.LiveFeedTopic)
		if err != nil {
			logger.WithContext(ctx).Error("failed to send live feed event",
				zap.Error(err),
				zap.String(logger.FieldTopic, service.config.Kafka.LiveFeedTopic),
				zap.String("input", inputNumber),
			)

			return fmt.Errorf("failed to send live feed event: %w", err)
		}
		logger.WithContext(ctx).Info("successfully sent live feed event",
			zap.String("input", inputNumber),
			zap.String(logger.FieldTopic, service.config.Kafka.LiveFeedTopic),
			zap.Int64(logger.FieldDuration, transactionDuration),
		)
	}

	return nil
}

func (service *factorialService) StoreFactorialResult(ctx context.Context, msg []byte) error {
	logger.WithContext(ctx).Debug("storing factorial result",
		zap.Int("message_size", len(msg)),
		zap.String(logger.FieldOperation, "store_factorial_result"),
	)

	data := entity.FactorialEvent{}
	err := json.Unmarshal(msg, &data)
	if err != nil {
		logger.WithContext(ctx).Error("failed to unmarshal factorial event message",
			zap.Error(err),
			zap.String(logger.FieldOperation, "store_factorial_result"),
		)

		return fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, err)
	}

	factorial := &entity.Factorial{
		Input:  data.Input.String(),
		Output: data.Output.String(),
	}

	err = service.factorialRepo.Create(ctx, factorial)
	if err != nil {
		logger.WithContext(ctx).Error("failed to store factorial result",
			zap.Error(err),
			zap.String("input", factorial.Input),
			zap.String(logger.FieldOperation, "store_factorial_result"),
		)

		return fmt.Errorf("failed to store factorial result: %w", err)
	}

	return nil
}

func (service *factorialService) Consume(ctx context.Context, topic string, ch chan []byte) error {
	logger.WithContext(ctx).Info("starting to consume messages",
		zap.String(logger.FieldTopic, topic),
		zap.String(logger.FieldOperation, "consume_messages"),
	)
	err := service.eventConsumer.Consume(ctx, topic, ch)
	if err != nil {
		logger.WithContext(ctx).Error("failed to consume messages",
			zap.Error(err),
			zap.String(logger.FieldTopic, topic),
			zap.String(logger.FieldOperation, "consume_messages"),
		)

		return fmt.Errorf("%w: %w", pkg.ErrFailedToConsumeData, err)
	}

	logger.WithContext(ctx).Info("stopped consuming messages",
		zap.String(logger.FieldTopic, topic),
		zap.String(logger.FieldOperation, "consume_messages"),
	)

	return nil
}
