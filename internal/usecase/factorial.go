package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"mother-service/internal/domain/entity"
	"mother-service/internal/provider"
	"mother-service/internal/repository"
	"mother-service/pkg"
)

type FactorialService interface {
	Calculate(ctx context.Context, number uint64) (uint64, error)
	StoreFactorialResult(ctx context.Context, msg []byte) error
}

type factorialService struct {
	factorialRepo repository.FactorialRepository
	eventProducer provider.EventProducer
}

func NewFactorialService(factorialRepo repository.FactorialRepository,
	eventProducer provider.EventProducer) FactorialService {
	return &factorialService{
		factorialRepo: factorialRepo,
		eventProducer: eventProducer,
	}
}

func (service *factorialService) Calculate(ctx context.Context, number uint64) (uint64, error) {
	// Calculate factorial
	output, err := pkg.CalculateFactorial(number)
	if err != nil {
		return 0, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, err)
	}

	event := &entity.FactorialEvent{
		Input:  number,
		Output: output,
	}

	bts, err := json.Marshal(event)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal event data: %w", err)
	}

	// TODO: read topic from config
	err = service.eventProducer.SendEvent(ctx, bts, "factorial")
	if err != nil {
		return 0, fmt.Errorf("%w: %w", pkg.ErrFailedToSendEventData, err)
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
		Input:  data.Input,
		Output: data.Output,
	}

	err = service.factorialRepo.Create(ctx, factorial)
	if err != nil {
		return fmt.Errorf("failed to store factorial result: %w", err)
	}

	return nil
}
