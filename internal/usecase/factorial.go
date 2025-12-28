package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"mother-service/internal/domain/entity"
	"mother-service/internal/provider"
	"mother-service/internal/repository"
	"mother-service/pkg"

	"log"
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
}

func NewFactorialService(
	factorialRepo repository.FactorialRepository,
	eventProducer provider.EventProducer,
	eventConsumer provider.EventConsumer,
) FactorialService {
	return &factorialService{
		factorialRepo: factorialRepo,
		eventProducer: eventProducer,
		eventConsumer: eventConsumer,
	}
}

func (service *factorialService) Calculate(ctx context.Context, number *big.Int, topic string) (*big.Int, error) {
	// Calculate factorial
	output, err := pkg.FactorialCalculatorWithBigInt(number)
	if err != nil {
		return nil, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, err)
	}

	event := &entity.FactorialEvent{
		Input:  number,
		Output: output,
	}

	bts, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal event data: %w", err)
	}

	// TODO: read topic from config
	log.Println("API called", string(bts))
	err = service.eventProducer.SendEvent(ctx, bts, topic)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", pkg.ErrFailedToSendEventData, err)
	}

	return output, nil
}

func (service *factorialService) StoreFactorialResult(ctx context.Context, msg []byte) error {
	data := entity.FactorialEvent{}
	err := json.Unmarshal(msg, &data)
	if err != nil {
		return fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, err)
	}

	factorial := &entity.Factorial{
		Input:  data.Input.String(),
		Output: data.Output.String(),
	}

	err = service.factorialRepo.Create(ctx, factorial)
	if err != nil {
		return fmt.Errorf("failed to store factorial result: %w", err)
	}

	return nil
}

func (service *factorialService) Consume(ctx context.Context, topic string, ch chan []byte) error {
	err := service.eventConsumer.Consume(ctx, topic, ch)
	if err != nil {
		return fmt.Errorf("%w: %w", pkg.ErrFailedToConsumeData, err)
	}

	return nil
}
