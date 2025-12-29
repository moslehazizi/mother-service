package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository/mocks"
	"mother-service/pkg"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	providermocks "mother-service/internal/provider/mocks"
)

// func TestErrorInjection(t *testing.T) {
// 	t.Run("failed case", func(t *testing.T) {
// 		factorialRepo := new(mocks.FactorialRepository)
// 		kafkaProducer := new(providermocks.KafkaMock)
// 		kafkaConsumer := new(providermocks.KafkaMock)
// 		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

// 	})
// }

func TestCalculate(t *testing.T) {
	t.Run("failed case - zero input", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		var expectedResult *big.Int
		sampleInput := big.NewInt(0)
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

		sampleInput := big.NewInt(1)
		expectedResult := big.NewInt(1)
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

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)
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

		sampleInput := big.NewInt(100_001)
		var expectedResult *big.Int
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

		sampleInput := big.NewInt(1)
		var expectedResult *big.Int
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
			Input:  big.NewInt(5),
			Output: big.NewInt(120),
		}
		bts, _ := json.Marshal(&eventData)

		expectedFactorial := &entity.Factorial{
			Input:  eventData.Input.String(),
			Output: eventData.Output.String(),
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

	t.Run("error saving database result", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer)

		eventData := entity.FactorialEvent{
			Input:  big.NewInt(5),
			Output: big.NewInt(120),
		}
		bts, _ := json.Marshal(&eventData)

		expectedFactorial := &entity.Factorial{
			Input:  eventData.Input.String(),
			Output: eventData.Output.String(),
		}

		factorialRepo.On("Create", mock.Anything, mock.MatchedBy(func(factorial *entity.Factorial) bool {
			return factorial.Input == expectedFactorial.Input &&
				factorial.Output == expectedFactorial.Output
		})).Return(errors.New("database error"))

		err := service.StoreFactorialResult(context.Background(), bts)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database error")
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
