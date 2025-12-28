package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository/mocks"
	"mother-service/pkg"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	providermocks "mother-service/internal/provider/mocks"
)

func TestCalculate(t *testing.T) {
	t.Run("failed case - zero input", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		expectedResult := uint64(0)
		sampleInput := uint64(0)
		topic := "test"

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooSmall), err.Error())
	})

	t.Run("success case - 1", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		sampleInput := uint64(1)
		expectedResult := uint64(1)
		topic := "test"

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("success case - 2", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		sampleInput := uint64(5)
		expectedResult := uint64(120)
		topic := "test"

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("success case - max limit", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		sampleInput := uint64(20)
		expectedResult := uint64(2432902008176640000)
		topic := "test"

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("failed case - more than max limit", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		sampleInput := uint64(21)
		expectedResult := uint64(0)
		topic := "test"

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooLarge), err.Error())
	})

	t.Run("failed case - big number", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		sampleInput := uint64(100)
		expectedResult := uint64(0)
		topic := "test"

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooLarge), err.Error())
	})

	t.Run("failed case - sending event", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("something went wrong"))

		sampleInput := uint64(1)
		expectedResult := uint64(0)
		topic := "test"

		result, err := service.Calculate(t.Context(), sampleInput, topic)

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w: %w", pkg.ErrFailedToSendEventData, errors.New("something went wrong")), err.Error())
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestStoreFactorialResult(t *testing.T) {
	t.Run("success - stores factorial event to database", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		eventData := entity.FactorialEvent{
			Input:  5,
			Output: 120,
		}
		bts, _ := json.Marshal(&eventData)

		expectedFactorial := &entity.Factorial{
			Input:  eventData.Input,
			Output: eventData.Output,
		}

		factorialRepo.On("Create", mock.Anything, mock.MatchedBy(func(factorial *entity.Factorial) bool {
			return factorial.Input == expectedFactorial.Input &&
				factorial.Output == expectedFactorial.Output
		})).Return(nil)

		err := service.StoreFactorialResult(context.Background(), bts)

		assert.NoError(t, err)
		factorialRepo.AssertCalled(t, "Create", mock.Anything, mock.MatchedBy(func(factorial *entity.Factorial) bool {
			return factorial.Input == expectedFactorial.Input &&
				factorial.Output == expectedFactorial.Output
		}))
	})

	t.Run("error on unmarshalling data", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		err := service.StoreFactorialResult(context.Background(), []byte("invalid data"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), pkg.ErrFailedToUnmarshalEventData.Error())
	})
}

func TestConsumer(t *testing.T) {
	t.Run("failed - return error", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		topic := "test"
		ch := make(chan []byte)

		kafkaConsumer.On("Consume", mock.Anything, topic, ch).Return(errors.New("something went wrong"))

		err := service.Consume(t.Context(), topic, ch)
		assert.Error(t, err)
		kafkaConsumer.AssertCalled(t, "Consume", mock.Anything, topic, ch)
	})

	t.Run("success", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		topic := "test"
		ch := make(chan []byte)

		kafkaConsumer.On("Consume", mock.Anything, topic, ch).Return(nil)

		err := service.Consume(t.Context(), topic, ch)
		assert.NoError(t, err)
		kafkaConsumer.AssertCalled(t, "Consume", mock.Anything, topic, ch)
	})
}
