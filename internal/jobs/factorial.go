package jobs

import (
	"context"
	"mother-service/internal/usecase"
)

func NewCalculationConsumerJob(factorialUsecase usecase.FactorialService) *CalculationConsumerJob {
	return &CalculationConsumerJob{
		factorialUsecase: factorialUsecase,
	}
}

type CalculationConsumerJob struct {
	factorialUsecase usecase.FactorialService
}

func (j *CalculationConsumerJob) RunCalculationConsumer(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:

		}
	}
}
