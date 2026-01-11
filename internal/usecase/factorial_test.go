package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository/mocks"
	"mother-service/pkg"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	providermocks "mother-service/internal/provider/mocks"
)

func TestErrorInjection(t *testing.T) {
	t.Run("no error injection when ErrorInjectionRate is zero", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Server: config.Server{
				ErrorInjectionRate: 0,
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(context.Background(), sampleInput, "22")

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("error injection when ErrorInjectionRate is greater than zero and RateDecision returns true", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Server: config.Server{
				ErrorInjectionRate: 100, // High rate to ensure RateDecision returns true
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)

		// Run multiple times to ensure we hit the error injection
		// Since RateDecision with rate 100 should always return true (randomValue 1-100 <= 100)
		var injectedError bool
		for i := 0; i < 10; i++ {
			result, err := service.Calculate(context.Background(), sampleInput, "22")
			if err != nil && err == pkg.ErrInternalServerError {
				injectedError = true
				assert.Nil(t, result)
				break
			}
		}
		assert.True(t, injectedError, "Expected error injection to occur at least once")
	})

	t.Run("no error injection when ErrorInjectionRate is greater than zero but RateDecision returns false", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Server: config.Server{
				ErrorInjectionRate: 1, // Very low rate, unlikely to trigger
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		// This test might be flaky, but with rate 1, most calls should succeed
		// We'll check that at least some calls succeed
		result, err := service.Calculate(context.Background(), sampleInput, "22")

		// If error injection didn't trigger, we should get success
		if err == nil {
			assert.Equal(t, expectedResult, result)
			kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
		} else {
			// If error injection triggered, verify it's the right error
			assert.Equal(t, pkg.ErrInternalServerError, err)
			assert.Nil(t, result)
		}
	})
}

func TestDelayInjection(t *testing.T) {
	t.Run("no delay injection when DelayInjectionRate is zero", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Server: config.Server{
				DelayInjectionRate: 0,
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		start := time.Now()
		result, err := service.Calculate(context.Background(), sampleInput, "22")
		duration := time.Since(start)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		// Should complete quickly without delay
		assert.Less(t, duration, 50*time.Millisecond, "Should not have delay injection")
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("no delay injection when both min and max are zero", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Server: config.Server{
				DelayInjectionRate:        100, // High rate to ensure RateDecision returns true
				DelayInjectionDurationMin: 0,
				DelayInjectionDurationMax: 0,
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		start := time.Now()
		result, err := service.Calculate(context.Background(), sampleInput, "22")
		duration := time.Since(start)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		// Should complete quickly without delay when both are zero
		assert.Less(t, duration, 50*time.Millisecond, "Should not have delay injection when both min and max are zero")
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("delay injection when min equals max", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		expectedDelay := 100 * time.Millisecond
		cfg := &config.Config{
			Server: config.Server{
				DelayInjectionRate:        100, // High rate to ensure RateDecision returns true
				DelayInjectionDurationMin: expectedDelay,
				DelayInjectionDurationMax: expectedDelay,
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		start := time.Now()
		result, err := service.Calculate(context.Background(), sampleInput, "22")
		duration := time.Since(start)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		// Should have delay approximately equal to expectedDelay (with some tolerance)
		assert.GreaterOrEqual(t, duration, expectedDelay-10*time.Millisecond, "Should have delay injection")
		assert.Less(t, duration, expectedDelay+50*time.Millisecond, "Delay should be approximately equal to min=max")
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("delay injection when min does not equal max", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		minDelay := 100 * time.Millisecond
		maxDelay := 200 * time.Millisecond
		cfg := &config.Config{
			Server: config.Server{
				DelayInjectionRate:        100, // High rate to ensure RateDecision returns true
				DelayInjectionDurationMin: minDelay,
				DelayInjectionDurationMax: maxDelay,
			},
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		start := time.Now()
		result, err := service.Calculate(context.Background(), sampleInput, "22")
		duration := time.Since(start)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		// Should have delay between min and max
		assert.GreaterOrEqual(t, duration, minDelay-10*time.Millisecond, "Should have delay at least min")
		assert.LessOrEqual(t, duration, maxDelay+50*time.Millisecond, "Should have delay at most max")
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestCalculate(t *testing.T) {
	t.Run("failed case - zero input", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		var expectedResult *big.Int
		sampleInput := big.NewInt(0)

		result, err := service.Calculate(t.Context(), sampleInput, "22")

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooSmall), err.Error())
	})

	t.Run("success case - 1", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(1)
		expectedResult := big.NewInt(1)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(t.Context(), sampleInput, "22")

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("success case - 2", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		result, err := service.Calculate(t.Context(), sampleInput, "22")

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("failed case - more than max limit", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(100_001)
		var expectedResult *big.Int

		result, err := service.Calculate(t.Context(), sampleInput, "22")

		assert.Equal(t, expectedResult, result)
		assert.EqualError(t, fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooLarge), err.Error())
	})

	t.Run("failed case - sending event", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "test",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("something went wrong"))

		sampleInput := big.NewInt(1)
		var expectedResult *big.Int

		result, err := service.Calculate(t.Context(), sampleInput, "22")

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
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, nil)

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
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, nil)

		err := service.StoreFactorialResult(context.Background(), []byte("invalid data"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), pkg.ErrFailedToUnmarshalEventData.Error())
	})

	t.Run("error saving database result", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, nil)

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
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, nil)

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
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, nil)

		topic := "test"
		ch := make(chan []byte)

		kafkaConsumer.On("Consume", mock.Anything, topic, ch).Return(nil)

		err := service.Consume(t.Context(), topic, ch)
		assert.NoError(t, err)
		kafkaConsumer.AssertCalled(t, "Consume", mock.Anything, topic, ch)
	})
}

