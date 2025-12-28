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
)

type FactorialService interface {
	Calculate(ctx context.Context, number *big.Int) (*big.Int, error)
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

func (service *factorialService) Calculate(ctx context.Context, number *big.Int) (*big.Int, error) {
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
	err = service.eventProducer.SendEvent(ctx, bts, "factorial")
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
