package usecase

import (
	"context"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository"
	"mother-service/pkg"
)

type FactorialService interface {
	CaculateAndSave(ctx context.Context, number uint) (uint, error)
}

type factorialService struct {
	factorialRepo repository.FactorialRepository
}

func NewFactorialService(factorialRepo repository.FactorialRepository) FactorialService {
	return &factorialService{
		factorialRepo: factorialRepo,
	}
}

func (service *factorialService) CaculateAndSave(ctx context.Context, number uint) (uint, error) {
	// Calcaulate factorial
	output, err := pkg.CalculateFactorial(number)
	if err != nil {
		return 0, err
	}

	// save to repository
	factorialEnt := &entity.Factorial{
		Input:  number,
		Output: output,
	}

	return output, nil
	// TODO: Save to Repo later
	err = service.factorialRepo.Create(ctx, factorialEnt)
	if err != nil {
		return 0, err
	}

	return output, nil
}