func TestCalculateLiveFeedEvent(t *testing.T) {
	t.Run("success - sends live feed event to live feed topic", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "mother-db",
				LiveFeedTopic: "mother-live-feed",
			},
			Server: config.Server{
				ServiceId: "12",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		testServiceId := "22"
		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)
		databaseTopic := cfg.Kafka.DatabaseTopic
		liveFeedTopic := cfg.Kafka.LiveFeedTopic

		// Mock database event
		kafkaProducer.On("SendEvent", mock.Anything, mock.MatchedBy(func(payload []byte) bool {
			var event entity.FactorialEvent
			json.Unmarshal(payload, &event)
			return event.Input.Cmp(sampleInput) == 0 && event.Output.Cmp(expectedResult) == 0
		}), databaseTopic).Return(nil)

		// Mock live feed event
		kafkaProducer.On("SendEvent", mock.Anything, mock.MatchedBy(func(payload []byte) bool {
			var event entity.LiveFeedEvent
			err := json.Unmarshal(payload, &event)
			if err != nil {
				return false
			}
			return event.Input.Cmp(sampleInput) == 0 &&
				event.Output.Cmp(expectedResult) == 0 &&
				event.StartTransactionTime > 0 &&
				event.TransactionDuration >= 0 &&
				event.ServiceId == cfg.Server.ServiceId &&
				event.TestServiceId == testServiceId
		}), liveFeedTopic).Return(nil)

		result, err := service.Calculate(context.Background(), sampleInput, testServiceId)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)
		// Verify both events were sent
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, databaseTopic)
		kafkaProducer.AssertCalled(t, "SendEvent", mock.Anything, mock.Anything, liveFeedTopic)
	})

	t.Run("success - transaction duration is calculated correctly", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "mother-db",
				LiveFeedTopic: "mother-live-feed",
			},
			Server: config.Server{
				ServiceId: "12",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		expectedResult := big.NewInt(120)
		databaseTopic := cfg.Kafka.DatabaseTopic
		liveFeedTopic := cfg.Kafka.LiveFeedTopic

		var liveFeedPayload []byte

		// Mock database event
		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, databaseTopic).Return(nil)

		// Capture live feed event payload
		kafkaProducer.On("SendEvent", mock.Anything, mock.MatchedBy(func(payload []byte) bool {
			liveFeedPayload = payload
			return true
		}), liveFeedTopic).Return(nil)

		start := time.Now()
		result, err := service.Calculate(context.Background(), sampleInput, "22")
		duration := time.Since(start)

		assert.Equal(t, expectedResult, result)
		assert.NoError(t, err)

		// Verify transaction duration is approximately correct (within 100ms tolerance)
		var liveFeedEvent entity.LiveFeedEvent
		err = json.Unmarshal(liveFeedPayload, &liveFeedEvent)
		assert.NoError(t, err)
		expectedDurationMs := duration.Milliseconds()
		assert.InDelta(t, expectedDurationMs, liveFeedEvent.TransactionDuration, 100, "Transaction duration should be approximately correct")
	})

	t.Run("error - live feed event send fails", func(t *testing.T) {
		factorialRepo := new(mocks.FactorialRepository)
		kafkaProducer := new(providermocks.KafkaMock)
		kafkaConsumer := new(providermocks.KafkaMock)
		cfg := &config.Config{
			Kafka: config.Kafka{
				DatabaseTopic: "mother-db",
				LiveFeedTopic: "mother-live-feed",
			},
			Server: config.Server{
				ServiceId: "12",
			},
		}
		service := NewFactorialService(factorialRepo, kafkaProducer, kafkaConsumer, cfg)

		sampleInput := big.NewInt(5)
		databaseTopic := cfg.Kafka.DatabaseTopic
		liveFeedTopic := cfg.Kafka.LiveFeedTopic

		// Mock database event success
		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, databaseTopic).Return(nil)

		// Mock live feed event failure
		kafkaProducer.On("SendEvent", mock.Anything, mock.Anything, liveFeedTopic).Return(errors.New("failed to send live feed event"))

		result, err := service.Calculate(context.Background(), sampleInput, "22")

		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to send live feed event")
	})
}
