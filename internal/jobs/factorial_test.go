package jobs

import (
	"context"
	"errors"
	"fmt"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg"
	"testing"
	"time"

	consumermocks "mother-service/internal/provider/mocks"

	"github.com/stretchr/testify/mock"
)

func TestRunCalculationConsumer(t *testing.T) {
	t.Run("failed case - failed to consume from kafka", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
		defer cancel()

		factorialCha := make(chan []byte)

		factorialService := new(mocks.FactorialService)
		kafkaConsumer := new(consumermocks.KafkaMock)

		j := NewCalculationConsumerJob(factorialService, kafkaConsumer)

		kafkaConsumer.On("Consume", mock.Anything, "factorial", factorialCha).Return(fmt.Errorf("failed to consume data"))

		j.RunCalculationConsumer(ctx)

		kafkaConsumer.AssertCalled(t, "Consume", mock.Anything, "factorial", factorialCha)
	})

	t.Run("failed case - store factorial result", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
		defer cancel()

		factorialCha := make(chan []byte)

		factorialService := new(mocks.FactorialService)
		kafkaConsumer := new(consumermocks.KafkaMock)

		j := NewCalculationConsumerJob(factorialService, kafkaConsumer)

		kafkaConsumer.On("Consume", mock.Anything, "factorial", factorialCha).Return(nil)
		factorialService.On("StoreFactorialResult", mock.Anything, []byte("sample")).Return(fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, errors.New("failed to unmarshal data")))

		j.RunCalculationConsumer(ctx)

		factorialService.AssertCalled(t, "StoreFactorialResult", mock.Anything, []byte("sample"))
		kafkaConsumer.AssertCalled(t, "Consume", mock.Anything, "factorial", factorialCha)
	})
}
