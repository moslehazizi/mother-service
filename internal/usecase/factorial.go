package usecase

import (
	"context"
	"mother-service/internal/repository"
)

type FactorialService interface {
	Calculate(ctx context.Context, number uint16) (result int64, err error)
	Save(ctx context.Context, number int64) error
}

type factorialService struct {
	factorialRepo repository.FactorialRepository
}

func NewFactorialService(factorialRepo repository.FactorialRepository) FactorialService {
	return &factorialService{
		factorialRepo: factorialRepo,
	}
}

func (service *factorialService) Calculate(ctx context.Context, number uint16) (result int64, err error) {
	return 1, nil
}

func (service *factorialService) Save(ctx context.Context, number int64) error {
	return nil
}