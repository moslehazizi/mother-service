package jobs

import (
	"context"
	"errors"
	"fmt"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func TestRunCalculationConsumer(t *testing.T) {
	t.Run("failed case - kafka error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second*3600)
		defer cancel()

		factorialCha := make(chan []byte)
		factorialTopic := "factorial"

		factorialService := new(mocks.FactorialService)

		j := NewCalculationConsumerJob(factorialService)

		factorialService.On("Consume", mock.Anything, "factorial", factorialCha).Return(fmt.Errorf("failed to consume data"))

		j.RunCalculationConsumer(ctx, factorialTopic, factorialCha)

		factorialService.AssertCalled(t, "Consume", mock.Anything, "factorial", factorialCha)
	})

	t.Run("failed case - database error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second*3600)
		defer cancel()

		factorialCha := make(chan []byte)
		factorialTopic := "factorial"

		factorialService := new(mocks.FactorialService)

		j := NewCalculationConsumerJob(factorialService)

		go func() {
			time.Sleep(100 * time.Millisecond)
			factorialCha <- []byte("sample")
		}()

		factorialService.On("Consume", mock.Anything, "factorial", factorialCha).Return(nil)
		factorialService.On("StoreFactorialResult", mock.Anything, []byte("sample")).Return(fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, errors.New("failed to unmarshal data")))

		j.RunCalculationConsumer(ctx, factorialTopic, factorialCha)

		factorialService.AssertCalled(t, "StoreFactorialResult", mock.Anything, []byte("sample"))
		factorialService.AssertCalled(t, "Consume", mock.Anything, "factorial", factorialCha)
	})

	t.Run("success case", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
		defer cancel()

		factorialCha := make(chan []byte)
		factorialTopic := "factorial"

		factorialService := new(mocks.FactorialService)

		j := NewCalculationConsumerJob(factorialService)

		go func() {
			time.Sleep(100 * time.Millisecond)
			factorialCha <- []byte("sample")
		}()

		factorialService.On("Consume", mock.Anything, "factorial", factorialCha).Return(nil)
		factorialService.On("StoreFactorialResult", mock.Anything, []byte("sample")).Return(nil)

		j.RunCalculationConsumer(ctx, factorialTopic, factorialCha)

		factorialService.AssertCalled(t, "StoreFactorialResult", mock.Anything, []byte("sample"))
		factorialService.AssertCalled(t, "Consume", mock.Anything, "factorial", factorialCha)
	})
}
