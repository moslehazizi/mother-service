package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"mother-service/internal/provider"
	"mother-service/internal/repository"
	"mother-service/pkg"
	"time"
)

type FactorialService interface {
	Calculate(ctx context.Context, number *big.Int) (*big.Int, error)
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
	log.Println("initializing factorial service")

	return &factorialService{
		factorialRepo: factorialRepo,
		eventProducer: eventProducer,
		eventConsumer: eventConsumer,
		config:        cfg,
	}
}

func (service *factorialService) Calculate(ctx context.Context, number *big.Int) (*big.Int, error) {
	startTime := time.Now()
	log.Printf("calculating factorial for input: %s", number.String())

	// Delay injection: check if delay injection rate is configured
	if service.config != nil && service.config.Server.DelayInjectionRate > 0 {
		if pkg.RateDecision(service.config.Server.DelayInjectionRate) {
			minDelay := service.config.Server.DelayInjectionDurationMin
			maxDelay := service.config.Server.DelayInjectionDurationMax

			// If both are zero, ignore delay injection
			if minDelay == 0 && maxDelay == 0 {
				log.Printf("delay injection triggered but both min and max are zero, skipping delay for input: %s", number.String())
			} else {
				// If min == max ==> fixed delay
				// If min != max, sleep for a random duration between min and max
				minMs := minDelay.Milliseconds()
				maxMs := maxDelay.Milliseconds()
				randomMs := pkg.RandomNumberBetween(minMs, maxMs)
				delay := time.Duration(randomMs) * time.Millisecond
				log.Printf("delay injection triggered for input: %s, sleeping for %v (random between %v and %v)", number.String(), delay, minDelay, maxDelay)
				time.Sleep(delay)
			}
		}
	}

	// Error injection: check if error injection rate is configured
	if service.config != nil && service.config.Server.ErrorInjectionRate > 0 {
		if pkg.RateDecision(service.config.Server.ErrorInjectionRate) {
			log.Printf("error injection triggered for input: %s", number.String())

			return nil, pkg.ErrInternalServerError
		}
	}

	// Calculate factorial
	output, err := pkg.FactorialCalculatorWithBigInt(number)
	if err != nil {
		log.Printf("failed to calculate factorial for input '%s': %v", number.String(), err)

		return nil, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, err)
	}

	log.Printf("factorial calculated successfully: input=%s, output_length=%d digits", number.String(), len(output.String()))

	event := &entity.FactorialEvent{
		Input:  number,
		Output: output,
	}

	topic := service.config.Kafka.DatabaseTopic
	log.Printf("marshaling factorial event for topic: %s", topic)
	bts, err := json.Marshal(event)
	if err != nil {
		log.Printf("failed to marshal factorial event for input '%s': %v", number.String(), err)

		return nil, fmt.Errorf("failed to marshal event data: %w", err)
	}

	log.Printf("sending factorial event to topic: %s", topic)
	err = service.eventProducer.SendEvent(ctx, bts, topic)
	if err != nil {
		log.Printf("failed to send factorial event to topic '%s' for input '%s': %v", topic, number.String(), err)

		return nil, fmt.Errorf("%w: %w", pkg.ErrFailedToSendEventData, err)
	}
	log.Printf("successfully calculated and sent factorial event for input: %s", number.String())

	// Send live feed event if live feed topic is configured
	if service.config != nil && service.config.Kafka.LiveFeedTopic != "" {
		transactionDuration := time.Since(startTime).Milliseconds()
		liveFeedEvent := &entity.LiveFeedEvent{
			StartTransactionTime: startTime.UnixMilli(),
			Input:                number,
			Output:               output,
			TransactionDuration:  transactionDuration,
		}

		log.Printf("marshaling live feed event for topic: %s", service.config.Kafka.LiveFeedTopic)
		liveFeedBts, err := json.Marshal(liveFeedEvent)
		if err != nil {
			log.Printf("failed to marshal live feed event for input '%s': %v", number.String(), err)

			return nil, fmt.Errorf("failed to marshal live feed event data: %w", err)
		}

		log.Printf("sending live feed event to topic: %s", service.config.Kafka.LiveFeedTopic)
		err = service.eventProducer.SendEvent(ctx, liveFeedBts, service.config.Kafka.LiveFeedTopic)
		if err != nil {
			log.Printf("failed to send live feed event to topic '%s' for input '%s': %v", service.config.Kafka.LiveFeedTopic, number.String(), err)

			return nil, fmt.Errorf("failed to send live feed event: %w", err)
		}
		log.Printf("successfully sent live feed event for input: %s", number.String())
	}

	return output, nil
}

func (service *factorialService) StoreFactorialResult(ctx context.Context, msg []byte) error {
	log.Printf("storing factorial result, message size: %d bytes", len(msg))

	data := entity.FactorialEvent{}
	err := json.Unmarshal(msg, &data)
	if err != nil {
		log.Printf("failed to unmarshal factorial event message: %v", err)

		return fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, err)
	}

	factorial := &entity.Factorial{
		Input:  data.Input.String(),
		Output: data.Output.String(),
	}

	err = service.factorialRepo.Create(ctx, factorial)
	if err != nil {
		log.Printf("failed to store factorial result for input '%s': %v", factorial.Input, err)

		return fmt.Errorf("failed to store factorial result: %w", err)
	}

	log.Printf("successfully stored factorial result for input: %s", factorial.Input)

	return nil
}

func (service *factorialService) Consume(ctx context.Context, topic string, ch chan []byte) error {
	log.Printf("usecase: starting to consume messages from topic: %s", topic)
	err := service.eventConsumer.Consume(ctx, topic, ch)
	if err != nil {
		log.Printf("failed to consume messages from topic '%s': %v", topic, err)

		return fmt.Errorf("%w: %w", pkg.ErrFailedToConsumeData, err)
	}

	log.Printf("stopped consuming messages from topic: %s", topic)

	return nil
}
