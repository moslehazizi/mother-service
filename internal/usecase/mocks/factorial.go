package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type FactorialService struct {
	mock.Mock
}

// nolint
func (fsm *FactorialService) CalculateAndSave(ctx context.Context, input uint64) (uint64, error) {
	args := fsm.Called(ctx, input)

	return args.Get(0).(uint64), args.Error(1)
}
