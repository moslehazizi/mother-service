package jobs

import (
	"context"
	"mother-service/internal/provider"
	"mother-service/internal/usecase"
)

func NewCalculationConsumerJob(factorialUsecase usecase.FactorialService, eventConsumer provider.EventConsumer) *CalculationConsumerJob {
	return &CalculationConsumerJob{
		factorialUsecase: factorialUsecase,
		eventConsumer:    eventConsumer,
	}
}

type CalculationConsumerJob struct {
	factorialUsecase usecase.FactorialService
	eventConsumer    provider.EventConsumer
}

func (j *CalculationConsumerJob) RunCalculationConsumer(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			factorialCh := make(chan []byte)
			factorialTopic := "factorial"

			err := j.eventConsumer.Consume(ctx, factorialTopic, factorialCh)
			if err != nil {
				return
			}
			
			err = j.factorialUsecase.StoreFactorialResult(ctx, []byte("sample"))
			if err != nil {
				return
			}
		}
	}
}
