package usecase

import (
	"context"
	"fmt"
	"mother-service/internal/repository"
	"mother-service/pkg"
)

type FactorialService interface {
	CalculateAndSave(ctx context.Context, number uint64) (uint64, error)
}

type factorialService struct {
	factorialRepo repository.FactorialRepository
}

func NewFactorialService(factorialRepo repository.FactorialRepository) FactorialService {
	return &factorialService{
		factorialRepo: factorialRepo,
	}
}

func (service *factorialService) CalculateAndSave(ctx context.Context, number uint64) (uint64, error) {
	// Calcaulate factorial
	output, err := pkg.CalculateFactorial(number)
	if err != nil {
		return 0, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, err)
	}

	return output, nil
}
