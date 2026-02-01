package mocks

import (
	"context"
	"math/big"
	"time"

	"github.com/stretchr/testify/mock"
)

type FactorialService struct {
	mock.Mock
}

// nolint
func (fsm *FactorialService) Calculate(ctx context.Context, input *big.Int) (*big.Int, error) {
	args := fsm.Called(ctx, input)

	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*big.Int), args.Error(1)
}

// nolint
func (fsm *FactorialService) SendLiveFeedEvent(ctx context.Context, inputNumber, outputNumber string, httpStatusCode int, startTime time.Time, testServiceId string) error {
	args := fsm.Called(ctx, inputNumber, outputNumber, httpStatusCode, startTime, testServiceId)

	return args.Error(0)
}

// nolint
func (fsm *FactorialService) StoreFactorialResult(ctx context.Context, msg []byte) error {
	args := fsm.Called(ctx, msg)

	return args.Error(0)
}

// nolint
func (fsm *FactorialService) Consume(ctx context.Context, topic string, ch chan []byte) error {
	args := fsm.Called(ctx, topic, ch)

	return args.Error(0)
}
