package mocks

import (
	"context"
	"fmt"

	"github.com/stretchr/testify/mock"
)

type FactorialService struct {
	mock.Mock
}

func (fsm *FactorialService) CalculateAndSave(ctx context.Context, input uint64) (uint64, error) {
	args := fsm.Called(ctx, input)
	arg, ok := args.Get(0).(uint64)
	err := args.Error(1)
	if !ok {
		return 0, fmt.Errorf(
			"mock CalculateAndSave: expected uint64, %w",
			err,
		)
	}

	return arg, fmt.Errorf("err: %w", err)
}
