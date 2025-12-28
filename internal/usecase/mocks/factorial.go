package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type FactorialService struct {
	mock.Mock
}

// nolint
func (fsm *FactorialService) Calculate(ctx context.Context, input uint64, topic string) (uint64, error) {
	args := fsm.Called(ctx, input, topic)

	return args.Get(0).(uint64), args.Error(1)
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
