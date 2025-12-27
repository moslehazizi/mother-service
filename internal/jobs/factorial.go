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

func (j *CalculationConsumerJob) RunCalculationConsumer(ctx context.Context, ch chan []byte) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		factorialTopic := "factorial"
		err := j.eventConsumer.Consume(ctx, factorialTopic, ch)
		if err != nil {
			cancel()
			return
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case data := <-ch:
			err := j.factorialUsecase.StoreFactorialResult(ctx, data)
			if err != nil {
				cancel()
				return
			}
		}
	}
}
