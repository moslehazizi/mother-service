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
)

type FactorialService interface {
	Calculate(ctx context.Context, number *big.Int, topic string) (*big.Int, error)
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

func (service *factorialService) Calculate(ctx context.Context, number *big.Int, topic string) (*big.Int, error) {
	log.Printf("calculating factorial for input: %s", number.String())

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
