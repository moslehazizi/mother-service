package jobs

import (
	"context"
	"fmt"
	"log"
	"mother-service/config"
	"mother-service/internal/provider"
	"mother-service/internal/repository/postgres"
	"mother-service/internal/usecase"
)

type CalculationConsumerJob struct {
	factorialUseCase usecase.FactorialService
}

func Serve(ctx context.Context, cfg *config.Config) error {
	db, err := postgres.OpenConnection(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("could not open postgres connection: %w", err)
	}
	repository := postgres.NewFactorialRepository(db)

	eventConsumer, err := provider.NewKafkaEventConsumer(ctx, cfg)
	if err != nil {
		return fmt.Errorf("could not create kafka event consumer: %w", err)
	}
	defer func() {
		err := eventConsumer.Close()
		if err != nil {
			log.Printf("could not close kafka event consumer: %v\n", err)
		}
	}()

	factorialService := usecase.NewFactorialService(repository, nil, eventConsumer, cfg)

	calculationConsumerJob := &CalculationConsumerJob{factorialService}
	factorialCha := make(chan []byte)
	calculationConsumerJob.RunCalculationConsumer(ctx, cfg.Kafka.DatabaseTopic, factorialCha)

	return nil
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
				log.Println("could not store factorial result", err)

				continue
			}
		}
	}
}
