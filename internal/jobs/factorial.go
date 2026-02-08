package jobs

import (
	"context"
	"fmt"
	"mother-service/config"
	"mother-service/internal/provider"
	"mother-service/internal/repository/postgres"
	"mother-service/internal/usecase"
	psql "mother-service/pkg/database/postgres"
	"mother-service/pkg/logger"

	"go.uber.org/zap"
)

type CalculationConsumerJob struct {
	factorialUseCase usecase.FactorialService
}

func Serve(ctx context.Context, cfg *config.Config) error {
	db, err := psql.New(&psql.DatabaseConfig{
		Host:               cfg.Postgres.Host,
		Port:               cfg.Postgres.Port,
		User:               cfg.Postgres.User,
		Password:           cfg.Postgres.Password,
		Database:           cfg.Postgres.Database,
		MaxOpenConnections: cfg.Postgres.MaxOpenConnection,
		LogLevel:           psql.Silent,
	})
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
			zap.L().Error("could not close kafka event consumer",
				zap.Error(err),
				zap.String(logger.FieldOperation, "close_kafka_consumer"),
			)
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
				logger.WithContext(ctx).Error("could not store factorial result",
					zap.Error(err),
					zap.String(logger.FieldOperation, "store_factorial_result"),
				)

				continue
			}
		}
	}
}
