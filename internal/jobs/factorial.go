package jobs

import (
	"context"
	"fmt"
	"mother-service/config"
	"mother-service/internal/provider"
	"mother-service/internal/repository/postgres"
	"mother-service/internal/usecase"
)

func Serve(ctx context.Context, cfg *config.Config) (usecase.FactorialService, error) {
	db, err := postgres.OpenConnection(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("could not connect to postgres: %w", err)
	}
	repository := postgres.NewFactorialRepository(db)

	eventConsumer, err := provider.NewKafkaEventConsumer(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("could not create kafka event consumer: %w", err)
	}

	factorialService := usecase.NewFactorialService(repository, nil, eventConsumer)

	return factorialService, nil
}

func NewCalculationConsumerJob(factorialUseCase usecase.FactorialService) *CalculationConsumerJob {
	return &CalculationConsumerJob{
		factorialUseCase: factorialUseCase,
	}
}

type CalculationConsumerJob struct {
	factorialUseCase usecase.FactorialService
}

func (j *CalculationConsumerJob) RunCalculationConsumer(ctx context.Context, topic string, ch chan []byte) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		err := j.factorialUseCase.Consume(ctx, topic, ch)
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
			err := j.factorialUseCase.StoreFactorialResult(ctx, data)
			if err != nil {
				cancel()

				return
			}
		}
	}
}
