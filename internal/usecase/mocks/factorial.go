package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type FactorialService struct {
	mock.Mock
}

func (fsm *FactorialService) CaculateAndSave(ctx context.Context, input uint) (uint, error) {
	args := fsm.Called(ctx, input)

	return args.Get(0).(uint), args.Error(1)
}
